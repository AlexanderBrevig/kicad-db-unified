package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	keyStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: parts <init|list|add>")
		os.Exit(1)
	}

	// Resolve paths relative to the executable (or working dir).
	dir := baseDir()

	var err error
	switch os.Args[1] {
	case "init":
		err = cmdInit(dir)
	case "list":
		err = cmdList(dir)
	case "add":
		err = cmdAdd(dir)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func baseDir() string {
	// Always operate on the current working directory — the user
	// runs the tool from the repo root where schema.sql etc. live.
	return "."
}

func cmdInit(dir string) error {
	dbPath := filepath.Join(dir, "parts.db")
	bakPath := dbPath + ".bak"
	schemaPath := filepath.Join(dir, "schema.sql")
	seedPath := filepath.Join(dir, "seed.sql")

	hadBackup := false
	if _, err := os.Stat(dbPath); err == nil {
		// Back up existing database
		if err := copyFile(dbPath, bakPath); err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		os.Remove(dbPath)
		hadBackup = true
		fmt.Println(dimStyle.Render("backed up → parts.db.bak"))
	}

	db, err := Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.Init(schemaPath, seedPath); err != nil {
		return err
	}

	tables, _ := db.Tables()
	total := 0
	for _, t := range tables {
		_, rows, _ := db.List(t)
		total += len(rows)
	}
	fmt.Printf("created parts.db (%d seed parts)\n", total)

	if hadBackup {
		merged, err := db.Merge(bakPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: merge failed: %v\n", err)
		} else if len(merged) > 0 {
			for table, n := range merged {
				fmt.Printf("  merged %d rows → %s\n", n, table)
			}
		} else {
			fmt.Println(dimStyle.Render("  no user rows to merge"))
		}
	}

	return nil
}

func cmdList(dir string) error {
	dbPath := filepath.Join(dir, "parts.db")
	db, err := Open(dbPath)
	if err != nil {
		return fmt.Errorf("open: %w (run 'init' first?)", err)
	}
	defer db.Close()

	// Ordered table list (logical component order, not alphabetical)
	tables := []string{"resistors", "capacitors", "diodes", "transistors", "ics"}

	// Table display name mapping
	displayNames := map[string]string{
		"resistors":   "R",
		"capacitors":  "C",
		"diodes":      "D",
		"transistors": "Q",
		"ics":         "U",
	}

	// Columns to show per table (Key + interesting ones)
	showCols := map[string][]string{
		"resistors":   {"Key", "Value", "Package", "Mount", "MPN", "LCSC"},
		"capacitors":  {"Key", "Value", "Package", "Mount", "MPN", "LCSC"},
		"diodes":      {"Key", "Value", "Package", "Mount", "MPN", "LCSC"},
		"transistors": {"Key", "Value", "BJT", "Package", "MPN", "LCSC"},
		"ics":         {"Key", "Value", "Package", "Mount", "MPN", "LCSC"},
	}

	for i, table := range tables {
		if i > 0 {
			fmt.Println()
		}

		_, rows, err := db.List(table)
		if err != nil {
			return fmt.Errorf("list %s: %w", table, err)
		}

		name := displayNames[table]
		if name == "" {
			name = table
		}

		fmt.Printf("%s %s\n", headerStyle.Render(name), dimStyle.Render(fmt.Sprintf("(%d)", len(rows))))

		cols := showCols[table]
		if cols == nil {
			continue
		}

		// Calculate column widths
		widths := make([]int, len(cols))
		for i, c := range cols {
			widths[i] = len(c)
		}
		for _, row := range rows {
			for i, c := range cols {
				if v := row[c]; len(v) > widths[i] {
					widths[i] = len(v)
				}
			}
		}

		// Print rows
		for _, row := range rows {
			var parts []string
			for i, c := range cols {
				val := row[c]
				padded := fmt.Sprintf("%-*s", widths[i], val)
				if val == "" {
					padded = fmt.Sprintf("%-*s", widths[i], "·")
					padded = dimStyle.Render(padded)
				} else if c == "Key" {
					padded = keyStyle.Render(padded)
				}
				parts = append(parts, padded)
			}
			fmt.Printf("  %s\n", strings.Join(parts, "  "))
		}
	}

	return nil
}

func cmdAdd(dir string) error {
	dbPath := filepath.Join(dir, "parts.db")
	if _, err := os.Stat(dbPath); err != nil {
		return fmt.Errorf("parts.db not found (run 'init' first)")
	}

	db, err := Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	m := newWizard(db)
	p := tea.NewProgram(m)
	final, err := p.Run()
	if err != nil {
		return err
	}

	if w, ok := final.(wizard); ok && w.err != nil {
		return w.err
	}
	return nil
}

func copyFile(src, dst string) error {
	s, err := os.Open(src)
	if err != nil {
		return err
	}
	defer s.Close()

	d, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer d.Close()

	_, err = io.Copy(d, s)
	return err
}
