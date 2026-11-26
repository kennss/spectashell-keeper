// triggerfilter_test.go
// Author: Kennt Kim
// Created: 2026-11-23 · Last updated: 2026-11-23
//
// Purpose: the triggers' quick test (triggerfilter.go): the literals read from the default patterns
// and others; a line any pattern matches is never refused, case-folded ones too (the Kelvin sign
// and the long s fold with k and s); a pattern that needs nothing runs on every line; and a
// case-insensitive trigger still finds its line through a terminal.

package term

import (
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func needsOf(pattern string) []string {
	var out []string
	for _, l := range newTriggerFilter(regexp.MustCompile(pattern)).needs {
		out = append(out, string(l.text))
	}
	slices.Sort(out)
	return out
}

func TestTriggerFilterReadsWhatAMatchNeeds(t *testing.T) {
	for _, c := range []struct {
		pattern string
		want    []string
	}{
		// The four default triggers (sdTermKit's TriggerBook).
		{`CUDA out of memory|torch\.OutOfMemoryError|CUDA error: out of memory`, []string{"CUDA error: out of memory", "CUDA out of memory", "torch.OutOfMemoryError"}},
		{`^Traceback \(most recent call last\):`, []string{"Traceback (most recent call last):"}},
		{`^Killed$|Out of memory: Killed process`, []string{"Killed", "Out of memory: Killed process"}},
		{`Segmentation fault|core dumped`, []string{"Segmentation fault", "core dumped"}},
		// The rarest part of a concatenation; a repeat of at least once; a capture.
		{`[0-9]+ errors? found`, []string{" error"}},
		{`(warn|fail)(ed)+`, []string{"fail", "warn"}},
		{`x{2,}yz`, []string{"yz"}},
		// Case-insensitive: folded.
		{`(?i)error`, []string{"ERROR"}},
		// Nothing needed.
		{`a*`, nil},
		{`[A-Z]{3}`, nil},
		{`foo|.*`, nil},
	} {
		got := needsOf(c.pattern)
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: needs %q, want %q", c.pattern, got, c.want)
		}
	}
}

func TestTriggerFilterNeverRefusesALineThePatternMatches(t *testing.T) {
	patterns := []string{
		`CUDA out of memory|torch\.OutOfMemoryError|CUDA error: out of memory`,
		`^Traceback \(most recent call last\):`, `^Killed$|Out of memory: Killed process`,
		`Segmentation fault|core dumped`, `(?i)error`, `(?i)k+s`, `(?i)straße`, `[0-9]+ errors? found`,
		`(warn|fail)(ed)+`, `x{2,}yz`, `(?i:FAIL)ed|ok`, `가나+다`, `a*`, `^$`,
	}
	words := []string{"error", "ERROR", "Error", "eRRoR", "K", "k", "K", "s", "S", "ſ", "straße",
		"STRASSE", "Straße", "CUDA", "out of memory", "CUDA error: out of memory", "torch.OutOfMemoryError",
		"Traceback (most recent call last):", "Killed", "Out of memory: Killed process", "Segmentation fault",
		"core dumped", "3 errors found", "1 error found", "warned", "failed", "faileded", "xxyz", "xyz",
		"FAILed", "failED", "ok", "가나다", "가나나다", " ", "x", "-", "é"}
	rng := rand.New(rand.NewPCG(1, 2))
	for _, p := range patterns {
		re := regexp.MustCompile(p)
		f := newTriggerFilter(re)
		matched := 0
		for range 4000 {
			var parts []string
			for range 1 + rng.IntN(4) {
				parts = append(parts, words[rng.IntN(len(words))])
			}
			line := strings.Join(parts, "")
			if rng.IntN(2) == 0 {
				line = strings.Join(parts, " ")
			}
			if re.MatchString(line) {
				matched++
				if !f.mayMatch(&triggerText{text: []byte(line)}) {
					t.Fatalf("%q matches %q, but the filter refused it", p, line)
				}
			}
		}
		if matched == 0 && p != `^$` {
			t.Errorf("%q: no line matched; the test proves nothing for it", p)
		}
	}
}

func TestTriggerFilterSkipsALineWithoutWhatAMatchNeeds(t *testing.T) {
	f := newTriggerFilter(regexp.MustCompile(`Segmentation fault|core dumped`))
	if f.mayMatch(&triggerText{text: []byte("let segmentation = fault // a line of source")}) {
		t.Error("a line without either literal was not skipped")
	}
	if !newTriggerFilter(regexp.MustCompile(`[A-Z]{3}`)).mayMatch(&triggerText{text: []byte("anything")}) {
		t.Error("a pattern that needs nothing must run on every line")
	}
}

func TestACaseInsensitiveTriggerStillFindsItsLine(t *testing.T) {
	f := newTriggerFixture(t, 40, 4, Trigger{ID: "err", Pattern: regexp.MustCompile(`(?i)error`), Highlight: true, Notify: true})
	f.write("all fine\r\nAn ERROR here\r\nKelvin Error\r\n")
	if len(f.hits) != 2 || f.hits[0].Line != "An ERROR here" || f.hits[1].Line != "Kelvin Error" {
		t.Fatalf("hits %+v", f.hits)
	}
	if got := f.highlighted(1); !slices.Equal(got, []int{3, 4, 5, 6, 7}) {
		t.Errorf("highlighted %v", got)
	}
}
