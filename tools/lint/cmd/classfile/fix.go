package main

// maxPasses bounds the repair loop: a move can make its target a class file
// with foreign types, which the next pass moves in turn.
const maxPasses = 10

// fixDirs moves declarations until no finding can be repaired, and returns the
// reasons some moves were left for a manual change.
func fixDirs(dirs []string) ([]string, error) {
	var notes []string
	for range maxPasses {
		p := newPlan()
		for _, path := range dirs {
			d, err := loadDir(path)
			if err != nil {
				return nil, err
			}
			p.collect(d, d.findings())
		}
		p.finalize()
		notes = p.notes
		if len(p.pending) == 0 {
			break
		}
		resolve(p)
		if err := apply(p); err != nil {
			return notes, err
		}
	}
	return notes, nil
}
