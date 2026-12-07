package dependencies

// manifestEntry is one [[hooks.manifest]] table: a file that declares
// dependencies and how to read their names.
type manifestEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string
	// JSONKeys names the top-level objects of a JSON file whose keys are
	// dependency names. It is empty when Line is set.
	JSONKeys []string
	// Line is an RE2 pattern applied to each line of the file, whose first
	// group is a dependency name. It is empty when JSONKeys is set.
	Line string
}
