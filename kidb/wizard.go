package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Styles
var (
	promptStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	matchStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	hintStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	labelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	valueStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	autoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
)

const maxVisible = 8

type step int

const (
	stepPickTable step = iota
	stepFillFields
	stepConfirm
	stepDone
)

type wizard struct {
	db       *DB
	step     step
	err      error
	quitting bool

	// table selection
	tables    []string
	tableSel  int
	tableView int // scroll offset

	// field input
	table    string
	columns  []Column
	fieldIdx int
	values   map[string]string
	input    textinput.Model

	// suggestions for current field
	allSuggestions []string
	filtered      []string
	cursor        int
	scrollOffset  int

	// result
	result map[string]string
}

func newWizard(db *DB) wizard {
	tables, _ := db.Tables()

	ti := textinput.New()
	ti.Focus()
	ti.CharLimit = 256

	return wizard{
		db:     db,
		step:   stepPickTable,
		tables: tables,
		values: make(map[string]string),
		input:  ti,
	}
}

func (w wizard) Init() tea.Cmd {
	return textinput.Blink
}

func (w wizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if w.quitting {
		return w, tea.Quit
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			w.quitting = true
			return w, tea.Quit
		}
	}

	switch w.step {
	case stepPickTable:
		return w.updatePickTable(msg)
	case stepFillFields:
		return w.updateFillFields(msg)
	case stepConfirm:
		return w.updateConfirm(msg)
	case stepDone:
		return w, tea.Quit
	}
	return w, nil
}

// --- Pick Table ---

func (w wizard) updatePickTable(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if w.tableSel > 0 {
				w.tableSel--
				if w.tableSel < w.tableView {
					w.tableView = w.tableSel
				}
			}
		case "down", "j":
			if w.tableSel < len(w.tables)-1 {
				w.tableSel++
				if w.tableSel >= w.tableView+maxVisible {
					w.tableView = w.tableSel - maxVisible + 1
				}
			}
		case "enter":
			w.table = w.tables[w.tableSel]
			cols, err := w.db.Columns(w.table)
			if err != nil {
				w.err = err
				return w, tea.Quit
			}
			w.columns = cols
			w.fieldIdx = 0
			w.step = stepFillFields
			w.skipAutoFillFields()
			w.loadSuggestions()
			w.input.SetValue("")
			w.input.Placeholder = w.fieldPlaceholder()
			return w, nil
		}
	}
	return w, nil
}

// --- Fill Fields ---

func (w wizard) updateFillFields(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "shift+tab":
			return w.goBack()
		case "backspace":
			if w.input.Value() == "" {
				return w.goBack()
			}
		case "up":
			if w.cursor > 0 {
				w.cursor--
				if w.cursor < w.scrollOffset {
					w.scrollOffset = w.cursor
				}
			}
			return w, nil
		case "down":
			if w.cursor < len(w.filtered)-1 {
				w.cursor++
				if w.cursor >= w.scrollOffset+maxVisible {
					w.scrollOffset = w.cursor - maxVisible + 1
				}
			}
			return w, nil
		case "tab":
			if len(w.filtered) > 0 && w.cursor < len(w.filtered) {
				w.input.SetValue(w.filtered[w.cursor])
				w.filterSuggestions()
			}
			return w, nil
		case "enter":
			return w.acceptField()
		}
	}

	// Update text input
	var cmd tea.Cmd
	w.input, cmd = w.input.Update(msg)
	w.filterSuggestions()
	return w, cmd
}

// goBack moves to the previous editable field, or back to table selection.
func (w wizard) goBack() (tea.Model, tea.Cmd) {
	prev := w.fieldIdx - 1
	// Skip auto-fill fields going backwards
	for prev >= 0 && w.columns[prev].AutoFill {
		prev--
	}
	if prev < 0 {
		// Back to table picker
		w.step = stepPickTable
		w.values = make(map[string]string)
		return w, nil
	}
	w.fieldIdx = prev
	// Restore previous value into the input
	if val, ok := w.values[w.columns[prev].Name]; ok {
		w.input.SetValue(val)
		delete(w.values, w.columns[prev].Name)
	} else {
		w.input.SetValue("")
	}
	w.input.Placeholder = w.fieldPlaceholder()
	w.loadSuggestions()
	return w, nil
}

