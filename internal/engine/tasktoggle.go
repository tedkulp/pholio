package engine

// toggleTask turns the cursor line into a Task by adding an empty checkbox
// after its indent and list marker (adding "- " when it has none), or back
// into a plain item by removing its checkbox. The cursor stays on the same
// text; a cursor inside the prefix ends at the end of the new prefix.
func (e *Engine) toggleTask() {
	line := e.line(e.Cur.Line)
	var at, end int // the byte range replaced, and the end of the old prefix
	var with string
	if m := listRe.FindStringSubmatch(line); m == nil {
		at = firstNonBlank(line)
		end, with = at, "- [ ] "
	} else if m[4] == "" {
		at = len(m[0])
		end, with = at, "[ ] "
	} else {
		at = len(m[1]) + len(m[2]) + len(m[3])
		end = len(m[0])
	}
	col := e.Cur.Col
	e.del(Pos{e.Cur.Line, at}, Pos{e.Cur.Line, end})
	e.ins(Pos{e.Cur.Line, at}, with)
	if newEnd := at + len(with); col <= end {
		e.Cur.Col = newEnd
	} else {
		e.Cur.Col = col - end + newEnd
	}
}
