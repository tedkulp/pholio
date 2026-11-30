package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/tedkulp/pholio/internal/engine"
	"github.com/tedkulp/pholio/internal/palette"
)

// Text is the editor's buffer.
func (m Model) Text() string { return m.ed.Engine().Buf.String() }

// OpenPalette is a message that opens p, as a feature's tea.Cmd would.
// Each event the palette produces is passed to record.
func OpenPalette(p palette.Model, record func(palette.Event)) tea.Msg {
	return paletteMsg{p: p, on: func(m Model, ev palette.Event) (Model, tea.Cmd) {
		record(ev)
		return m, nil
	}}
}

// ToggleTask toggles the Task at line (0-based) of the Note at path, as the
// Task List's space does.
func (m Model) ToggleTask(path string, line int) (Model, error) { return m.toggleTask(path, line) }

// AutosaveDelay is how long auto-save waits for the buffer to be idle.
const AutosaveDelay = autosaveDelay

// AutosaveTick is the message the pending auto-save timer delivers when
// it fires.
func (m Model) AutosaveTick() tea.Msg { return autosaveMsg{m.auto.gen} }

// Path is the open Note's path.
func (m Model) Path() string { return m.path() }

// SidebarSelected is the path selected in the tree, or "".
func (m Model) SidebarSelected() string {
	n, _ := m.side.Selected()
	return n.Path
}

// Cursor is the editor's cursor.
func (m Model) Cursor() engine.Pos { return m.ed.Engine().Cur }

// PaletteSelected is the open palette's selected row's text, or "".
func (m Model) PaletteSelected() string {
	if m.overlay == nil {
		return ""
	}
	it, _, _ := m.overlay.p.Selected()
	return it.Text
}

// PaletteSlots are the theme slots of the open palette's visible rows.
func (m Model) PaletteSlots() []string {
	if m.overlay == nil {
		return nil
	}
	var out []string
	for _, it := range m.overlay.p.Visible() {
		out = append(out, string(it.Slot))
	}
	return out
}

// PaletteDetailStyles are how the open palette's visible rows draw their
// Detail when unselected: a raw colour as "#rrggbb", else the theme slot.
func (m Model) PaletteDetailStyles() []string {
	if m.overlay == nil {
		return nil
	}
	var out []string
	for _, it := range m.overlay.p.Visible() {
		switch {
		case it.DetailColor != nil:
			r, g, b, _ := it.DetailColor.RGBA()
			out = append(out, fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8))
		case it.DetailSlot != "":
			out = append(out, string(it.DetailSlot))
		default:
			out = append(out, "overlay.hint")
		}
	}
	return out
}

// PaletteRows are the open palette's visible rows as "group | text |
// detail", or nil when no palette is open.
func (m Model) PaletteRows() []string {
	if m.overlay == nil {
		return nil
	}
	var out []string
	for _, it := range m.overlay.p.Visible() {
		out = append(out, it.Group+" | "+it.Text+" | "+it.Detail)
	}
	return out
}

// FormValues are the open form's rows' values, or nil when no form is open.
func (m Model) FormValues() []string {
	if m.overlay == nil || m.overlay.form == nil {
		return nil
	}
	return m.overlay.form.Values()
}

// FormInvalid reports whether row i of the open form is marked refused.
func (m Model) FormInvalid(i int) bool {
	return m.overlay != nil && m.overlay.form != nil && m.overlay.form.Invalid(i)
}

// WithoutAutosave turns auto-save off, as autosave = false does, for tests
// of the explicit-save behaviour.
func (m Model) WithoutAutosave() Model {
	m.auto.on = false
	return m
}
