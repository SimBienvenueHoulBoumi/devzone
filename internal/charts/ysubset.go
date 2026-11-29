package charts

import "strings"

// The helpers of this file read the regular YAML subset of the helm template
// output: two-space indents for mappings, a `- ` marker for sequences, plain
// scalar values, no anchors and no flow JSON.

// cleanLines returns the lines of the document without comments and blanks.
func cleanLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}

// blockEnd returns the index one past the last line of the block starting at
// start and indented by base or more.
func blockEnd(lines []string, start, base int) int {
	end := len(lines)
	for i := start; i < len(lines); i++ {
		if indentOf(lines[i]) < base {
			end = i
			break
		}
	}
	return end
}

// indentOf returns the number of leading spaces of a line.
func indentOf(line string) int {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n
}

// findKey returns the index of the line holding the key in the block.
func findKey(lines []string, start, end, base int, key string) int {
	for i := start; i < end; i++ {
		if indentOf(lines[i]) != base {
			continue
		}
		entryKey, _, ok := cutKey(lines[i])
		if ok && entryKey == key {
			return i
		}
	}
	return -1
}

// cutKey splits a mapping line into its key and its value.
func cutKey(line string) (string, string, bool) {
	content := strings.TrimSpace(line)
	content = strings.TrimPrefix(content, "- ")
	idx := strings.Index(content, ":")
	if idx < 0 {
		return "", "", false
	}
	key := strings.TrimSpace(content[:idx])
	value := strings.TrimSpace(content[idx+1:])
	if key == "" {
		return "", "", false
	}
	return key, value, true
}

// sequence returns the documents of the sequence at the end of the key path.
func (d *Document) sequence(keys ...string) ([]*Document, bool) {
	lines := cleanLines(d.Text)
	start, base := 0, 0
	for i, key := range keys {
		end := blockEnd(lines, start, base)
		idx := findKey(lines, start, end, base, key)
		if idx < 0 {
			return nil, false
		}
		entryKey, value, ok := cutKey(lines[idx])
		if !ok || entryKey != key {
			return nil, false
		}
		if i == len(keys)-1 {
			if value != "" {
				return nil, false
			}
			markerBase := indentOf(lines[idx+1])
			var items []*Document
			for j := idx + 1; j < end; j++ {
				line := lines[j]
				if !strings.HasPrefix(line, "- ") || indentOf(line) != markerBase {
					break
				}
				items = append(items, itemDocument(lines, j, markerBase))
			}
			return items, true
		}
		if value != "" {
			return nil, false
		}
		child := idx + 1
		if child >= len(lines) || indentOf(lines[child]) <= base {
			return nil, false
		}
		base = indentOf(lines[child])
		start = child
	}
	return nil, false
}

// itemDocument builds the document of a sequence item from its marker line.
func itemDocument(lines []string, start, markerIndent int) *Document {
	base := markerIndent + 2
	var text string
	first := true
	for i := start; i < len(lines); i++ {
		line := lines[i]
		if indentOf(line) <= markerIndent {
			break
		}
		content := strings.TrimSpace(line)
		rel := indentOf(line) - base
		if strings.HasPrefix(content, "- ") {
			rel += 2
			content = strings.TrimPrefix(content, "- ")
		}
		if first {
			text = strings.Repeat(" ", rel) + content
			first = false
			continue
		}
		text += "\n" + strings.Repeat(" ", rel) + content
	}
	return &Document{Kind: scalarValue(text, "kind"), Name: metadataName(text), Text: text}
}

// metadataName returns the metadata name of a YAML document.
func metadataName(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		key, value, ok := cutKey(line)
		if !ok || key != "metadata" || value != "" {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if indentOf(lines[j]) <= indentOf(line) {
				break
			}
			k, v, ok2 := cutKey(lines[j])
			if ok2 && k == "name" {
				return v
			}
		}
		return ""
	}
	return ""
}

// scalarValue returns the value of the first key found in a YAML document.
func scalarValue(text, key string) string {
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := cutKey(line)
		if ok && k == key {
			return v
		}
	}
	return ""
}
