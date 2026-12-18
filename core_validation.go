package gist

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Extra holds unrestricted top-level attributes or query options. In merged
// input maps Extra entries come first, explicitly supplied typed fields
// override them, and SDK-forced fields win last. Nested values are passed
// through literally and caller maps are never mutated.
type Extra map[string]any

func mergeExtra(extra Extra, typed map[string]any, forced map[string]any) map[string]any {
	out := make(map[string]any, len(extra)+len(typed)+len(forced))
	for key, value := range extra {
		out[key] = value
	}
	for key, value := range typed {
		out[key] = value
	}
	for key, value := range forced {
		out[key] = value
	}
	return out
}

func normalizeToken(accessToken string) (string, error) {
	token := strings.TrimSpace(accessToken)
	if len(token) >= len("bearer") && strings.EqualFold(token[:len("bearer")], "bearer") {
		rest := token[len("bearer"):]
		if rest != "" && (rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\n' || rest[0] == '\r' || rest[0] == '\v' || rest[0] == '\f') {
			token = strings.TrimSpace(rest)
		}
	}
	if token == "" {
		return "", &ArgumentError{Message: "access_token is required"}
	}
	for i := 0; i < len(token); i++ {
		if token[i] < 0x21 || token[i] > 0x7E {
			return "", &ArgumentError{Message: "access_token contains invalid characters"}
		}
	}
	return token, nil
}

func normalizeBaseURL(raw string) (string, error) {
	const generic = "base_url must be an http(s) URL"
	const unsafe = "base_url must be an http(s) URL without credentials, query or fragment"
	if raw == "" {
		return "", &ArgumentError{Message: generic}
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] <= 0x20 || raw[i] == 0x7F || raw[i] == '\\' {
			return "", &ArgumentError{Message: generic}
		}
	}
	if !hasValidPercentEscapes(raw) {
		return "", &ArgumentError{Message: generic}
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", &ArgumentError{Message: generic}
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", &ArgumentError{Message: generic}
	}
	if parsed.Host == "" || parsed.Hostname() == "" || !validAuthority(parsed.Host) {
		return "", &ArgumentError{Message: generic}
	}
	if parsed.User != nil || strings.Contains(parsed.Host, "@") {
		return "", &ArgumentError{Message: unsafe}
	}
	if strings.Contains(raw, "?") || parsed.RawQuery != "" || parsed.ForceQuery {
		return "", &ArgumentError{Message: unsafe}
	}
	if strings.Contains(raw, "#") || parsed.Fragment != "" {
		return "", &ArgumentError{Message: unsafe}
	}
	return strings.TrimRight(raw, "/"), nil
}

func hasValidPercentEscapes(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] != '%' {
			continue
		}
		if i+2 >= len(value) || !isHex(value[i+1]) || !isHex(value[i+2]) {
			return false
		}
		i += 2
	}
	return true
}

func isHex(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func validAuthority(hostport string) bool {
	if hostport == "" {
		return false
	}
	if strings.HasPrefix(hostport, "[") {
		end := strings.LastIndex(hostport, "]")
		if end < 0 {
			return false
		}
		if end == len(hostport)-1 {
			return true
		}
		if hostport[end+1] != ':' {
			return false
		}
		return validPort(hostport[end+2:])
	}
	if strings.Count(hostport, ":") > 1 {
		return false
	}
	if index := strings.LastIndex(hostport, ":"); index >= 0 {
		return validPort(hostport[index+1:])
	}
	return true
}

func validPort(port string) bool {
	if port == "" {
		return false
	}
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return false
		}
	}
	value, err := strconv.Atoi(port)
	return err == nil && value > 0 && value < 65536
}

const (
	openTimeoutError = "open_timeout must be a positive duration"
	readTimeoutError = "read_timeout must be a positive duration"
)

