package engine

import "testing"

func TestInsertMode(t *testing.T) {
	runTable(t, []tcase{
		{"i", "a|c", "ib<esc>", "a|bc"},
		{"a", "a|c", "ab<esc>", "ac|b"},
		{"a on empty line", "|", "ax<esc>", "|x"},
		{"I", "  ab|c", "Ix<esc>", "  |xabc"},
		{"A", "a|bc", "Ax<esc>", "abc|x"},
		{"o", "|  a\nb", "ox<esc>", "  a\n  |x\nb"},
		{"O", "  |a", "Ox<esc>", "  |x\n  a"},
		{"esc moves left", "|", "iabc<esc>", "ab|c"},
		{"ctrl+c leaves insert", "|", "iab<ctrl+c>", "a|b"},
		{"multibyte text", "|", "iЖ👍🏽<esc>", "Ж|👍🏽"},
		{"enter splits", "ab|cd", "i<enter><esc>", "ab\n|cd"},
		{"enter keeps indent", "  ab|", "a<enter>x<esc>", "  ab\n  |x"},
		{"backspace", "ab|c", "i<backspace><esc>", "|ac"},
		{"backspace joins lines", "a\n|b", "i<backspace><esc>", "|ab"},
		{"backspace grapheme", "x👍🏽|y", "i<backspace><esc>", "|xy"},
		{"delete", "a|bc", "i<delete><esc>", "|ac"},
		{"delete joins lines", "a|\nb", "a<delete><esc>", "|ab"},
		{"ctrl+w", "foo bar|", "a<ctrl+w><esc>", "foo| "},
		{"ctrl+w punct", "foo.bar|", "a<ctrl+w><ctrl+w><esc>", "fo|o"},
		{"ctrl+u", "  foo bar|", "a<ctrl+u><esc>", " | "},
		{"ctrl+u at indent", "  |foo", "i<ctrl+u><esc>", "|foo"},
		{"tab", "|a", "i<tab><esc>", "|\ta"},
		{"left right", "a|bc", "i<left>x<right><right>y<esc>", "xab|yc"},
		{"up down", "abc\nd|ef", "i<up>x<down>y<esc>", "axbc\nde|yf"},
		{"alt+x is esc then x", "|a", "iX<alt+l>", "X|a"},
	})
}

// Most results are shown before esc, so "|" is the insert-mode cursor.
func TestCheckboxToggle(t *testing.T) {
	runTable(t, []tcase{
		{"plain line", "fo|o", "i<ctrl+t>", "- [ ] fo|o"},
		{"plain line keeps indent", "  fo|o", "i<ctrl+t>", "  - [ ] fo|o"},
		{"empty line", "|", "i<ctrl+t>", "- [ ] |"},
		{"whitespace-only line", "  |", "a<ctrl+t>", "  - [ ] |"},
		{"dash bullet", "- fo|o", "i<ctrl+t>", "- [ ] fo|o"},
		{"star bullet", "* fo|o", "i<ctrl+t>", "* [ ] fo|o"},
		{"plus bullet", "+ fo|o", "i<ctrl+t>", "+ [ ] fo|o"},
		{"numbered dot", "1. fo|o", "i<ctrl+t>", "1. [ ] fo|o"},
		{"numbered paren", "1) fo|o", "i<ctrl+t>", "1) [ ] fo|o"},
		{"open task", "- [ ] fo|o", "i<ctrl+t>", "- fo|o"},
		{"done task", "- [x] fo|o", "i<ctrl+t>", "- fo|o"},
		{"in-progress task", "- [/] fo|o", "i<ctrl+t>", "- fo|o"},
		{"cancelled task", "- [-] fo|o", "i<ctrl+t>", "- fo|o"},
		{"numbered task", "1. [x] fo|o", "i<ctrl+t>", "1. fo|o"},
		{"nested task", "  * [ ] fo|o", "i<ctrl+t>", "  * fo|o"},
		{"twice restores line and cursor", "- fo|o", "i<ctrl+t><ctrl+t>", "- fo|o"},
		{"cursor stays on text", "- foo |bar", "i<ctrl+t>", "- [ ] foo |bar"},
		{"cursor at line start", "|foo", "i<ctrl+t>", "- [ ] |foo"},
		{"cursor in indent", " | foo", "i<ctrl+t>", "  - [ ] |foo"},
		{"cursor in bullet", "|- foo", "i<ctrl+t>", "- [ ] |foo"},
		{"cursor in checkbox", "- [|x] foo", "i<ctrl+t>", "- |foo"},
		{"cursor at end", "- foo|", "a<ctrl+t>", "- [ ] foo|"},
		{"metadata untouched", "- fo|o 📅 2026-12-01 ⏫", "i<ctrl+t>", "- [ ] fo|o 📅 2026-12-01 ⏫"},
		{"stays in insert", "fo|o", "i<ctrl+t>x<esc>", "- [ ] fo|xo"},
		{"undo with insert", "- fo|o", "i<ctrl+t>x<esc>u", "- fo|o"},
		{"dot repeats", "- f|oo\n- bar", "i<ctrl+t>x<esc>j0.", "- [ ] fxoo\n- [ ] |xbar"},
		{"normal mode does nothing", "- fo|o", "<ctrl+t>", "- fo|o"},
		{"visual mode does nothing", "- fo|o", "v<ctrl+t><esc>", "- fo|o"},
	})
}

