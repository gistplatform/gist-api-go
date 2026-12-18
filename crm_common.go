package gist

func crmAddString(typed map[string]any, key, value string) {
	if value != "" {
		typed[key] = value
	}
}

func crmAddValue(typed map[string]any, key string, value any) {
	if value != nil {
		typed[key] = value
	}
}
