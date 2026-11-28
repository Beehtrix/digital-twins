package gitmodel

import (
	"slices"
	"strconv"
	"strings"
)

// Status is how a file differs between two trees.
type Status string

// Statuses. Renames and copies are not detected (git finds them by
// similarity, which the twin doesn't model): a rename is a removal and an
// addition.
const (
	Added    Status = "added"
	Removed  Status = "removed"
	Modified Status = "modified"
)

// contextLines is the unchanged lines a hunk keeps around a change, as git's
// default.
const contextLines = 3

// Hunk is one `@@` block of a unified diff.
type Hunk struct {
	// OldStart and NewStart are the first line of the hunk on each side
	// (1-based; for an empty side, the line before, as git prints it).
	OldStart, OldLines int
	NewStart, NewLines int
	// Lines are the hunk's lines, each prefixed " ", "-" or "+", with the
	// line's own terminator kept ("\n", or none for a last line without one).
	Lines []string
}

// FileDiff is one file's difference between two trees.
type FileDiff struct {
	Path      string
	Status    Status
	Additions int
	Deletions int
	Hunks     []Hunk
}

// Patch is the unified diff GitHub shows for the file: the hunks, from the
// first "@@" line, without git's file headers and without a trailing newline.
// believed: GitHub also puts the enclosing function after each "@@" header,
// which the twin does not.
func (f FileDiff) Patch() string {
	var b strings.Builder
	for i, h := range f.Hunks {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("@@ -" + rangeText(h.OldStart, h.OldLines) + " +" + rangeText(h.NewStart, h.NewLines) + " @@")
		for _, l := range h.Lines {
			b.WriteString("\n")
			if text, ok := strings.CutSuffix(l, "\n"); ok {
				b.WriteString(text)
			} else {
				b.WriteString(l + "\n\\ No newline at end of file")
			}
		}
	}
	return b.String()
}

func rangeText(start, n int) string {
	if n == 1 {
		return strconv.Itoa(start)
	}
	return strconv.Itoa(start) + "," + strconv.Itoa(n)
}

// Covers reports whether a line of the file is inside one of the hunks, on
// the new side (right) or the old side (left): the lines GitHub lets a review
// comment name.
func (f FileDiff) Covers(line int, right bool) bool {
	for _, h := range f.Hunks {
		start, n := h.OldStart, h.OldLines
		if right {
			start, n = h.NewStart, h.NewLines
		}
		if n > 0 && line >= start && line < start+n {
			return true
		}
	}
	return false
}

// Lines splits content into lines, each keeping its terminator.
func Lines(content string) []string {
	var lines []string
	for content != "" {
		i := strings.IndexByte(content, '\n')
		if i < 0 {
			lines = append(lines, content)
			break
		}
		lines = append(lines, content[:i+1])
		content = content[i+1:]
	}
	return lines
}

// DiffTrees compares two trees (path to content) and returns one FileDiff for
// each file that differs, ordered by path (observed on both of GitHub's APIs).
func DiffTrees(oldFiles, newFiles map[string]string) []FileDiff {
	paths := map[string]bool{}
	for p := range oldFiles {
		paths[p] = true
	}
	for p := range newFiles {
		paths[p] = true
	}
	var out []FileDiff
	for _, p := range slices.Sorted(mapKeys(paths)) {
		oldContent, inOld := oldFiles[p]
		newContent, inNew := newFiles[p]
		if inOld && inNew && oldContent == newContent {
			continue
		}
		status := Modified
		switch {
		case !inOld:
			status = Added
		case !inNew:
			status = Removed
		}
		out = append(out, diffFile(p, status, Lines(oldContent), Lines(newContent)))
	}
	return out
}

func mapKeys(m map[string]bool) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// op is one step of an edit script: an unchanged, deleted or inserted line.
type op struct {
	kind byte // ' ', '-', '+'
	text string
}

// diffLines is a minimal edit script from a to b (a longest common
// subsequence; deletions come before insertions in a changed region). The
// twin's files are small, so the quadratic table is fine.
func diffLines(a, b []string) []op {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	ma, mb := a[prefix:len(a)-suffix], b[prefix:len(b)-suffix]
	// lcs[i][j] is the length of the longest common subsequence of ma[i:] and mb[j:].
	lcs := make([][]int, len(ma)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(mb)+1)
	}
	for i := range slices.Backward(ma) {
		for j := range slices.Backward(mb) {
			if ma[i] == mb[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	ops := make([]op, 0, len(a)+len(b))
	for _, l := range a[:prefix] {
		ops = append(ops, op{' ', l})
	}
	i, j := 0, 0
	for i < len(ma) || j < len(mb) {
		switch {
		case i < len(ma) && j < len(mb) && ma[i] == mb[j]:
			ops = append(ops, op{' ', ma[i]})
			i++
			j++
		case i < len(ma) && (j == len(mb) || lcs[i+1][j] >= lcs[i][j+1]):
			ops = append(ops, op{'-', ma[i]})
			i++
		default:
			ops = append(ops, op{'+', mb[j]})
			j++
		}
	}
	for _, l := range a[len(a)-suffix:] {
		ops = append(ops, op{' ', l})
	}
	return ops
}

// diffFile builds a file's counts and hunks from its two versions.
func diffFile(path string, status Status, a, b []string) FileDiff {
	ops := diffLines(a, b)
	f := FileDiff{Path: path, Status: status}
	// The line numbers each op sits at (1-based, the next line on each side).
	type pos struct{ old, new int }
	at := make([]pos, len(ops))
	oldLine, newLine := 1, 1
	var changes []int
	for i, o := range ops {
		at[i] = pos{oldLine, newLine}
		switch o.kind {
		case ' ':
			oldLine++
			newLine++
		case '-':
			oldLine++
			f.Deletions++
			changes = append(changes, i)
		case '+':
			newLine++
			f.Additions++
			changes = append(changes, i)
		}
	}
	// Group changes whose context would touch or overlap into one hunk.
	for start := 0; start < len(changes); {
		end := start
		for end+1 < len(changes) && changes[end+1]-changes[end] <= 2*contextLines+1 {
			end++
		}
		lo, hi := max(changes[start]-contextLines, 0), min(changes[end]+contextLines, len(ops)-1)
		h := Hunk{OldStart: at[lo].old, NewStart: at[lo].new}
		for _, o := range ops[lo : hi+1] {
			h.Lines = append(h.Lines, string(o.kind)+o.text)
			if o.kind != '+' {
				h.OldLines++
			}
			if o.kind != '-' {
				h.NewLines++
			}
		}
		// git prints the line before an empty range.
		if h.OldLines == 0 {
			h.OldStart--
		}
		if h.NewLines == 0 {
			h.NewStart--
		}
		f.Hunks = append(f.Hunks, h)
		start = end + 1
	}
	return f
}

// MapLine follows a line of the old content to the new content: the line it
// has there, or false if the line was removed or changed. It is how a review
// thread's line moves when the code under it does.
func MapLine(oldContent, newContent string, line int) (int, bool) {
	oldLine, newLine := 1, 1
	for _, o := range diffLines(Lines(oldContent), Lines(newContent)) {
		switch o.kind {
		case ' ':
			if oldLine == line {
				return newLine, true
			}
			oldLine++
			newLine++
		case '-':
			if oldLine == line {
				return 0, false
			}
			oldLine++
		case '+':
			newLine++
		}
	}
	return 0, false
}
