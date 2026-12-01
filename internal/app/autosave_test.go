package app_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tedkulp/pholio/internal/app"
	"github.com/tedkulp/pholio/internal/config"
	"github.com/tedkulp/pholio/internal/seam"
	"github.com/tedkulp/pholio/internal/seam/seamtest"
	"github.com/tedkulp/pholio/internal/watch"
)

// autosaving opens file in fsys with a stopped clock, the way pholio
// starts, with the user config holding userConfig.
func autosaving(t *testing.T, fsys *seamtest.MemFS, file, userConfig string) (app.Model, *seamtest.Clock) {
	t.Helper()
	if userConfig != "" {
		if err := fsys.WriteFile(config.UserConfigPath(dirs), []byte(userConfig)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := fsys.ReadFile("/vault/.pholio/config.toml"); err != nil {
		if err := fsys.WriteFile("/vault/.pholio/config.toml", nil); err != nil {
			t.Fatal(err)
		}
	}
	s, err := config.Startup(fsys, dirs, "/home/u", file)
	if err != nil {
		t.Fatal(err)
	}
	clock := seamtest.NewClock(time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC))
	m, err := app.New(app.Deps{FS: fsys, Clock: clock}, file)
	if err != nil {
		t.Fatal(err)
	}
	return resize(m.WithSession(s), 80, 12), clock
}

// idle lets d pass and delivers the pending auto-save tick, as the
// program would once the timer fires.
func idle(m app.Model, clock *seamtest.Clock, d time.Duration) app.Model {
	clock.Advance(d)
	next, _ := m.Update(m.AutosaveTick())
	return next.(app.Model)
}

func onDisk(t *testing.T, fsys *seamtest.MemFS, path string) string {
	t.Helper()
	data, err := fsys.ReadFile(path)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(data)
}

func TestLeavingInsertModeSaves(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\n"})
	m, _ := autosaving(t, fsys, "/vault/a.md", "")

	m = press(typeKeys(m, "Ahi"), esc)

	if got := onDisk(t, fsys, "/vault/a.md"); got != "onehi\n" {
		t.Errorf("disk = %q, want the typed text saved", got)
	}
	if strings.Contains(statusLine(m), "[+]") {
		t.Errorf("status = %q, still marked unsaved", statusLine(m))
	}
	if got := messageLine(m); got != "" {
		t.Errorf("message = %q, want auto-save to be silent", got)
	}
}

func TestStayingInInsertModeDoesNotSave(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\n"})
	m, clock := autosaving(t, fsys, "/vault/a.md", "")

	_ = idle(typeKeys(m, "Ahi"), clock, 5*time.Second)

	if got := onDisk(t, fsys, "/vault/a.md"); got != "one\n" {
		t.Errorf("disk = %q, want nothing saved while inserting", got)
	}
}

func TestANormalModeEditSavesOnceIdle(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\ntwo\n"})
	m, clock := autosaving(t, fsys, "/vault/a.md", "")

	m = idle(typeKeys(m, "dd"), clock, 500*time.Millisecond)
	if got := onDisk(t, fsys, "/vault/a.md"); got != "one\ntwo\n" {
		t.Fatalf("disk = %q, saved before the idle delay", got)
	}
	m = idle(m, clock, 600*time.Millisecond)

	if got := onDisk(t, fsys, "/vault/a.md"); got != "two\n" {
		t.Errorf("disk = %q, want the edit saved once idle", got)
	}
	if got := messageLine(m); got != "" {
		t.Errorf("message = %q, want auto-save to be silent", got)
	}
}

// countingFS counts writes to one path.
type countingFS struct {
	*seamtest.MemFS
	path   string
	writes int
}

func (f *countingFS) WriteFile(name string, data []byte) error {
	if name == f.path {
		f.writes++
	}
	return f.MemFS.WriteFile(name, data)
}

func TestEditsWithinTheIdleDelaySaveOnceAfterTheLast(t *testing.T) {
	mem := seamtest.NewMemFS(map[string]string{
		"/vault/a.md": "one\ntwo\nthree\n", "/vault/.pholio/config.toml": "",
	})
	fsys := &countingFS{MemFS: mem, path: "/vault/a.md"}
	s, err := config.Startup(fsys, dirs, "/home/u", "/vault/a.md")
	if err != nil {
		t.Fatal(err)
	}
	clock := seamtest.NewClock(time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC))
	m, err := app.New(app.Deps{FS: fsys, Clock: clock}, "/vault/a.md")
	if err != nil {
		t.Fatal(err)
	}
	m = m.WithSession(s)

	m = typeKeys(m, "x")
	stale := m.AutosaveTick()
	clock.Advance(600 * time.Millisecond)
	m = typeKeys(m, "x")
	clock.Advance(600 * time.Millisecond)
	m = typeKeys(m, "u")
	clock.Advance(600 * time.Millisecond)
	next, _ := m.Update(stale) // the first edit's tick, superseded
	m = next.(app.Model)
	if fsys.writes != 0 {
		t.Fatalf("%d writes before the last edit went idle", fsys.writes)
	}
	_ = idle(m, clock, 500*time.Millisecond)

	if fsys.writes != 1 {
		t.Errorf("%d writes, want 1", fsys.writes)
	}
	if got := onDisk(t, mem, "/vault/a.md"); got != "ne\ntwo\nthree\n" {
		t.Errorf("disk = %q", got)
	}
}

