package a

const help = "one\n" + "two" // want `multiline string joined from literals`

const trailing = "one" + "\n"

const split = "one " + "two"

const quoted = "`one`\n" + "two"

const single = "one\ntwo"

func lines(a string) []string {
	return []string{
		"one\n" + "\ttwo\n" + a,   // want `multiline string joined from literals`
		a + "one\n" + "two" + a,   // want `string concatenation`
		("one\n" + "two") + "x",   // want `multiline string joined from literals`
		"one\n" + /* two */ "two", // want `multiline string joined from literals`
	}
}
