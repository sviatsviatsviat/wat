package a

import (
	"fmt"
	"os"
	"strings"
)

const dir = "docs"

const joined = "a/" + dir + "/b"

type name string

func (name) String() string { return "other" }

type id string

type writer struct{}

func (writer) WriteString(string) {}

func allowed(a, b string, n int) {
	fmt.Println(a+b, dir+"/", "x "+a, n+1+n)
	fmt.Println("see " + dir + " now")
	fmt.Println("one " + "two " + a)
}

func fixed(a, b string, n name, i id) {
	fmt.Println(a + ": " + b)                   // want `string concatenation of 3 or more operands`
	fmt.Println("100% " + a + "%s")             // want `string concatenation`
	fmt.Println("'" + (a + "/") + b)            // want `string concatenation`
	fmt.Println("see " + dir + a)               // want `string concatenation`
	fmt.Println(`\d ` + a + " " + b)            // want `string concatenation`
	fmt.Println("n=" + n + ";")                 // want `string concatenation`
	fmt.Println("n=" + string(n) + ";")         // want `string concatenation`
	fmt.Println("one " + "two " + a + "!")      // want `string concatenation`
	fmt.Println("<" + strings.ToUpper(a) + ">") // want `string concatenation`
	_ = i
}

func writers(a string, p *strings.Builder) {
	var v strings.Builder
	v.WriteString("# " + a + "\n")         // want `string concatenation`
	p.WriteString("# " + a + "\n")         // want `string concatenation`
	os.Stdout.WriteString("# " + a + "\n") // want `string concatenation`
	var w writer
	w.WriteString("# " + a + "\n") // want `string concatenation`
}

func reportedOnly(a string, i id) {
	var typed id = "<" + i + ">" // want `string concatenation`
	commented := "<" +           // want `string concatenation`
		a + ">"
	fmt.Println(typed, commented)
}

func shadowed(a string) string {
	fmt := a
	return "<" + fmt + ">" // want `string concatenation`
}

func nested(a string) {
	fmt.Println("<" + strings.ToUpper("["+a+"]") + ">") // want `string concatenation` `string concatenation`
}
