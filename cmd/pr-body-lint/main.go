// Command pr-body-lint refuses a pull request body that uses a GitHub closing
// keyword (close, fix, resolve and their forms) on an issue or pull request
// reference. When the pull request merges, GitHub closes every item such a
// keyword names, in any repository the author can write to: on 2026-11-23
// nanostack-framework#127's body "(fix nanostack-dev/echopoint#984)" closed the
// echopoint fix PR #984 unmerged, and the fix waited 13 days (echopoint
// docs/postmortems/2026-11-23-runner-long-poll-cut-by-rollout-drain.md).
//
// Cite other items with "see" instead. Code spans and fenced code blocks are
// ignored, as GitHub ignores them.
//
// Usage: pr-body-lint < body.md
//
// It prints one line per finding and exits 1 when there is any.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// A keyword, an optional colon, whitespace, then #N, owner/repo#N or a
// github.com issue or pull URL (GitHub's own reference forms).
var closing = regexp.MustCompile(`(?i)\b(close[sd]?|fix(?:e[sd])?|resolve[sd]?)\b:?\s+((?:[\w.-]+/[\w.-]+)?#\d+|https://github\.com/[\w.-]+/[\w.-]+/(?:issues|pull)/\d+)\b`)

var (
	fence      = regexp.MustCompile("^\\s*(```|~~~)")
	inlineCode = regexp.MustCompile("`[^`]*`")
)

// findings returns "line N: <match>" for every closing reference outside code.
func findings(body string) []string {
	var out []string
	inFence := false
	sc := bufio.NewScanner(strings.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if fence.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		line = inlineCode.ReplaceAllString(line, "")
		for _, m := range closing.FindAllString(line, -1) {
			out = append(out, fmt.Sprintf("line %d: %q", n, m))
		}
	}
	return out
}

func main() {
	body, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pr-body-lint:", err)
		os.Exit(2)
	}
	found := findings(string(body))
	for _, f := range found {
		fmt.Printf("::error::PR body %s is a GitHub closing keyword: merging closes that item, even another repository's pull request. Write \"see <ref>\" instead.\n", f)
	}
	if len(found) > 0 {
		os.Exit(1)
	}
}
