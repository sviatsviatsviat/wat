package decisions

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Records: defaultRecordsSettings(), Accepted: defaultAcceptedSettings()}
}

func defaultAcceptedSettings() acceptedSettings {
	return acceptedSettings{Enabled: true, Records: []string{defaultDir + "/*.md"}}
}

func defaultRecordsSettings() recordsSettings {
	return recordsSettings{Enabled: true, Dir: defaultDir}
}
