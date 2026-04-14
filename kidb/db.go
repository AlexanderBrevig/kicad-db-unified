package main

import (
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// DB wraps a SQLite connection with parts-specific operations.
type DB struct{ *sql.DB }

// Column describes a single table column for the wizard.
type Column struct {
	Name     string
	Required bool
	Default  string
	Options  []string // CHECK constraint values; empty = freeform
	AutoFill bool     // trigger-managed, skip in wizard
}

// Open opens (or creates) a SQLite database at path.
func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	return &DB{db}, nil
}

// Init loads schema and seed SQL files into the database.
func (db *DB) Init(schemaPath, seedPath string) error {
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}
	seed, err := os.ReadFile(seedPath)
	if err != nil {
		return fmt.Errorf("read seed: %w", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}
	if _, err := db.Exec(string(seed)); err != nil {
		return fmt.Errorf("exec seed: %w", err)
	}
	return nil
}

// Merge imports rows from bakPath whose Key doesn't exist in the current db.
// Returns count of migrated rows per table.
func (db *DB) Merge(bakPath string) (map[string]int, error) {
	if _, err := db.Exec("ATTACH DATABASE ? AS bak", bakPath); err != nil {
		return nil, fmt.Errorf("attach backup: %w", err)
	}
	defer db.Exec("DETACH DATABASE bak")

	tables, err := db.Tables()
	if err != nil {
		return nil, err
	}

	result := make(map[string]int)
	for _, table := range tables {
		// Get non-autofill, non-pk columns from the current schema
		cols, err := db.columns(table)
		if err != nil {
			return nil, fmt.Errorf("columns for %s: %w", table, err)
		}
		var insertCols []string
		for _, c := range cols {
			if c.Name == "id" || c.AutoFill {
				continue
			}
			insertCols = append(insertCols, c.Name)
		}
		if len(insertCols) == 0 {
			continue
		}

		colList := strings.Join(insertCols, ", ")
		qualified := make([]string, len(insertCols))
		for i, c := range insertCols {
			qualified[i] = "bak." + table + "." + c
		}
		srcCols := strings.Join(qualified, ", ")

		query := fmt.Sprintf(
			"INSERT INTO main.%s (%s) SELECT %s FROM bak.%s WHERE bak.%s.Key NOT IN (SELECT Key FROM main.%s WHERE Key IS NOT NULL)",
			table, colList, srcCols, table, table, table,
		)

		res, err := db.Exec(query)
		if err != nil {
			// Table might not exist in backup — skip
			continue
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			result[table] = int(n)
		}
	}
	return result, nil
}

// Tables returns user table names from the database.
func (db *DB) Tables() ([]string, error) {
	rows, err := db.Query(
		"SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

// Columns returns column metadata for a table, detecting auto-fill from triggers.
func (db *DB) Columns(table string) ([]Column, error) {
	return db.columns(table)
}

func (db *DB) columns(table string) ([]Column, error) {
	autoFilled, err := db.triggerColumns(table)
	if err != nil {
		return nil, err
	}
	checks, err := db.checkConstraints(table)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []Column
	for rows.Next() {
		var cid int
		var name, colType string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		if pk == 1 {
			continue // skip primary key
		}

		col := Column{
			Name:     name,
			AutoFill: autoFilled[name],
			Options:  checks[name],
		}

		if dflt.Valid {
			col.Default = strings.Trim(dflt.String, "'")
		}
		col.Required = notnull == 1 && !dflt.Valid && !col.AutoFill

		cols = append(cols, col)
	}
	return cols, rows.Err()
}

// triggerColumns parses INSERT triggers for a table to find auto-filled column names.
var setColRe = regexp.MustCompile(`(?i)\bSET\b((?:\s+\w+\s*=\s*[^,]+,?)+)`)
var colNameRe = regexp.MustCompile(`(?i)(\w+)\s*=`)

func (db *DB) triggerColumns(table string) (map[string]bool, error) {
	rows, err := db.Query(
		"SELECT sql FROM sqlite_master WHERE type='trigger' AND tbl_name=? AND name LIKE '%_insert'",
		table,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]bool)
	for rows.Next() {
		var triggerSQL string
		if err := rows.Scan(&triggerSQL); err != nil {
			return nil, err
		}
		// Find SET clause and extract column names
		setMatch := setColRe.FindString(triggerSQL)
		if setMatch == "" {
			continue
		}
		for _, m := range colNameRe.FindAllStringSubmatch(setMatch, -1) {
			name := m[1]
			if !strings.EqualFold(name, "SET") {
				result[name] = true
			}
		}
	}
	return result, rows.Err()
}

// checkConstraints extracts CHECK(col IN ('a','b')) from table DDL.
var checkRe = regexp.MustCompile(`(?i)CHECK\s*\(\s*(\w+)\s+IN\s*\(([^)]+)\)\s*\)`)
var valRe = regexp.MustCompile(`'([^']+)'`)

func (db *DB) checkConstraints(table string) (map[string][]string, error) {
	var ddl string
	err := db.QueryRow(
		"SELECT sql FROM sqlite_master WHERE type='table' AND name=?", table,
	).Scan(&ddl)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]string)
	for _, m := range checkRe.FindAllStringSubmatch(ddl, -1) {
		col := m[1]
		var vals []string
		for _, v := range valRe.FindAllStringSubmatch(m[2], -1) {
			vals = append(vals, v[1])
		}
		if len(vals) > 0 {
			result[col] = vals
		}
	}
	return result, nil
}

