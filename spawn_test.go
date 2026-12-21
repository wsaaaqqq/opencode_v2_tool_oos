package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseSpawnArgs(t *testing.T) {
	cases := []struct {
		args  []string
		count int
		ok    bool
		err   bool
	}{
		{args: []string{"s"}, count: defaultSpawnCount, ok: true},
		{args: []string{"s", "3"}, count: 3, ok: true},
		{args: []string{"s", "20"}, count: 20, ok: true},
		{args: []string{"s", "0"}, ok: true, err: true},
		{args: []string{"s", "21"}, ok: true, err: true},
		{args: []string{"s", "x"}, ok: true, err: true},
		{args: []string{"s", "1", "2"}, ok: true, err: true},
		{args: []string{"search"}},
		{args: nil},
	}
	for _, c := range cases {
		count, ok, err := parseSpawnArgs(c.args)
		if ok != c.ok || (err != nil) != c.err || (c.ok && !c.err && count != c.count) {
			t.Errorf("parseSpawnArgs(%q) = %d, %v, %v", c.args, count, ok, err)
		}
	}
}

func TestProjectName(t *testing.T) {
	cases := map[string]string{
		`C:\ws\xht\ai\opencode_v2_tool_oos`: "opencode_v2_tool_oos",
		"/mnt/c/ws/java/team-liaoning/":     "team-liaoning",
		"/root":                             "root",
		`D:\`:                               "D:",
	}
	for dir, want := range cases {
		if got := projectName(dir); got != want {
			t.Errorf("projectName(%q) = %q, want %q", dir, got, want)
		}
	}
}

func TestLoadRecentProjects(t *testing.T) {
	root := t.TempDir()
	dirs := make(map[string]string)
	for _, name := range []string{"a", "b", "c"} {
		dirs[name] = filepath.Join(root, name)
		if err := os.MkdirAll(dirs[name], 0700); err != nil {
			t.Fatal(err)
		}
	}
	missing := filepath.Join(root, "gone")

	path := filepath.Join(t.TempDir(), "fixture.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		`CREATE TABLE project (id TEXT PRIMARY KEY, worktree TEXT, time_archived INTEGER)`,
		`CREATE TABLE session_v2 (id TEXT PRIMARY KEY, project_id TEXT, time_updated INTEGER)`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	insert := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	insert(`INSERT INTO project VALUES ('p1', ?, NULL)`, dirs["a"])
	insert(`INSERT INTO project VALUES ('p2', ?, 123)`, dirs["b"]) // archived project
	insert(`INSERT INTO project VALUES ('p3', ?, NULL)`, dirs["c"])
	insert(`INSERT INTO project VALUES ('p4', ?, NULL)`, missing) // directory removed
	insert(`INSERT INTO session_v2 VALUES ('s1', 'p1', 100)`)
	insert(`INSERT INTO session_v2 VALUES ('s2', 'p1', 150)`)
	insert(`INSERT INTO session_v2 VALUES ('s3', 'p2', 400)`)
	insert(`INSERT INTO session_v2 VALUES ('s4', 'p3', 300)`)
	insert(`INSERT INTO session_v2 VALUES ('s5', 'p4', 200)`)

	got, err := LoadRecentProjects(path, 5)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{dirs["c"], dirs["a"]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("projects = %v, want %v", got, want)
	}
	got, err = LoadRecentProjects(path, 1)
	if err != nil || !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("limited projects = %v, %v", got, err)
	}
}
