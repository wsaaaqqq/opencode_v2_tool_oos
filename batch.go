package main

import (
	"fmt"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

const bulkOpenConfirmLimit = 5

type sessionBatch struct {
	action    string // open, delete, purge, cleanup or restore
	targets   []Session
	done      int
	succeeded int
	failed    map[string]bool
	firstErr  string
	removed   []string // IDs to drop from the list once, at the end

	// Resolve the service once per batch instead of once per session.
	serviceOnce sync.Once
	service     *serviceState
	serviceErr  error
}

func (b *sessionBatch) openCodeService() (*serviceState, error) {
	b.serviceOnce.Do(func() { b.service, b.serviceErr = ensureService() })
	return b.service, b.serviceErr
}

type batchItemDoneMsg struct {
	action string
	id     string
	err    error
}

func (m *model) cancelConfirmation() {
	m.pendingAction = ""
	m.pendingTargets = nil
	m.pendingAll = false
}

func sameTargets(a, b []Session) bool {
	if len(a) != len(b) {
		return false
	}
	ids := make(map[string]bool, len(a))
	for _, s := range a {
		ids[s.ID] = true
	}
	for _, s := range b {
		if !ids[s.ID] {
			return false
		}
	}
	return true
}

func (m *model) requestAction(action string) tea.Cmd {
	var targets []Session
	allResults := false
	switch action {
	case "cleanup", "purge":
		allResults = m.allResultsTarget()
		if allResults && (!m.sessionsDone || !m.msgsDone) {
			m.cancelConfirmation()
			m.notice = "Results are still loading; wait before acting on all results"
			m.noticeOK = false
			return nil
		}
		targets = m.cleanupTargets()
	case "restore":
		targets = m.restoreTargets()
		if len(targets) == 0 {
			m.notice = "Select a session to restore"
			m.noticeOK = false
			return nil
		}
	default:
		targets = m.actionTargets()
	}
	if len(targets) == 0 {
		m.cancelConfirmation()
		return nil
	}
	needsConfirm := action == "delete" || action == "cleanup" || action == "purge" || len(targets) > bulkOpenConfirmLimit
	if needsConfirm {
		if m.pendingAction != action || !sameTargets(targets, m.pendingTargets) || m.pendingAll != allResults {
			// Freeze the set being confirmed, not a slice into a changing list.
			m.pendingAction = action
			m.pendingTargets = append([]Session(nil), targets...)
			m.pendingAll = allResults
			return nil
		}
		targets = m.pendingTargets
	}
	m.cancelConfirmation()
	m.batch = &sessionBatch{
		action: action, targets: append([]Session(nil), targets...),
		failed: make(map[string]bool),
	}
	return nextBatchItemCmd(m.batch)
}

// Schedule one item at a time, returning through Update after each item for
// progress and failure handling. Commands never read the mutable model.
func nextBatchItemCmd(batch *sessionBatch) tea.Cmd {
	s := batch.targets[batch.done]
	var run func(Session) error
	switch batch.action {
	case "delete", "purge":
		run = func(s Session) error {
			st, err := batch.openCodeService()
			if err != nil {
				return DeleteSession(s.ID, s.Directory)
			}
			return deleteSessionWith(st, s.ID, s.Directory)
		}
	case "cleanup", "restore":
		archived := batch.action == "cleanup"
		run = func(s Session) error {
			st, err := batch.openCodeService()
			if err != nil {
				return err
			}
			return archiveSessionWith(st, s.ID, archived)
		}
	default:
		run = openSessionBg
	}
	return batchItemCmd(batch.action, s, run)
}

func batchItemCmd(action string, s Session, run func(Session) error) tea.Cmd {
	return func() tea.Msg {
		return batchItemDoneMsg{action: action, id: s.ID, err: run(s)}
	}
}

func (m *model) finishBatchItem(msg batchItemDoneMsg) tea.Cmd {
	b := m.batch
	if b == nil || msg.action != b.action || msg.id != b.targets[b.done].ID {
		return nil
	}
	if msg.err != nil {
		b.failed[msg.id] = true
		if b.firstErr == "" {
			b.firstErr = fmt.Sprintf("%s: %v", msg.id, msg.err)
		}
	} else {
		b.succeeded++
		delete(m.markedIDs, msg.id)
		if b.action != "open" {
			// Defer the list rebuild: one refilter after the whole batch
			// instead of one per session.
			b.removed = append(b.removed, msg.id)
		}
	}
	b.done++
	if b.done < len(b.targets) {
		return nextBatchItemCmd(b)
	}

	verb := map[string]string{
		"open": "Opened", "delete": "Deleted", "purge": "Deleted",
		"cleanup": "Archived", "restore": "Restored",
	}[b.action]
	if verb == "" {
		verb = "Finished"
	}
	m.notice = fmt.Sprintf("%s: %d succeeded, %d failed", verb, b.succeeded, len(b.failed))
	m.noticeOK = len(b.failed) == 0
	m.clearSelection()
	if len(b.failed) > 0 {
		m.markedIDs = b.failed
		m.notice += "; " + b.firstErr
	}
	m.removeSessions(b.removed)
	m.batch = nil
	return nil
}

func (m model) batchStatus() string {
	b := m.batch
	verb := map[string]string{
		"open": "Opening", "delete": "Deleting", "purge": "Deleting",
		"cleanup": "Archiving", "restore": "Restoring",
	}[b.action]
	if verb == "" {
		verb = "Working"
	}
	return fmt.Sprintf("%s %d/%d (%d succeeded, %d failed)",
		verb, b.done+1, len(b.targets), b.succeeded, len(b.failed))
}
