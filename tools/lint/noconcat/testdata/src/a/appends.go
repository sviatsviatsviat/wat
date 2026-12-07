package a

import (
	"fmt"
	"os"
	"strings"
)

type holder struct{ s string }

func plus(items []string) string {
	s := ""
	for _, i := range items {
		s += i // want `string appends to itself`
	}
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s)
}

func selfChain(a, b string) {
	var s = "x"
	s = s + a + b // want `string appends to itself`
	s += s2()     // want `string appends to itself`
	fmt.Println(s)
}

func typedVar(a string) string {
	var s string
	switch a {
	case "":
		s += "<" + a + ">" // want `string appends to itself`
	}
	return s
}

func s2() string { return os.Args[0] }

func unfixed(a string, h *holder, m map[string]string) (result string) {
	result += a // want `string appends to itself`
	a += "x"    // want `string appends to itself`
	h.s += a    // want `string appends to itself`
	m[a] += a   // want `string appends to itself`
	prepended := ""
	prepended = a + prepended // want `string appends to itself`
	formatted := ""
	formatted = fmt.Sprintf("%s%s", formatted, a) // want `string appends to itself`
	reset := ""
	reset += a // want `string appends to itself`
	reset = ""
	addressed := ""
	addressed += a // want `string appends to itself`
	fmt.Println(&addressed, prepended, formatted, reset)
	for loop := ""; len(loop) < 3; loop += "x" { // want `string appends to itself`
	}
	return result
}
