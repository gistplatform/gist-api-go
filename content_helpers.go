package gist

func contentSetString(values map[string]any, key string, value *string) {
	if value != nil {
		values[key] = *value
	}
}

func contentSetBool(values map[string]any, key string, value *bool) {
	if value != nil {
		values[key] = *value
	}
}

func contentSetInt(values map[string]any, key string, value *int) {
	if value != nil {
		values[key] = *value
	}
}

func contentSetAny(values map[string]any, key string, value any) {
	if !isNilValue(value) {
		values[key] = value
	}
}

func contentSetStrings(values map[string]any, key string, value []string) {
	if value != nil {
		values[key] = value
	}
}

func contentSetMap(values map[string]any, key string, value map[string]any) {
	if value != nil {
		values[key] = value
	}
}

func contentSetLineItems(values map[string]any, key string, value []map[string]any) {
	if value != nil {
		values[key] = value
	}
}
