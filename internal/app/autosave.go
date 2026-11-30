package app

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tedkulp/pholio/internal/engine"
)

// autosaveDelay is how long the buffer has to stay unchanged, outside
// insert mode, before auto-save writes it.
const autosaveDelay = time.Second

// autosaveMsg is the idle timer for the edit numbered gen. A later edit
// supersedes it.
type autosaveMsg struct{ gen int }

// autosaver is the auto-save bookkeeping: what Update last saw of the
// buffer and the pending idle timer.
type autosaver struct {
	on       bool      // the autosave setting
	ver      uint64    // the buffer version last seen
	inserted bool      // the engine was in insert mode after the last message
	gen      int       // the pending timer; bumped to cancel it
	editedAt time.Time // when the buffer last changed outside insert mode
}

// autosave runs after every message: leaving insert mode saves at once,
// and any other change starts (or restarts) the idle timer.
func (m Model) autosave() (Model, tea.Cmd) {
	e := m.ed.Engine()
	inserting := e.Mode == engine.Insert
	left := m.auto.inserted && !inserting
	changed := e.Buf.Version() != m.auto.ver
	m.auto.inserted, m.auto.ver = inserting, e.Buf.Version()
	if !m.auto.on || !e.Dirty {
		return m, nil
	}
	switch {
	case left:
		m.auto.gen++ // anything pending is covered by this save
		return m.autoSave(), nil
	case changed && !inserting:
		m.auto.gen++
		m.auto.editedAt = m.now()
		gen := m.auto.gen
		return m, tea.Tick(autosaveDelay, func(time.Time) tea.Msg { return autosaveMsg{gen} })
	}
	return m, nil
}

// autosaveTick saves once the edit the timer is for is still the last one
// and the buffer has been idle long enough.
func (m Model) autosaveTick(msg autosaveMsg) Model {
	e := m.ed.Engine()
	if msg.gen != m.auto.gen || e.Mode == engine.Insert || m.now().Sub(m.auto.editedAt) < autosaveDelay {
		return m
	}
	if m.file.stale { // warned already; only :w overwrites
		return m
	}
	return m.autoSave()
}

// autoSave saves the buffer through save, silently, when it is dirty and
// may be saved: never over a Note changed or deleted on disk, and a new
// Note only once it has text.
func (m Model) autoSave() Model {
	if !m.ed.Engine().Dirty {
		return m
	}
	if m.file.stale {
		return m.say(staleWarning, true)
	}
	if !m.canAutosave() {
		return m
	}
	m, _ = m.save()
	return m
}

// canAutosave reports whether auto-save may write the dirty buffer: it is
// on, the Note has a path, has not changed or vanished on disk, and is
// either on disk already or has text to create it with.
func (m Model) canAutosave() bool {
	f := m.file
	if !m.auto.on || m.path() == "" || f.stale || f.deleted {
		return false
	}
	return f.exists || strings.TrimSpace(m.ed.Engine().Buf.String()) != ""
}

// blankNew reports whether the buffer is a Note not yet on disk with no
// text: there is nothing to lose by closing it.
func (m Model) blankNew() bool {
	f := m.file
	return !f.exists && !f.deleted && strings.TrimSpace(m.ed.Engine().Buf.String()) == ""
}
