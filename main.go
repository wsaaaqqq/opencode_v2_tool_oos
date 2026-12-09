package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var version = "1.1.0"

func main() {
	args := os.Args[1:]
	if err := run(args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help":
			printUsage()
			return nil
		case "-v", "--version":
			fmt.Println("oos", version)
			return nil
		case "--upgrade":
			fmt.Fprintln(os.Stderr, "This build has no auto-upgrade; install a newer release.")
			return nil
		}
	}
	if handled, err := platformStartup(args); handled || err != nil {
		return err
	}

	var dbFile, sessionID string
	printMode := false
	monitor := false
	var positional []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--db":
			if i+1 >= len(args) {
				return fmt.Errorf("--db requires a path")
			}
			i++
			dbFile = args[i]
		case "--print":
			printMode = true
		case "-m":
			monitor = true
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				sessionID = args[i+1]
				i++
			}
		default:
			positional = append(positional, args[i])
		}
	}

	if dbFile == "" {
		dbFile = dbPath()
	}
	if err := checkDB(dbFile); err != nil {
		return databaseError(err)
	}
	dbFile, err := filepath.Abs(dbFile)
	if err != nil {
		return err
	}
	if monitor {
		return runMonitor(dbFile, sessionID)
	}

	query := strings.Join(positional, " ")
	if printMode {
		return runPrint(dbFile, query, 30)
	}
	_, err = runTUI(dbFile, query)
	return err
}

func checkDB(dbFile string) error {
	if dbFile == ":memory:" {
		return fmt.Errorf("an in-memory OpenCode database cannot be read by oos")
	}
	if _, err := os.Stat(dbFile); err != nil {
		return fmt.Errorf("database not found: %s", dbFile)
	}
	return nil
}

func printUsage() {
	fmt.Println(`oos — search OpenCode v2 sessions across all projects

Usage:
  oos [keywords...]          interactive search
  oos -m [sessionID]         live monitor (all sessions when ID omitted)
  oos --print [keywords...]  print matching sessions and exit
  oos --db <path>            use a specific database
  oos -v                     show version
  oos -d, --detect            list OpenCode v2 environments (Windows)
  oos -d <number>             save an environment from the latest list (Windows)

Keywords are space-separated AND terms. Prefix a term with ! to exclude it.`)
}

func runPrint(dbFile, query string, limit int) error {
	sessions, err := LoadSessions(dbFile, 0)
	if err != nil {
		return err
	}
	msgs, err := LoadAllMessages(dbFile)
	if err != nil {
		return err
	}
	filter := ParseKeys(query)
	filtered := FilterSessions(sessions, filter, msgs)

	for i, s := range filtered {
		if limit > 0 && i >= limit {
			break
		}
		text := findBestMsg(s.FirstUserMsg, msgs[s.ID], filter.Include)
		text = oneLine(text)
		fmt.Printf("%s\t%s\t%s\t%s\n",
			time.UnixMilli(s.TimeUpdated).Format("2006-01-02 15:04"),
			displayProjectPath(s.Directory),
			s.Title,
			truncateCols(text, 120),
		)
	}
	fmt.Fprintf(os.Stderr, "%d matches\n", len(filtered))
	return nil
}
