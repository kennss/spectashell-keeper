// clear_test.go
// Author: Kennt Kim
// Created: 2026-11-23 · Last updated: 2026-11-23
//
// Purpose: Clear (the user's Command-K, term.go): the history and the rows above the cursor's
// line go, that line moves to the top with what is typed at it and the cursor with it; a line
// wrapped onto the cursor's row moves whole; on the alternate screen only the history goes; and
// the views are told the history was cleared (HistoryClears) and get the moved rows by their
// versions.

package term

import "testing"

func TestClearKeepsTheCursorsLineAtTheTop(t *testing.T) {
	f := newFixture(t, 10, 4)
	f.write("one\r\ntwo\r\nthree\r\nfour\r\nfive\r\n$ ls")
	if len(f.history()) == 0 {
		t.Fatal("the test needs history")
	}
	clears := f.term.HistoryClears()
	f.term.Clear()
	f.expectScreen("$ ls", "", "", "")
	if h := f.history(); len(h) != 0 {
		t.Errorf("history %q, want none", h)
	}
	if c := f.term.Cursor(); c.Column != 4 || c.Row != 0 {
		t.Errorf("cursor at %d,%d, want 4,0", c.Column, c.Row)
	}
	if f.term.HistoryClears() != clears+1 {
		t.Error("the views were not told the history was cleared")
	}
	// Typing goes on where it was.
	f.write(" -l")
	f.expectScreen("$ ls -l", "", "", "")
}

func TestClearMovesAWrappedLineWhole(t *testing.T) {
	f := newFixture(t, 10, 4)
	f.write("old\r\n$ echo abcdefghij")
	f.expectScreen("old", "$ echo abc", "defghij", "")
	f.term.Clear()
	f.expectScreen("$ echo abc", "defghij", "", "")
	if c := f.term.Cursor(); c.Column != 7 || c.Row != 1 {
		t.Errorf("cursor at %d,%d, want 7,1", c.Column, c.Row)
	}
}

func TestClearOnTheAlternateScreenClearsOnlyTheHistory(t *testing.T) {
	f := newFixture(t, 10, 3)
	f.write("a\r\nb\r\nc\r\nd\r\n")
	f.write("\x1b[?1049h\x1b[Hfull\r\nscreen")
	f.term.Clear()
	f.expectScreen("full", "screen", "")
	if h := f.history(); len(h) != 0 {
		t.Errorf("history %q, want none", h)
	}
}

func TestClearChangesTheMovedRowsVersions(t *testing.T) {
	f := newFixture(t, 10, 3)
	f.write("a\r\nb\r\n$ ")
	before := make([]uint64, 3)
	for y := range before {
		before[y] = f.term.Line(y).Version
	}
	f.term.Clear()
	for y := range before {
		if f.term.Line(y).Version == before[y] {
			t.Errorf("row %d keeps its version: the views would not redraw it", y)
		}
	}
}
