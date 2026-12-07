package main

import "testing"

func TestFindings(t *testing.T) {
	cases := []struct {
		name string
		body string
		want int
	}{
		{"cross-repo PR, the 2026-11-23 body", "Shutdown hook (fix nanostack-dev/echopoint#984)", 1},
		{"same-repo number", "Fixes #12", 1},
		{"colon form", "Closes: #12", 1},
		{"past tense", "resolved #3 and closed #4", 2},
		{"URL form", "fix https://github.com/nanostack-dev/echopoint/pull/984", 1},
		{"see is fine", "See nanostack-dev/echopoint#984", 0},
		{"keyword without a reference", "Fixes the drain timeout", 0},
		{"word containing a keyword", "prefix #12 and unfixed #3", 0},
		{"inline code", "The rule bans `fix #N` in bodies", 0},
		{"fenced block", "```\nfixes #12\n```\nafter", 0},
		{"after a fence closes", "```\nx\n```\nfixes #12", 1},
	}
	for _, c := range cases {
		if got := findings(c.body); len(got) != c.want {
			t.Errorf("%s: got %d findings %v, want %d", c.name, len(got), got, c.want)
		}
	}
}
