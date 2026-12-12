package decisions

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Records: defaultRecordsSettings(), Hooks: defaultGuardSettings()}
}

func defaultGuardSettings() guardSettings {
	return guardSettings{Base: "main", Records: []string{defaultDir + "/*.md"}}
}

func defaultRecordsSettings() recordsSettings {
	return recordsSettings{Enabled: true, Dir: defaultDir}
}