func TestListContinuation(t *testing.T) {
	runTable(t, []tcase{
		{"enter bullet", "- a|", "a<enter>b<esc>", "- a\n- |b"},
		{"enter star", "  * a|", "a<enter>b<esc>", "  * a\n  * |b"},
		{"enter numbered", "1. a|", "a<enter>b<esc>", "1. a\n2. |b"},
		{"enter numbered paren", "9) a|", "a<enter>b<esc>", "9) a\n10) |b"},
		{"enter task", "- [x] a|", "a<enter>b<esc>", "- [x] a\n- [ ] |b"},
		{"enter ends empty item", "- a|", "a<enter><enter>b<esc>", "- a\n|b"},
		{"enter before bullet does not continue", "|- a", "i<enter><esc>", "\n|- a"},
		{"o task", "|- [ ] one", "otwo<esc>", "- [ ] one\n- [ ] tw|o"},
		{"o numbered", "|1. one", "otwo<esc>", "1. one\n2. tw|o"},
		{"o bullet", "|- one", "otwo<esc>", "- one\n- tw|o"},
		{"o keeps nested indent", "|  - one", "otwo<esc>", "  - one\n  - tw|o"},
		{"enter splits item text", "- ab|cd", "i<enter>x<esc>", "- ab\n- |xcd"},
		{"enter in-progress task", "- [/] a|", "a<enter>b<esc>", "- [/] a\n- [ ] |b"},
		{"enter cancelled task", "* [-] a|", "a<enter>b<esc>", "* [-] a\n* [ ] |b"},
		{"enter ends empty numbered item", "1. a|", "a<enter><enter>b<esc>", "1. a\n|b"},
		{"enter ends empty task", "- [ ] a|", "a<enter><enter>b<esc>", "- [ ] a\n|b"},
		{"enter ends empty nested item", "  - a|", "a<enter><enter>b<esc>", "  - a\n|b"},
		{"enter ends bare checkbox item", "- [ ]|", "a<enter>b<esc>", "|b"},
	})
}

func TestListContinuationOff(t *testing.T) {
	for _, c := range []tcase{
		{"enter keeps indent only", "  - a|", "a<enter>b<esc>", "  - a\n  |b"},
		{"o keeps indent only", "|1. a", "ob<esc>", "1. a\n|b"},
		{"tab inserts literal tab", "- it|em", "i<tab><esc>", "- it|\tem"},
		{"shift+tab does nothing", "\t- it|em", "i<shift+tab>X<esc>", "\t- it|Xem"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := load(c.in)
			e.ListContinuation = false
			feed(e, c.keys)
			if g := show(e); g != c.want {
				t.Errorf("%q + %q\n got: %q\nwant: %q", c.in, c.keys, g, c.want)
			}
		})
	}
}

