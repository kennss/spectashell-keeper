// triggerfilter.go
// Author: Kennt Kim
// Created: 2026-11-23 · Last updated: 2026-11-23
//
// Purpose: a quick test before a trigger's pattern runs on a finished line (triggers.go): the
// literal text any match of the pattern must contain, one of a few. A line holding none of them
// cannot match, so the pattern is not run on it (a prefilter, as RE2's).
//
// Notes:
//   - Measured 2026-11-23 against iTerm2: the four default triggers made the emulator eleven times
//     slower on 20 MB of source text (0.34 s → 3.9 s), and a big `cat` three times slower than
//     iTerm2's. Go's regexp finds an alternation of literals without a common prefix
//     ("Segmentation fault|core dumped") by trying the pattern at every byte of every line. With
//     this filter, and the line's text built in a buffer reused from line to line, 0.46 s.
//   - The literals come from the parsed pattern (regexp/syntax): a literal is needed; a
//     concatenation needs what any one of its parts needs, so the part whose shortest literal is the
//     longest is kept (the rarest), and literal parts next to each other are one literal; an
//     alternation needs one of what its branches need; a capture, a plus and a repeat of at least
//     once need what they hold. Anything else (a class, an optional or starred part, an empty-width
//     assertion such as ^) needs nothing, and a pattern that needs nothing runs on every line.
//   - A case-insensitive literal is compared case-folded as regexp folds it, every rune taken to the
//     least of its unicode.SimpleFold orbit (K, k and the Kelvin sign alike), so the filter never
//     refuses a line its pattern would match.

package term

import (
	"bytes"
	"regexp"
	"regexp/syntax"
	"unicode"
	"unicode/utf8"
)

// literal is text a match must contain; fold: compared case-folded (foldText).
type literal struct {
	text []byte
	fold bool
}

// triggerText is a finished line's text as the triggers read it, and its case-folded form, made for the
// first case-insensitive literal and kept for the line's other triggers. Its buffers are reused from
// line to line.
type triggerText struct {
	text, folded []byte
	foldedMade   bool
}

// triggerFilter is one trigger's quick test: a line must hold one of needs; none: always run.
type triggerFilter struct {
	needs []literal
}

// newTriggerFilter reads what any match of re must contain.
func newTriggerFilter(re *regexp.Regexp) triggerFilter {
	parsed, err := syntax.Parse(re.String(), syntax.Perl)
	if err != nil {
		return triggerFilter{}
	}
	return triggerFilter{needs: required(parsed)}
}

// mayMatch reports whether the line can match: it holds one of the needed literals.
func (f triggerFilter) mayMatch(line *triggerText) bool {
	if f.needs == nil {
		return true
	}
	for _, l := range f.needs {
		if !l.fold {
			if bytes.Contains(line.text, l.text) {
				return true
			}
			continue
		}
		if !line.foldedMade {
			line.folded = appendFolded(line.folded[:0], line.text)
			line.foldedMade = true
		}
		if bytes.Contains(line.folded, l.text) {
			return true
		}
	}
	return false
}

// required is the literals one of which every match of re contains, or nil when that cannot be told.
func required(re *syntax.Regexp) []literal {
	switch re.Op {
	case syntax.OpLiteral:
		return literalOf(re.Rune, re.Flags&syntax.FoldCase != 0)
	case syntax.OpCapture, syntax.OpPlus:
		return required(re.Sub[0])
	case syntax.OpRepeat:
		if re.Min >= 1 {
			return required(re.Sub[0])
		}
	case syntax.OpConcat:
		var best []literal
		consider := func(set []literal) {
			if set != nil && (best == nil || shortest(set) > shortest(best)) {
				best = set
			}
		}
		// Literal parts in a row are one literal of the match.
		var run []rune
		runFold := false
		flush := func() {
			consider(literalOf(run, runFold))
			run = nil
		}
		for _, sub := range re.Sub {
			if sub.Op == syntax.OpLiteral {
				fold := sub.Flags&syntax.FoldCase != 0
				if len(run) > 0 && fold != runFold {
					flush()
				}
				run, runFold = append(run, sub.Rune...), fold
				continue
			}
			if len(run) > 0 {
				flush()
			}
			consider(required(sub))
		}
		if len(run) > 0 {
			flush()
		}
		return best
	case syntax.OpAlternate:
		var all []literal
		for _, sub := range re.Sub {
			set := required(sub)
			if set == nil {
				return nil
			}
			all = append(all, set...)
		}
		return all
	}
	return nil
}

func literalOf(runes []rune, fold bool) []literal {
	if len(runes) == 0 {
		return nil
	}
	text := []byte(string(runes))
	if fold {
		text = appendFolded(nil, text)
	}
	return []literal{{text: text, fold: fold}}
}

// shortest is the length of the shortest literal of set, in bytes.
func shortest(set []literal) int {
	n := -1
	for _, l := range set {
		if n < 0 || len(l.text) < n {
			n = len(l.text)
		}
	}
	return n
}

// appendFolded appends s to dst with every rune taken to the least rune of its case-folding orbit.
func appendFolded(dst, s []byte) []byte {
	for len(s) > 0 {
		if c := s[0]; c < utf8.RuneSelf {
			// ASCII: the orbit's least is the capital (k's includes the Kelvin sign, which is larger).
			if 'a' <= c && c <= 'z' {
				c -= 'a' - 'A'
			}
			dst = append(dst, c)
			s = s[1:]
			continue
		}
		r, n := utf8.DecodeRune(s)
		s = s[n:]
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			least = min(least, f)
		}
		dst = utf8.AppendRune(dst, least)
	}
	return dst
}
