package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	defaultSpawnCount = 6
	maxSpawnCount     = 20
)

// parseSpawnArgs recognizes exactly `s` or `s N`. Anything else is a normal
// keyword search, except malformed uses of the reserved `s` command.
func parseSpawnArgs(positional []string) (count int, ok bool, err error) {
	if len(positional) == 0 || positional[0] != "s" {
		return 0, false, nil
	}
	if len(positional) > 2 {
		return 0, true, fmt.Errorf("usage: oos s [N]")
	}
	if len(positional) == 1 {
		return defaultSpawnCount, true, nil
	}
	n, err := strconv.Atoi(positional[1])
	if err != nil || n < 1 || n > maxSpawnCount {
		return 0, true, fmt.Errorf("count must be a number between 1 and %d", maxSpawnCount)
	}
	return n, true, nil
}

// LoadRecentProjects returns up to limit existing project directories, most
// recently used first. It mirrors the `wall` command: group sessions by project
// worktree, ignore archived projects, and skip directories that no longer
// exist.
func LoadRecentProjects(dbFile string, limit int) ([]string, error) {
	db, err := openDB(dbFile)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT p.worktree, MAX(s.time_updated) AS last
		FROM session_v2 s
		JOIN project p ON p.id = s.project_id
		WHERE p.time_archived IS NULL
		  AND p.worktree IS NOT NULL
		  AND p.worktree <> ''
		  AND s.time_updated IS NOT NULL
		GROUP BY p.worktree
		ORDER BY last DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("query projects: %w", err)
	}
	defer rows.Close()

	var projects []string
	seen := make(map[string]bool)
	for rows.Next() {
		var worktree string
		var last sql.NullInt64
		if err := rows.Scan(&worktree, &last); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		if seen[worktree] {
			continue
		}
		seen[worktree] = true
		if info, err := os.Stat(worktree); err != nil || !info.IsDir() {
			continue
		}
		projects = append(projects, worktree)
		if limit > 0 && len(projects) >= limit {
			break
		}
	}
	return projects, rows.Err()
}

// projectCommand starts a fresh OpenCode session in a project directory.
func projectCommand(dir string) (*exec.Cmd, error) {
	bin, err := opencodeBinary()
	if err != nil {
		return nil, fmt.Errorf("locate OpenCode: %w", err)
	}
	cmd := exec.Command(bin)
	cmd.Dir = existingDirectory(dir)
	return cmd, nil
}

// projectName is the terminal tab title for a project: its last path segment
// for both Windows and POSIX paths.
func projectName(dir string) string {
	dir = strings.TrimRight(strings.ReplaceAll(dir, "\\", "/"), "/")
	if i := strings.LastIndex(dir, "/"); i >= 0 {
		return dir[i+1:]
	}
	return dir
}

// runSpawn opens the most recent projects, each in its own terminal.
func runSpawn(dbFile string, count int) error {
	projects, err := LoadRecentProjects(dbFile, count)
	if err != nil {
		return err
	}
	if len(projects) == 0 {
		return fmt.Errorf("no recent OpenCode projects found")
	}
	for _, project := range projects {
		dir := project
		if isWSL() {
			dir = windowsToWSL(dir)
		}
		cmd, err := projectCommand(dir)
		if err != nil {
			return err
		}
		if err := launchTerminal(cmd, projectName(project)); err != nil {
			return fmt.Errorf("open %s: %w", project, err)
		}
	}
	return nil
}