// failingFS refuses every write.
type failingFS struct{ *seamtest.MemFS }

func (failingFS) WriteFile(string, []byte) error { return errors.New("disk full") }

func TestAFailedAutoSaveSaysSoAndStaysUnsaved(t *testing.T) {
	fsys := failingFS{seamtest.NewMemFS(map[string]string{
		"/vault/a.md": "one\n", "/vault/.pholio/config.toml": "",
	})}
	s, err := config.Startup(fsys, dirs, "/home/u", "/vault/a.md")
	if err != nil {
		t.Fatal(err)
	}
	m, err := app.New(app.Deps{FS: fsys}, "/vault/a.md")
	if err != nil {
		t.Fatal(err)
	}
	m = resize(m.WithSession(s), 80, 12)

	m = press(typeKeys(m, "Ahi"), esc)

	if got := messageLine(m); !strings.Contains(got, "disk full") {
		t.Errorf("message = %q, want the write error", got)
	}
	if !strings.Contains(statusLine(m), "[+]") {
		t.Errorf("status = %q, want it still unsaved", statusLine(m))
	}
}

func TestAutosaveOffOnlySavesOnW(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\ntwo\n", "/vault/b.md": "b\n"})
	m, clock := autosaving(t, fsys, "/vault/a.md", "autosave = false\n")

	m = idle(press(typeKeys(m, "Ahi"), esc), clock, 5*time.Second)
	m = idle(typeKeys(m, "dd"), clock, 5*time.Second)

	if got := onDisk(t, fsys, "/vault/a.md"); got != "one\ntwo\n" {
		t.Fatalf("disk = %q, want nothing saved with autosave off", got)
	}
	m = ex(m, "new b")
	if got := messageLine(m); !strings.HasPrefix(got, "Save changes to a.md?") {
		t.Errorf("message = %q, want the switch prompt", got)
	}
	_ = ex(press(m, esc), "w")
	if got := onDisk(t, fsys, "/vault/a.md"); got != "two\n" {
		t.Errorf("disk = %q, want :w to save", got)
	}
}

func TestATaskEditorSaveIntoTheOpenNoteIsSavedOnceIdle(t *testing.T) {
	const text = "- [ ] Pay rent\n"
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": text})
	m, clock := autosaving(t, fsys, "/vault/a.md", "")

	m = press(typeKeys(press(taskEditor(m), shiftTab), "  "), enter)
	if got := onDisk(t, fsys, "/vault/a.md"); got != text {
		t.Fatalf("disk = %q, saved before the idle delay", got)
	}
	_ = idle(m, clock, app.AutosaveDelay)

	if got := onDisk(t, fsys, "/vault/a.md"); got != "- [ ] Pay rent [priority:: high]\n" {
		t.Errorf("disk = %q, want the Task Editor's edit saved", got)
	}
}

// watchedAutosaving is autosaving with a Vault watcher over a fake
// Watcher, for changes made outside pholio.
func watchedAutosaving(t *testing.T, fsys *seamtest.MemFS) (app.Model, *seamtest.Clock, *seamtest.Watcher) {
	t.Helper()
	w := seamtest.NewWatcher()
	v := watch.New(fsys, "/vault", watch.Options{Debounce: time.Millisecond})
	if err := v.Watch(w); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = v.Close() })
	s, err := config.Startup(fsys, dirs, "/home/u", "/vault/a.md")
	if err != nil {
		t.Fatal(err)
	}
	clock := seamtest.NewClock(time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC))
	m, err := app.New(app.Deps{FS: fsys, Clock: clock, Watch: v}, "/vault/a.md")
	if err != nil {
		t.Fatal(err)
	}
	return resize(m.WithSession(s), 80, 12), clock, w
}

