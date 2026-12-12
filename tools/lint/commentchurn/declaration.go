package commentchurn

type declaration struct {
	name, path  string
	line        int
	code, prose string
}

func (d declaration) join(other declaration) declaration {
	joined := other
	joined.code, joined.prose = d.code+other.code, d.prose+other.prose
	return joined
}