func TestInsertListIndent(t *testing.T) {
	runTable(t, []tcase{
		{"tab indents item", "- it|em", "i<tab>X<esc>", "\t- it|Xem"},
		{"tab cursor before marker", "|- item", "i<tab>X<esc>", "\t|X- item"},
		{"tab indents numbered", "1. a|", "a<tab>b<esc>", "\t1. a|b"},
		{"tab indents task", "- [ ] t|", "a<tab><esc>", "\t- [ ] |t"},
		{"tab twice", "- a|", "a<tab><tab>b<esc>", "\t\t- a|b"},
		{"shift+tab outdents task", "\t- [ ] ta|sk", "i<shift+tab>X<esc>", "- [ ] ta|Xsk"},
		{"shift+tab outdents spaces", "    1. it|em", "i<shift+tab>X<esc>", "1. it|Xem"},
		{"shift+tab six spaces", "      - a|", "a<shift+tab>b<esc>", "  - a|b"},
		{"shift+tab no indent", "- it|em", "i<shift+tab>X<esc>", "- it|Xem"},
		{"shift+tab clamps cursor", "  |  - a", "i<shift+tab>X<esc>", "|X- a"},
		{"shift+tab clamps to text", " |     - a", "i<shift+tab>X<esc>", "  |X- a"},
		{"shift+tab cursor in kept indent goes to text", "    |  - a", "i<shift+tab>X<esc>", "  |X- a"},
		{"tab plain text", "plain| text", "i<tab><esc>", "plain|\t text"},
		{"shift+tab plain text", "\tpl|ain", "i<shift+tab>X<esc>", "\tpl|Xain"},
		{"undo tab indent", "- it|em", "i<tab><esc>u", "- it|em"},
		{"dot repeats tab indent", "- a|", "a<tab><esc>.", "\t\t- |a"},
		{"tab indent then type is one change", "- a|", "a<tab>b<esc>u", "- |a"},
	})
}

// shift+tab on an unindented item changes nothing, so it leaves no undo
// step, does not dirty the buffer and does not bump its version.
func TestShiftTabWithNoIndentIsNotAnEdit(t *testing.T) {
	e := load("- it|em")
	ver := e.Buf.Version()
	feed(e, "i<shift+tab><esc>")
	if e.Dirty || e.Buf.Version() != ver || len(e.undo) != 0 {
		t.Errorf("dirty %v, version changed %v, %d undo steps; want none", e.Dirty, e.Buf.Version() != ver, len(e.undo))
	}
}

func TestPasteInInsertMode(t *testing.T) {
	e := load("a|b")
	feed(e, "i")
	e.Paste("x\r\ny")
	feed(e, "<esc>")
	if g, w := show(e), "ax\n|yb"; g != w {
		t.Errorf("got %q, want %q", g, w)
	}
	e.Paste("zzz") // ignored outside insert mode
	if g, w := show(e), "ax\n|yb"; g != w {
		t.Errorf("paste in normal mode: got %q, want %q", g, w)
	}
}

func TestModeAndDirty(t *testing.T) {
	e := New("abc")
	if e.Mode != Normal || e.Dirty {
		t.Fatalf("new engine: mode %v dirty %v", e.Mode, e.Dirty)
	}
	feed(e, "i")
	if e.Mode != Insert || e.Mode.String() != "INSERT" {
		t.Fatalf("after i: mode %v", e.Mode)
	}
	feed(e, "x<esc>")
	if e.Mode != Normal || e.Mode.String() != "NORMAL" || !e.Dirty {
		t.Fatalf("after esc: mode %v dirty %v", e.Mode, e.Dirty)
	}
}
