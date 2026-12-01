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

// scheduleAutosave runs after every message: leaving insert mode saves at
// once, and any other change starts (or restarts) the idle timer.
func (m Model) scheduleAutosave() (Model, tea.Cmd) {
	e := m.ed.Engine()
	inserting := e.Mode == engine.Insert
	leftInsert := m.auto.inserted && !inserting
	changed := e.Buf.Version() != m.auto.ver
	m.auto.inserted, m.auto.ver = inserting, e.Buf.Version()
	if !m.auto.on || !e.Dirty {
		return m, nil
	}
	switch {
	case leftInsert:
		m.auto.gen++ // anything pending is covered by this save
		m, _ = m.saveQuietly(true)
		return m, nil
	case changed && !inserting:
		m.auto.gen++
		m.auto.editedAt = m.now()
		gen := m.auto.gen
		return m, tea.Tick(autosaveDelay, func(time.Time) tea.Msg { return autosaveMsg{gen} })
	}
	return m, nil
}

// autosaveTick saves once the edit the timer is for is still the last one
// and the buffer has been idle long enough. The gen check alone keeps a
// superseded timer from saving; the clock check holds the idle delay to
// m.now() rather than to tea.Tick's real timer, so it is what the tests
// (on a fake Clock, delivering ticks by hand) prove no save comes early.
func (m Model) autosaveTick(msg autosaveMsg) Model {
	e := m.ed.Engine()
	if !m.auto.on || msg.gen != m.auto.gen || e.Mode == engine.Insert || m.now().Sub(m.auto.editedAt) < autosaveDelay {
		return m
	}
	m, _ = m.saveQuietly(false)
	return m
}

// saveQuietly saves a dirty buffer through save, with no message. It first
// looks at the disk, so a change the watcher has not reported yet still
// counts, and then never writes over a Note changed or deleted on disk
// (warn repeats the warning for a changed one), nor creates a new Note
// with no text. failed reports a write that went wrong; save says why.
func (m Model) saveQuietly(warn bool) (_ Model, failed bool) {
	if !m.ed.Engine().Dirty || m.path() == "" {
		return m, false
	}
	stale := m.file.stale
	m = m.checkDisk()
	f := m.file
	switch {
	case f.stale:
		if warn && stale { // checkDisk warns when it finds the change
			m = m.say(staleWarning, true)
		}
		return m, false
	case f.deleted, !m.ed.Engine().Dirty, m.blankNew():
		return m, false
	}
	m, ok := m.save()
	return m, !ok
}

// blank reports whether the buffer holds no text but whitespace.
func (m Model) blank() bool { return strings.TrimSpace(m.ed.Engine().Buf.String()) == "" }

// blankNew reports whether the buffer is a Note not yet on disk with no
// text: there is nothing to lose by closing it.
func (m Model) blankNew() bool { return !m.file.exists && !m.file.deleted && m.blank() }
