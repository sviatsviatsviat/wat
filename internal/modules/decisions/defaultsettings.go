package decisions

// defaultSettings returns the settings of a repository that configures
// nothing: the module and its check are enabled.
func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Records: defaultRecordsSettings(), Hooks: defaultGuardSettings()}
}

// defaultGuardSettings returns the settings of a repository that configures
// nothing: the guard of the records of docs/decisions that the main branch
// holds.
func defaultGuardSettings() guardSettings {
	return guardSettings{Base: "main", Records: []string{defaultDir + "/*.md"}}
}

// defaultRecordsSettings returns the settings of a repository that configures
// nothing: the check is enabled, and the records are in docs/decisions.
func defaultRecordsSettings() recordsSettings {
	return recordsSettings{Enabled: true, Dir: defaultDir}
}