func (w wizard) acceptField() (tea.Model, tea.Cmd) {
	col := w.columns[w.fieldIdx]
	val := w.input.Value()

	// If navigated to a suggestion, use it
	if val == "" && len(w.filtered) > 0 && w.cursor < len(w.filtered) {
		// Only use cursor selection if user has navigated (cursor > 0) or typed nothing
	}

	// Handle empty input
	if val == "" {
		if col.Default != "" {
			val = col.Default
		} else if !col.Required {
			// Optional field, skip
			w.advanceField()
			return w, nil
		} else if len(w.filtered) > 0 {
			val = w.filtered[w.cursor]
		} else {
			return w, nil // required, can't skip
		}
	}

	// CHECK constraint validation
	if len(col.Options) > 0 {
		valid := false
		for _, opt := range col.Options {
			if strings.EqualFold(val, opt) {
				val = opt
				valid = true
				break
			}
		}
		if !valid {
			return w, nil
		}
	}

	w.values[col.Name] = val
	w.advanceField()
	return w, nil
}

func (w *wizard) advanceField() {
	w.fieldIdx++
	w.skipAutoFillFields()
	if w.fieldIdx >= len(w.columns) {
		w.step = stepConfirm
		return
	}
	w.input.SetValue("")
	w.input.Placeholder = w.fieldPlaceholder()
	w.loadSuggestions()
}

func (w *wizard) skipAutoFillFields() {
	for w.fieldIdx < len(w.columns) && w.columns[w.fieldIdx].AutoFill {
		w.fieldIdx++
	}
}

func (w *wizard) loadSuggestions() {
	if w.fieldIdx >= len(w.columns) {
		return
	}
	col := w.columns[w.fieldIdx]

	if len(col.Options) > 0 {
		w.allSuggestions = col.Options
	} else {
		suggestions, _ := w.db.Suggestions(w.table, col.Name, 20)
		w.allSuggestions = suggestions
	}
	w.filterSuggestions()
}

func (w *wizard) filterSuggestions() {
	query := strings.ToLower(w.input.Value())
	w.filtered = nil
	for _, s := range w.allSuggestions {
		if query == "" || strings.Contains(strings.ToLower(s), query) {
			w.filtered = append(w.filtered, s)
		}
	}
	w.cursor = 0
	w.scrollOffset = 0
}

func (w wizard) fieldPlaceholder() string {
	col := w.columns[w.fieldIdx]
	if col.Default != "" {
		return col.Default
	}
	if !col.Required {
		return "optional, press enter to skip"
	}
	return ""
}

// --- Confirm ---

func (w wizard) updateConfirm(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "enter":
			row, err := w.db.Insert(w.table, w.values)
			if err != nil {
				w.err = err
				w.step = stepDone
				return w, tea.Quit
			}
			w.result = row
			w.step = stepDone
			return w, tea.Quit
		case "n":
			w.quitting = true
			return w, tea.Quit
		case "e", "backspace", "shift+tab":
			// Go back to edit last field
			w.step = stepFillFields
			// Find last non-autofill field
			w.fieldIdx = len(w.columns) - 1
			for w.fieldIdx >= 0 && w.columns[w.fieldIdx].AutoFill {
				w.fieldIdx--
			}
			if w.fieldIdx >= 0 {
				col := w.columns[w.fieldIdx]
				if val, ok := w.values[col.Name]; ok {
					w.input.SetValue(val)
					delete(w.values, col.Name)
				} else {
					w.input.SetValue("")
				}
				w.input.Placeholder = w.fieldPlaceholder()
				w.loadSuggestions()
			}
			return w, nil
		}
	}
	return w, nil
}

// --- View ---

func (w wizard) View() string {
	if w.quitting {
		return ""
	}

	switch w.step {
	case stepPickTable:
		return w.viewPickTable()
	case stepFillFields:
		return w.viewFillFields()
	case stepConfirm:
		return w.viewConfirm()
	case stepDone:
		return w.viewDone()
	}
	return ""
}

