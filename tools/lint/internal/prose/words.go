package prose

import (
	"go/doc/comment"
	"strings"
	"unicode"
)

// Words counts the words of blocks outside code blocks. A field with no letter
// or digit, such as a list bullet, is not a word.
func Words(blocks []comment.Block) int {
	doc := &comment.Doc{}
	for _, block := range blocks {
		if _, code := block.(*comment.Code); !code {
			doc.Content = append(doc.Content, block)
		}
	}
	var printer comment.Printer
	words := 0
	for _, field := range strings.Fields(string(printer.Text(doc))) {
		if strings.IndexFunc(field, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			words++
		}
	}
	return words
}