func parseTimeout(name string, value any) (time.Duration, error) {
	message := openTimeoutError
	if name == "read_timeout" {
		message = readTimeoutError
	}
	var duration time.Duration
	switch typed := value.(type) {
	case time.Duration:
		duration = typed
	case int:
		duration = time.Duration(typed) * time.Second
	case int8:
		duration = time.Duration(typed) * time.Second
	case int16:
		duration = time.Duration(typed) * time.Second
	case int32:
		duration = time.Duration(typed) * time.Second
	case int64:
		duration = time.Duration(typed) * time.Second
	case float32:
		f := float64(typed)
		if math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
			return 0, &ArgumentError{Message: message}
		}
		duration = time.Duration(f * float64(time.Second))
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) || typed <= 0 {
			return 0, &ArgumentError{Message: message}
		}
		duration = time.Duration(typed * float64(time.Second))
	case json.Number:
		f, err := strconv.ParseFloat(string(typed), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
			return 0, &ArgumentError{Message: message}
		}
		duration = time.Duration(f * float64(time.Second))
	default:
		return 0, &ArgumentError{Message: message}
	}
	if duration <= 0 {
		return 0, &ArgumentError{Message: message}
	}
	return duration, nil
}

func parseMaxRetries(value any) (int, error) {
	message := "max_retries must be a non-negative integer"
	var valueInt int
	switch typed := value.(type) {
	case int:
		valueInt = typed
	case int8:
		valueInt = int(typed)
	case int16:
		valueInt = int(typed)
	case int32:
		valueInt = int(typed)
	case int64:
		if int64(int(typed)) != typed {
			return 0, &ArgumentError{Message: message}
		}
		valueInt = int(typed)
	case uint:
		if uint(int(typed)) != typed {
			return 0, &ArgumentError{Message: message}
		}
		valueInt = int(typed)
	case uint8:
		valueInt = int(typed)
	case uint16:
		valueInt = int(typed)
	case uint32:
		if uint64(int(typed)) != uint64(typed) {
			return 0, &ArgumentError{Message: message}
		}
		valueInt = int(typed)
	case uint64:
		if uint64(int(typed)) != typed {
			return 0, &ArgumentError{Message: message}
		}
		valueInt = int(typed)
	default:
		return 0, &ArgumentError{Message: message}
	}
	if valueInt < 0 {
		return 0, &ArgumentError{Message: message}
	}
	return valueInt, nil
}

func validateID(value any, name string) (string, error) {
	if value == nil {
		return "", &ArgumentError{Message: name + " is required"}
	}
	var text string
	switch typed := value.(type) {
	case string:
		if strings.TrimSpace(typed) == "" {
			return "", &ArgumentError{Message: name + " is required"}
		}
		text = typed
	case int:
		text = strconv.Itoa(typed)
	case int8:
		text = strconv.FormatInt(int64(typed), 10)
	case int16:
		text = strconv.FormatInt(int64(typed), 10)
	case int32:
		text = strconv.FormatInt(int64(typed), 10)
	case int64:
		text = strconv.FormatInt(typed, 10)
	case uint:
		text = strconv.FormatUint(uint64(typed), 10)
	case uint8:
		text = strconv.FormatUint(uint64(typed), 10)
	case uint16:
		text = strconv.FormatUint(uint64(typed), 10)
	case uint32:
		text = strconv.FormatUint(uint64(typed), 10)
	case uint64:
		text = strconv.FormatUint(typed, 10)
	case json.Number:
		rat, ok := new(big.Rat).SetString(string(typed))
		if !ok || !rat.IsInt() {
			return "", &ArgumentError{Message: name + " must be a string or integer"}
		}
		text = rat.Num().String()
	default:
		return "", &ArgumentError{Message: name + " must be a string or integer"}
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", &ArgumentError{Message: name + " is required"}
	}
	if trimmed == "." || trimmed == ".." {
		return "", &ArgumentError{Message: name + " is invalid"}
	}
	return text, nil
}

type pathID struct {
	name  string
	value any
}

func requirePath(base string, ids ...pathID) (string, error) {
	var builder strings.Builder
	builder.WriteString(base)
	for _, id := range ids {
		value, err := validateID(id.value, id.name)
		if err != nil {
			return "", err
		}
		builder.WriteByte('/')
		builder.WriteString(encodePathSegment(value))
	}
	return builder.String(), nil
}