func (w wizard) viewPickTable() string {
	var b strings.Builder
	b.WriteString(promptStyle.Render("Table") + "\n")

	end := w.tableView + maxVisible
	if end > len(w.tables) {
		end = len(w.tables)
	}

	for i := w.tableView; i < end; i++ {
		if i == w.tableSel {
			b.WriteString(selectedStyle.Render("  ▸ " + w.tables[i]) + "\n")
		} else {
			b.WriteString("    " + w.tables[i] + "\n")
		}
	}

	if len(w.tables) > maxVisible {
		b.WriteString(hintStyle.Render(fmt.Sprintf("  ↕ %d tables", len(w.tables))) + "\n")
	}
	b.WriteString(hintStyle.Render("  ↑↓ navigate · enter select · esc quit") + "\n")
	return b.String()
}

func (w wizard) viewFillFields() string {
	var b strings.Builder

	// Show completed fields
	for i := 0; i < w.fieldIdx; i++ {
		col := w.columns[i]
		if col.AutoFill {
			continue
		}
		if val, ok := w.values[col.Name]; ok {
			b.WriteString(fmt.Sprintf("  %s %s\n",
				labelStyle.Render(col.Name+":"),
				valueStyle.Render(val),
			))
		}
	}

	if w.fieldIdx >= len(w.columns) {
		return b.String()
	}

	col := w.columns[w.fieldIdx]

	// Current field prompt
	required := ""
	if col.Required {
		required = " *"
	}
	b.WriteString(promptStyle.Render(col.Name+required) + " " + w.input.View() + "\n")

	// Suggestions
	if len(w.filtered) > 0 {
		end := w.scrollOffset + maxVisible
		if end > len(w.filtered) {
			end = len(w.filtered)
		}

		for i := w.scrollOffset; i < end; i++ {
			s := w.filtered[i]
			if i == w.cursor {
				b.WriteString(selectedStyle.Render("  ▸ "+s) + "\n")
			} else {
				b.WriteString(matchStyle.Render("    "+s) + "\n")
			}
		}

		if len(w.filtered) > maxVisible {
			b.WriteString(hintStyle.Render(fmt.Sprintf("  … %d more", len(w.filtered)-maxVisible)) + "\n")
		}
	}

	hint := "  type to filter · ↑↓ navigate · tab complete · enter accept · shift+tab back"
	if !col.Required {
		hint += " · enter skip"
	}
	b.WriteString(hintStyle.Render(hint) + "\n")

	return b.String()
}

func (w wizard) viewConfirm() string {
	var b strings.Builder
	b.WriteString(promptStyle.Render("Insert into "+w.table+"?") + "\n\n")

	for _, col := range w.columns {
		if col.AutoFill {
			continue
		}
		if val, ok := w.values[col.Name]; ok {
			b.WriteString(fmt.Sprintf("  %s %s\n",
				labelStyle.Render(col.Name+":"),
				valueStyle.Render(val),
			))
		}
	}

	b.WriteString("\n" + hintStyle.Render("  y/enter confirm · n cancel · e/shift+tab edit") + "\n")
	return b.String()
}

func (w wizard) viewDone() string {
	if w.err != nil {
		return errorStyle.Render("error: "+w.err.Error()) + "\n"
	}

	var b strings.Builder
	b.WriteString(successStyle.Render("✓ inserted") + "\n")

	// Find auto-fill column names for annotation
	autoFilled := make(map[string]bool)
	for _, col := range w.columns {
		if col.AutoFill {
			autoFilled[col.Name] = true
		}
	}

	for _, col := range w.columns {
		val, ok := w.result[col.Name]
		if !ok || val == "" || col.Name == "id" {
			continue
		}
		line := fmt.Sprintf("  %s %s", labelStyle.Render(col.Name+":"), valueStyle.Render(val))
		if autoFilled[col.Name] {
			line += " " + autoStyle.Render("(auto)")
		}
		b.WriteString(line + "\n")
	}

	return b.String()
}