func TestLeavingInsertModeOverAChangeOnDiskDoesNotSave(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\n"})
	m, clock, w := watchedAutosaving(t, fsys)

	m = typeKeys(m, "Ahi")
	m = change(t, m, fsys, w, "theirs\n")
	m = idle(press(m, esc), clock, 5*time.Second)

	if got := onDisk(t, fsys, "/vault/a.md"); got != "theirs\n" {
		t.Errorf("disk = %q, want the change on disk kept", got)
	}
	if got := messageLine(m); !strings.HasPrefix(got, "File changed on disk") {
		t.Errorf("message = %q, want the stale warning", got)
	}
	if !strings.Contains(statusLine(m), "[changed on disk]") {
		t.Errorf("status = %q", statusLine(m))
	}

	next, cmd := m.Update(ctrlQ)
	if cmd != nil {
		t.Fatal("ctrl+q on a stale buffer quit without asking")
	}
	if got := messageLine(next.(app.Model)); !strings.HasPrefix(got, "Save changes to a.md before quitting?") {
		t.Errorf("message = %q, want the quit question", got)
	}
}

func TestAChangeOnDiskNotYetReportedIsNotOverwritten(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\n"})
	m, _ := autosaving(t, fsys, "/vault/a.md", "")

	m = typeKeys(m, "Ahi")
	if err := fsys.WriteFile("/vault/a.md", []byte("theirs\n")); err != nil {
		t.Fatal(err)
	}
	m = press(m, esc)

	if got := onDisk(t, fsys, "/vault/a.md"); got != "theirs\n" {
		t.Errorf("disk = %q, want the change on disk kept", got)
	}
	if got := messageLine(m); !strings.HasPrefix(got, "File changed on disk") {
		t.Errorf("message = %q, want the stale warning", got)
	}
}

func TestADeletedNoteIsNotRecreated(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\ntwo\n"})
	m, clock, w := watchedAutosaving(t, fsys)
	if err := fsys.Remove("/vault/a.md"); err != nil {
		t.Fatal(err)
	}
	w.Emit(seam.WatchEvent{Path: "/vault/a.md", Op: seam.OpRemove})
	m = settle(t, m)

	m = idle(typeKeys(m, "dd"), clock, 5*time.Second)
	m = idle(press(typeKeys(m, "ihi"), esc), clock, 5*time.Second)

	if _, err := fsys.ReadFile("/vault/a.md"); err == nil {
		t.Error("auto-save recreated the deleted Note")
	}
	if !strings.Contains(statusLine(m), "[deleted]") {
		t.Errorf("status = %q", statusLine(m))
	}
}

func TestANewNoteIsCreatedOnlyOnceItHasText(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\n"})
	m, clock := autosaving(t, fsys, "/vault/a.md", "")

	m = idle(press(typeKeys(ex(m, "new foo"), "i"), esc), clock, 5*time.Second)
	m = ex(m, "new bar") // leaves foo
	if _, err := fsys.ReadFile("/vault/foo.md"); err == nil {
		t.Fatal("a blank new Note was created")
	}
	if m.Path() != "/vault/bar.md" {
		t.Fatalf("open Note = %s, want bar.md without a question", m.Path())
	}

	_ = press(typeKeys(m, "ihello"), esc)

	if got := onDisk(t, fsys, "/vault/bar.md"); got != "hello\n" {
		t.Errorf("bar.md = %q, want it created", got)
	}
}

func TestSwitchingAndQuittingSaveWithoutAsking(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\ntwo\n", "/vault/b.md": "b\n"})
	m, _ := autosaving(t, fsys, "/vault/a.md", "")

	m = ex(typeKeys(m, "dd"), "new b")
	if m.Path() != "/vault/b.md" {
		t.Fatalf("open Note = %s, message %q; want b.md without a question", m.Path(), messageLine(m))
	}
	if got := onDisk(t, fsys, "/vault/a.md"); got != "two\n" {
		t.Errorf("a.md = %q, want it saved before the switch", got)
	}

	next, cmd := typeKeys(m, "x").Update(ctrlQ)
	if !quits(cmd) {
		t.Fatalf("ctrl+q did not quit; message %q", messageLine(next.(app.Model)))
	}
	if got := onDisk(t, fsys, "/vault/b.md"); got != "\n" {
		t.Errorf("b.md = %q, want it saved before quitting", got)
	}
}

func TestSwitchingNotesCancelsThePendingIdleSave(t *testing.T) {
	fsys := seamtest.NewMemFS(map[string]string{"/vault/a.md": "one\ntwo\n", "/vault/b.md": "b\n"})
	m, _ := autosaving(t, fsys, "/vault/a.md", "")

	m = typeKeys(m, "dd")
	pending := m.AutosaveTick() // a.md's idle timer
	m = ex(m, "new b")
	if m.Path() != "/vault/b.md" {
		t.Fatalf("open Note = %s, message %q", m.Path(), messageLine(m))
	}

	if m.AutosaveTick() == pending {
		t.Error("the switch left a.md's idle timer able to save b.md")
	}
}