func requireNotBlank(name string, value any) error {
	if isBlankValue(value) {
		return &ArgumentError{Message: name + " must not be blank"}
	}
	return nil
}

func isBlankValue(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) == ""
	}
	return false
}

func requireExactlyOne(names []string, values map[string]any) (map[string]any, error) {
	for _, name := range names {
		value, exists := values[name]
		if exists && value != nil {
			if text, ok := value.(string); ok && strings.TrimSpace(text) == "" {
				return nil, &ArgumentError{Message: name + " must not be blank"}
			}
		}
	}
	provided := make(map[string]any, len(names))
	for _, name := range names {
		value, exists := values[name]
		if exists && value != nil {
			provided[name] = value
		}
	}
	if len(provided) != 1 {
		return nil, &ArgumentError{Message: "pass exactly one of " + strings.Join(names, " or ")}
	}
	return provided, nil
}

func rejectLookupParams(params map[string]any, names []string, instead string) error {
	given := make([]string, 0, len(names))
	for _, name := range names {
		if _, exists := params[name]; exists {
			given = append(given, name)
		}
	}
	if len(given) == 0 {
		return nil
	}
	return &ArgumentError{Message: fmt.Sprintf("%s looks up one record; use %s", strings.Join(given, " and "), instead)}
}

func isNilValue(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func encodeFormComponent(value string) string {
	const hex = "0123456789ABCDEF"
	var builder strings.Builder
	for i := 0; i < len(value); i++ {
		b := value[i]
		switch {
		case (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '*' || b == '-' || b == '.' || b == '_':
			builder.WriteByte(b)
		case b == ' ':
			builder.WriteByte('+')
		default:
			builder.WriteByte('%')
			builder.WriteByte(hex[b>>4])
			builder.WriteByte(hex[b&0x0F])
		}
	}
	return builder.String()
}

func encodePathSegment(value string) string {
	encoded := encodeFormComponent(value)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	return strings.ReplaceAll(encoded, ".", "%2E")
}

func queryValue(value any) any {
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if !rv.IsValid() || isNilValue(rv.Interface()) {
		return nil
	}
	return rv.Interface()
}

func encodeQuery(query map[string]any) string {
	if len(query) == 0 {
		return ""
	}
	keys := make([]string, 0, len(query))
	for key, value := range query {
		if value == nil {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	appendPair := func(key, value string) {
		if builder.Len() > 0 {
			builder.WriteByte('&')
		}
		builder.WriteString(encodeFormComponent(key))
		builder.WriteByte('=')
		builder.WriteString(encodeFormComponent(value))
	}
	for _, key := range keys {
		value := queryValue(query[key])
		if value == nil {
			continue
		}
		rv := reflect.ValueOf(value)
		if rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) {
			for i := 0; i < rv.Len(); i++ {
				item := queryValue(rv.Index(i).Interface())
				if item == nil {
					continue
				}
				appendPair(key, formatQueryValue(item))
			}
			continue
		}
		appendPair(key, formatQueryValue(value))
	}
	return builder.String()
}

func formatQueryValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case bool:
		if typed {
			return "true"
		}
		return "false"
	case json.Number:
		return string(typed)
	case int:
		return strconv.Itoa(typed)
	case int8:
		return strconv.FormatInt(int64(typed), 10)
	case int16:
		return strconv.FormatInt(int64(typed), 10)
	case int32:
		return strconv.FormatInt(int64(typed), 10)
	case int64:
		return strconv.FormatInt(typed, 10)
	case uint:
		return strconv.FormatUint(uint64(typed), 10)
	case uint8:
		return strconv.FormatUint(uint64(typed), 10)
	case uint16:
		return strconv.FormatUint(uint64(typed), 10)
	case uint32:
		return strconv.FormatUint(uint64(typed), 10)
	case uint64:
		return strconv.FormatUint(typed, 10)
	case float32:
		return strconv.FormatFloat(float64(typed), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return fmt.Sprint(value)
	}
}

func appendQuery(path string, query map[string]any) string {
	encoded := encodeQuery(query)
	if encoded == "" {
		return path
	}
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	return path + separator + encoded
}
