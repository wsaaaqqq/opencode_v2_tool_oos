package main

import "fmt"

// viewMode selects what the session list shows.
type viewMode int

const (
	modeSearch viewMode = iota
	modeCleanup
	modeTrash
)

// cleanupQuery is shared by `oos -c` and `oos -cc`. One parameter selects the
// archived list (1) or the disposable-session candidates (0).
//
// Candidates must be old, idle, unrelated and either empty or a single short
// exchange. Anything that could still matter is excluded rather than guessed.
const cleanupQuery = `
WITH p AS (
	SELECT ? AS archived, (unixepoch() - 604800) * 1000 AS cutoff
)
SELECT s.id, COALESCE(s.title, ''), s.slug, s.directory, s.model,
       COALESCE(s.agent, ''), s.time_updated,
       CASE
         WHEN p.archived = 1 THEN ''
         WHEN (SELECT count(*) FROM session_message m WHERE m.session_id = s.id) = 0 THEN 'empty'
         WHEN (s.directory = '/tmp' OR s.directory LIKE '/tmp/%'
               OR s.directory LIKE '/var/tmp/%'
               OR s.directory LIKE '%/AppData/Local/Temp/%') THEN 'temp'
         ELSE 'short'
       END
FROM session_v2 s, p
WHERE (s.parent_id IS NULL OR s.parent_id = '')
  AND (
    (p.archived = 1 AND s.time_archived IS NOT NULL)
    OR (p.archived = 0
        AND s.time_archived IS NULL
        AND s.fork_session_id IS NULL
        AND s.time_updated < p.cutoff
        AND (s.time_busy IS NULL OR (s.time_idle IS NOT NULL AND s.time_idle >= s.time_busy))
        AND (SELECT count(*) FROM session_message m
             WHERE m.session_id = s.id AND m.type = 'user') <= 1
        AND ((SELECT count(*) FROM session_message m WHERE m.session_id = s.id) = 0
             OR s.time_updated - s.time_created <= 300000)
        AND NOT EXISTS (SELECT 1 FROM session_v2 c
                        WHERE c.parent_id = s.id OR c.fork_session_id = s.id)
        AND NOT EXISTS (SELECT 1 FROM session_inbox i WHERE i.session_id = s.id)
      )
  )
ORDER BY s.time_updated DESC
`

// cleanupTargets is the scope of Ctrl+D in the cleanup and archive views. With
// no marks, a focused row is a single target and no focus means every result.
func (m model) cleanupTargets() []Session {
	if len(m.markedIDs) > 0 {
		var targets []Session
		for _, s := range m.filtered {
			if m.markedIDs[s.ID] {
				targets = append(targets, s)
			}
		}
		return targets
	}
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return []Session{m.filtered[m.cursor]}
	}
	return m.filtered
}

// restoreTargets never defaults to every archived session: restoring is
// initiated with Enter and needs an explicit focused or marked row.
func (m model) restoreTargets() []Session {
	if len(m.markedIDs) > 0 {
		return m.cleanupTargets()
	}
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return []Session{m.filtered[m.cursor]}
	}
	return nil
}

func (m model) allResultsTarget() bool {
	return len(m.markedIDs) == 0 && m.cursor < 0
}

func (m model) modeTag() string {
	switch m.mode {
	case modeCleanup:
		if !m.sessionsDone || !m.msgsDone {
			return "cleanup | loading..."
		}
		return fmt.Sprintf("cleanup | %d candidates", len(m.sessions))
	case modeTrash:
		if !m.sessionsDone || !m.msgsDone {
			return "archive | loading..."
		}
		return fmt.Sprintf("archive | %d sessions", len(m.sessions))
	default:
		if !m.sessionsDone || !m.msgsDone {
			return "last 100 session loaded"
		}
		return "all session loaded"
	}
}

// confirmText describes exactly what the next Ctrl+D will do.
func (m model) confirmText() string {
	n := len(m.pendingTargets)
	scope := fmt.Sprintf("selected %d session(s)", n)
	if m.pendingAll {
		scope = fmt.Sprintf("all %d query results", n)
	}
	switch m.pendingAction {
	case "cleanup":
		return fmt.Sprintf("Move %s to the recoverable archive? Ctrl+D again; Esc cancels", scope)
	case "purge":
		return fmt.Sprintf("PERMANENTLY delete %s? Ctrl+D again; Esc cancels", scope)
	case "delete":
		return fmt.Sprintf("Delete %s + child sessions? Ctrl+D again; any other key cancels", scope)
	case "open":
		return fmt.Sprintf("Open %s in tabs? Enter again; any other key cancels", scope)
	}
	return ""
}
