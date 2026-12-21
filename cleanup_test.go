package main

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// cleanupFixtureDB builds a throwaway database with the v2 tables the cleanup
// queries read. It never touches a real OpenCode database.
func cleanupFixtureDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		`CREATE TABLE session_v2 (
			id TEXT PRIMARY KEY, title TEXT, slug TEXT, directory TEXT NOT NULL,
			model TEXT, agent TEXT, time_created INTEGER NOT NULL,
			time_updated INTEGER NOT NULL, time_archived INTEGER, parent_id TEXT,
			fork_session_id TEXT, time_busy INTEGER, time_idle INTEGER)`,
		`CREATE TABLE session_message (
			id TEXT PRIMARY KEY, session_id TEXT NOT NULL, type TEXT NOT NULL,
			seq INTEGER NOT NULL, time_created INTEGER NOT NULL, data TEXT NOT NULL)`,
		`CREATE TABLE session_inbox (id TEXT PRIMARY KEY, session_id TEXT NOT NULL)`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	now := time.Now().UnixMilli()
	old := now - 8*24*3600*1000
	type session struct {
		id, directory          string
		created, updated       int64
		archived, busy, idle   *int64
		parent, fork           string
		users, messages, inbox int
	}
	i64 := func(v int64) *int64 { return &v }
	sessions := []session{
		// Candidates.
		{id: "ses_empty", directory: "/mnt/c/project", created: old - 1000, updated: old},
		{id: "ses_temp", directory: "/tmp/opencode/work", created: old, updated: old + 60000, users: 1, messages: 3},
		{id: "ses_short", directory: "/mnt/c/project", created: old, updated: old + 90000, users: 1, messages: 2},
		{id: "ses_finished", directory: "/mnt/c/project", created: old - 5000, updated: old, busy: i64(old - 5000), idle: i64(old - 1000)},
		// Excluded from candidates.
		{id: "ses_multi", directory: "/mnt/c/project", created: old, updated: old + 1000, users: 2, messages: 4},
		{id: "ses_long", directory: "/mnt/c/project", created: old, updated: old + 10*60000, users: 1, messages: 2},
		{id: "ses_recent", directory: "/mnt/c/project", created: now - 3600000, updated: now - 3600000},
		{id: "ses_busy", directory: "/mnt/c/project", created: old - 5000, updated: old, busy: i64(old - 1000), idle: i64(old - 5000)},
		{id: "ses_child", directory: "/mnt/c/project", created: old, updated: old, parent: "ses_parent"},
		{id: "ses_parent", directory: "/mnt/c/project", created: old, updated: old},
		{id: "ses_fork", directory: "/mnt/c/project", created: old, updated: old, fork: "ses_parent"},
		{id: "ses_inbox", directory: "/mnt/c/project", created: old, updated: old, inbox: 1},
		// Archived sessions are the recoverable area, even with children.
		{id: "ses_archived", directory: "/mnt/c/project", created: old, updated: old, archived: i64(old), users: 1, messages: 1},
		{id: "ses_archived_parent", directory: "/mnt/c/project", created: old, updated: old, archived: i64(old)},
		{id: "ses_archived_child", directory: "/mnt/c/project", created: old, updated: old, archived: i64(old), parent: "ses_archived_parent"},
	}
	for _, s := range sessions {
		var archived, busy, idle interface{}
		if s.archived != nil {
			archived = *s.archived
		}
		if s.busy != nil {
			busy = *s.busy
		}
		if s.idle != nil {
			idle = *s.idle
		}
		_, err := db.Exec(`INSERT INTO session_v2 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			s.id, "Title "+s.id, "slug", s.directory, nil, "build",
			s.created, s.updated, archived, nullableString(s.parent), nullableString(s.fork), busy, idle)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < s.messages; j++ {
			kind := "assistant"
			if j < s.users {
				kind = "user"
			}
			_, err := db.Exec(`INSERT INTO session_message VALUES (?,?,?,?,?,?)`,
				fmt.Sprintf("%s_msg_%d", s.id, j), s.id, kind, j, s.updated,
				fmt.Sprintf(`{"text":"message %d of %s"}`, j, s.id))
			if err != nil {
				t.Fatal(err)
			}
		}
		for j := 0; j < s.inbox; j++ {
			if _, err := db.Exec(`INSERT INTO session_inbox VALUES (?,?)`, fmt.Sprintf("%s_inbox_%d", s.id, j), s.id); err != nil {
				t.Fatal(err)
			}
		}
	}
	return path
}

func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}

func sessionIDsOf(sessions []Session) map[string]string {
	out := make(map[string]string, len(sessions))
	for _, s := range sessions {
		out[s.ID] = s.Category
	}
	return out
}

func TestLoadCleanupCandidates(t *testing.T) {
	path := cleanupFixtureDB(t)
	sessions, err := LoadCleanupCandidates(path)
	if err != nil {
		t.Fatal(err)
	}
	got := sessionIDsOf(sessions)
	want := map[string]string{
		"ses_empty": "empty", "ses_temp": "temp",
		"ses_short": "short", "ses_finished": "empty",
	}
	if len(got) != len(want) {
		t.Fatalf("candidates = %v, want %v", got, want)
	}
	for id, category := range want {
		if got[id] != category {
			t.Errorf("%s category = %q, want %q", id, got[id], category)
		}
	}
}

func TestLoadArchivedSessions(t *testing.T) {
	path := cleanupFixtureDB(t)
	sessions, err := LoadArchivedSessions(path)
	if err != nil {
		t.Fatal(err)
	}
	got := sessionIDsOf(sessions)
	for _, id := range []string{"ses_archived", "ses_archived_parent"} {
		if _, ok := got[id]; !ok {
			t.Errorf("archived session %s is missing", id)
		}
	}
	if _, ok := got["ses_archived_child"]; ok {
		t.Error("subagent session must not be listed")
	}
	if _, ok := got["ses_empty"]; ok {
		t.Error("unarchived session must not be listed")
	}
	if len(got) != 2 {
		t.Fatalf("archived = %v", got)
	}
}

func cleanupModel(count int) model {
	m := selectionModel(count, -1)
	m.mode = modeCleanup
	m.sessionsDone, m.msgsDone = true, true
	return m
}

func TestCleanupTargetsDefaultToAllResults(t *testing.T) {
	m := cleanupModel(4)
	if ids := sessionIDs(m.cleanupTargets()); len(ids) != 4 {
		t.Fatalf("no selection should target all results, got %v", ids)
	}
	m.cursor = 1
	if ids := sessionIDs(m.cleanupTargets()); len(ids) != 1 || ids[0] != "ses_1" {
		t.Fatalf("focused row should be the only target, got %v", ids)
	}
	m.markedIDs = map[string]bool{"ses_0": true, "ses_3": true}
	if ids := sessionIDs(m.cleanupTargets()); len(ids) != 2 || ids[0] != "ses_0" || ids[1] != "ses_3" {
		t.Fatalf("marked rows should take precedence, got %v", ids)
	}
}

func TestCleanupDeleteAllRequiresLoadedResults(t *testing.T) {
	m := cleanupModel(3)
	m.sessionsDone = false
	if cmd := m.requestAction("cleanup"); cmd != nil || m.pendingAction != "" {
		t.Fatal("delete-all must wait until results finish loading")
	}
	if m.notice == "" || m.noticeOK {
		t.Fatal("expected a loading notice")
	}
	m.sessionsDone = true
	if cmd := m.requestAction("cleanup"); cmd != nil || m.pendingAction != "cleanup" {
		t.Fatal("first Ctrl+D must only ask for confirmation")
	}
	if !m.pendingAll || len(m.pendingTargets) != 3 {
		t.Fatalf("pending = %+v", m.pendingTargets)
	}
	if text := m.confirmText(); !strings.Contains(text, "all 3 query results") {
		t.Fatalf("confirmation = %q", text)
	}
	if cmd := m.requestAction("cleanup"); cmd == nil || m.batch == nil || len(m.batch.targets) != 3 {
		t.Fatal("second Ctrl+D did not start the batch")
	}
}

func TestCleanupSingleTargetConfirmation(t *testing.T) {
	m := cleanupModel(3)
	m.cursor = 2
	if cmd := m.requestAction("cleanup"); cmd != nil || m.pendingAction != "cleanup" {
		t.Fatal("first Ctrl+D must only ask for confirmation")
	}
	if m.pendingAll || len(m.pendingTargets) != 1 || m.pendingTargets[0].ID != "ses_2" {
		t.Fatalf("pending = %+v (all=%v)", m.pendingTargets, m.pendingAll)
	}
	if text := m.confirmText(); !strings.Contains(text, "selected 1 session") {
		t.Fatalf("confirmation = %q", text)
	}
}

func TestEscapeCancelsConfirmationWithoutQuitting(t *testing.T) {
	m := cleanupModel(3)
	m.pendingAction = "purge"
	m.pendingTargets = []Session{m.filtered[0]}
	m, cmd := press(m, tea.KeyEsc)
	if cmd != nil || m.pendingAction != "" {
		t.Fatalf("Esc should cancel only: pending=%q cmd=%v", m.pendingAction, cmd)
	}
	m, cmd = press(m, tea.KeyEsc)
	if cmd == nil {
		t.Fatal("Esc without a confirmation should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected quit")
	}
}

func TestTrashRestoreNeedsSelection(t *testing.T) {
	m := cleanupModel(2)
	m.mode = modeTrash
	if cmd := m.requestAction("restore"); cmd != nil || m.notice == "" {
		t.Fatal("restore without a selection should only show a hint")
	}
	m.cursor = 1
	cmd := m.requestAction("restore")
	if cmd == nil || m.batch == nil || len(m.batch.targets) != 1 || m.batch.targets[0].ID != "ses_1" {
		t.Fatal("restore did not target the focused session")
	}
	m.batch = nil
	m.markedIDs = map[string]bool{"ses_0": true, "ses_1": true}
	m.requestAction("restore")
	if m.batch == nil || len(m.batch.targets) != 2 {
		t.Fatal("restore did not target the marked sessions")
	}
}

func TestArchivedViewDefaultsToNoSelection(t *testing.T) {
	m := cleanupModel(3)
	m.mode = modeTrash
	m.cursor = -1
	if len(m.restoreTargets()) != 0 {
		t.Fatal("archive view should start with nothing selected")
	}
	if len(m.cleanupTargets()) != 3 {
		t.Fatal("Ctrl+D without a selection should still cover all results")
	}
}

func TestBatchArchiveRemovesOnlySucceededSessions(t *testing.T) {
	m := cleanupModel(3)
	m.batch = &sessionBatch{action: "cleanup", targets: append([]Session(nil), m.filtered...), failed: map[string]bool{}}
	m.finishBatchItem(batchItemDoneMsg{action: "cleanup", id: "ses_0"})
	m.finishBatchItem(batchItemDoneMsg{action: "cleanup", id: "ses_1", err: fmt.Errorf("test failure")})
	m.finishBatchItem(batchItemDoneMsg{action: "cleanup", id: "ses_2"})
	if sessionIndex(m.sessions, "ses_0") >= 0 || sessionIndex(m.sessions, "ses_2") >= 0 {
		t.Fatal("archived sessions were not removed from the cleanup list")
	}
	if sessionIndex(m.sessions, "ses_1") < 0 {
		t.Fatal("a failed archive removed the session")
	}
	if !m.markedIDs["ses_1"] || len(m.markedIDs) != 1 {
		t.Fatalf("failed item should stay selected: %v", m.markedIDs)
	}
	if m.noticeOK || !strings.Contains(m.notice, "1 failed") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestBatchWorkersUseArchiveAndRestore(t *testing.T) {
	for action, want := range map[string]string{"cleanup": "Archiving", "purge": "Deleting", "restore": "Restoring", "delete": "Deleting"} {
		m := cleanupModel(1)
		m.batch = &sessionBatch{action: action, targets: append([]Session(nil), m.filtered...), failed: map[string]bool{}}
		if status := m.batchStatus(); !strings.Contains(status, want) {
			t.Errorf("%s status = %q, want %q", action, status, want)
		}
	}
}
