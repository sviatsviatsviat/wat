package a

func bare(a string) string {
	return "<" + a + ">" // want `string concatenation`
}
