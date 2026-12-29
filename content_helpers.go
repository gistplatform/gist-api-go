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

func contentsListQuery(language string, page, perPage int, extra Extra) map[string]any {
	typed := make(map[string]any)
	if language != "" {
		typed["language"] = language
	}
	if page != 0 {
		typed["page"] = page
	}
	if perPage != 0 {
		typed["per_page"] = perPage
	}
	return mergeExtra(extra, typed, nil)
}

func contentsUpdateBody(extra Extra, order, move, remove []any, position *int) map[string]any {
	typed := make(map[string]any)
	contentSetAny(typed, "order", order)
	contentSetAny(typed, "move", move)
	contentSetAny(typed, "remove", remove)
	contentSetInt(typed, "position", position)
	return mergeExtra(extra, typed, nil)
}
