package engine

// toggleCheckbox adds an empty checkbox to the cursor line after its indent and
// list marker (adding "- " when it has none), or removes the checkbox it
// has. The cursor stays on the same text; a cursor inside the prefix ends
// at the end of the new prefix.
func (e *Engine) toggleCheckbox() {
	line := e.line(e.Cur.Line)
	// [at, oldEnd) is replaced by insert; oldEnd is also where the old
	// prefix ends.
	var at, oldEnd int
	var insert string
	if m := listRe.FindStringSubmatch(line); m == nil {
		at = firstNonBlank(line)
		oldEnd, insert = at, "- [ ] "
	} else if checkbox := m[4]; checkbox == "" {
		at = len(m[0])
		oldEnd, insert = at, "[ ] "
	} else {
		oldEnd = len(m[0])
		at = oldEnd - len(checkbox)
	}
	col := e.Cur.Col
	e.del(Pos{e.Cur.Line, at}, Pos{e.Cur.Line, oldEnd})
	e.ins(Pos{e.Cur.Line, at}, insert)
	newEnd := at + len(insert)
	if col <= oldEnd {
		e.Cur.Col = newEnd
	} else {
		e.Cur.Col = col - oldEnd + newEnd
	}
}
