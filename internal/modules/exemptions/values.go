package exemptions

import "slices"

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

func quoted(text string) []string {
	// Written by hand: RE2 lacks the backreference a pattern would need.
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