// Suggestions returns the top N most-used values for a column.
func (db *DB) Suggestions(table, column string, limit int) ([]string, error) {
	query := fmt.Sprintf(
		"SELECT [%s], COUNT(*) AS cnt FROM [%s] WHERE [%s] IS NOT NULL GROUP BY [%s] ORDER BY cnt DESC LIMIT ?",
		column, table, column, column,
	)
	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vals []string
	for rows.Next() {
		var val string
		var cnt int
		if err := rows.Scan(&val, &cnt); err != nil {
			return nil, err
		}
		vals = append(vals, val)
	}
	return vals, rows.Err()
}

// Insert adds a row and returns the full row including trigger-filled columns.
func (db *DB) Insert(table string, data map[string]string) (map[string]string, error) {
	var cols []string
	var placeholders []string
	var vals []any
	for k, v := range data {
		cols = append(cols, fmt.Sprintf("[%s]", k))
		placeholders = append(placeholders, "?")
		vals = append(vals, v)
	}

	query := fmt.Sprintf(
		"INSERT INTO [%s] (%s) VALUES (%s)",
		table, strings.Join(cols, ", "), strings.Join(placeholders, ", "),
	)
	res, err := db.Exec(query, vals...)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return db.rowByID(table, id)
}

func (db *DB) rowByID(table string, id int64) (map[string]string, error) {
	rows, err := db.Query(fmt.Sprintf("SELECT * FROM [%s] WHERE id = ?", table), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	colNames, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	if !rows.Next() {
		return nil, fmt.Errorf("row %d not found in %s", id, table)
	}

	values := make([]any, len(colNames))
	ptrs := make([]any, len(colNames))
	for i := range values {
		ptrs[i] = &values[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}

	result := make(map[string]string, len(colNames))
	for i, name := range colNames {
		if values[i] != nil {
			result[name] = fmt.Sprintf("%v", values[i])
		}
	}
	return result, nil
}

// List returns all rows from a table as ordered maps (column name → value).
// Returns columns and rows separately to preserve column order.
func (db *DB) List(table string) ([]string, []map[string]string, error) {
	rows, err := db.Query(fmt.Sprintf("SELECT * FROM [%s]", table))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	colNames, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}

	var result []map[string]string
	for rows.Next() {
		values := make([]any, len(colNames))
		ptrs := make([]any, len(colNames))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}

		row := make(map[string]string, len(colNames))
		for i, name := range colNames {
			if values[i] != nil {
				row[name] = fmt.Sprintf("%v", values[i])
			}
		}
		result = append(result, row)
	}
	return colNames, result, rows.Err()
}
