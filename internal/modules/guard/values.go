package guard

import "strings"

func values(lines bool, text string) []value {
	all := quoted(text)
	if lines {
		all = nil
		for i, l := range trimmedLines(text) {
			if l != "" {
				all = append(all, value{text: l, line: i + 1})
			}
		}
	}
	var out []value
	for _, v := range all {
		if !holds(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func quoted(text string) []value {
	// Written by hand: RE2 lacks the backreference a pattern would need.
	var out []value
	for i := 0; i < len(text); i++ {
		q := text[i]
		if q != '"' && q != '\'' && q != '`' {
			continue
		}
		if end := closingQuote(text, i); end > 0 {
			out = append(out, value{text: text[i+1 : end], line: 1 + strings.Count(text[:i], "\n")})
			i = end
		}
	}
	return out
}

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
