package exemptions

import "slices"

// values returns the distinct values of text in order of appearance: its
// trimmed non-blank lines when lines is set, else its quoted strings.
func values(lines bool, text string) []string {
	var all []string
	if lines {
		all = slices.DeleteFunc(trimmedLines(text), func(l string) bool { return l == "" })
	} else {
		all = quoted(text)
	}
	var out []string
	for _, v := range all {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// quoted returns the strings between matching ", ' or ` quotes in text, in
// order. A string ends at the next unescaped quote of its kind and cannot span
// lines. It is written by hand because RE2 lacks the backreference of the
// JavaScript pattern.
func quoted(text string) []string {
	var out []string
	for i := 0; i < len(text); i++ {
		q := text[i]
		if q != '"' && q != '\'' && q != '`' {
			continue
		}
		if end := closingQuote(text, i); end > 0 {
			out = append(out, text[i+1:end])
			i = end
		}
	}
	return out
}

// closingQuote returns the index of the quote that closes the one at open,
// or -1 when the line ends first.
func closingQuote(text string, open int) int {
	for j := open + 1; j < len(text); j++ {
		switch text[j] {
		case '\n':
			return -1
		case '\\':
			if j+1 < len(text) && text[j+1] != '\n' {
				j++
			}
		case text[open]:
			return j
		}
	}
	return -1
}
