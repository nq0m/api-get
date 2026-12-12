package credentials

import (
	"fmt"
	"strings"
)

// parseConfig parses the subset of TOML that api-get credential files use:
// [provider] table headers and key = "value" string pairs, with # comments.
// Error messages name the offending line only, never the value, because a
// malformed line may hold a secret.
func parseConfig(text string) (map[string]map[string]string, error) {
	sections := map[string]map[string]string{}
	current := ""
	for index, raw := range strings.Split(text, "\n") {
		lineNo := index + 1
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "[") {
			end := strings.Index(line, "]")
			if end < 0 {
				return nil, fmt.Errorf("line %d: unterminated table header", lineNo)
			}
			name := strings.TrimSpace(line[1:end])
			if name == "" {
				return nil, fmt.Errorf("line %d: empty table name", lineNo)
			}
			if rest := strings.TrimSpace(line[end+1:]); rest != "" && !strings.HasPrefix(rest, "#") {
				return nil, fmt.Errorf("line %d: unexpected text after table header", lineNo)
			}
			current = name
			if sections[current] == nil {
				sections[current] = map[string]string{}
			}
			continue
		}

		key, valueText, found := strings.Cut(line, "=")
		if !found {
			return nil, fmt.Errorf("line %d: expected key = \"value\"", lineNo)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("line %d: missing key", lineNo)
		}
		if current == "" {
			return nil, fmt.Errorf("line %d: key outside a table", lineNo)
		}

		value, rest, err := parseStringValue(strings.TrimSpace(valueText))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if rest := strings.TrimSpace(rest); rest != "" && !strings.HasPrefix(rest, "#") {
			return nil, fmt.Errorf("line %d: unexpected text after value", lineNo)
		}

		sections[current][key] = value
	}
	return sections, nil
}

// parseStringValue reads one double-quoted TOML basic string and returns the
// remaining text after the closing quote.
func parseStringValue(text string) (string, string, error) {
	if text == "" || text[0] != '"' {
		return "", "", fmt.Errorf("value must be a double-quoted string")
	}

	var value strings.Builder
	for index := 1; index < len(text); index++ {
		switch text[index] {
		case '\\':
			if index+1 >= len(text) {
				return "", "", fmt.Errorf("unterminated string value")
			}
			index++
			switch text[index] {
			case '"':
				value.WriteByte('"')
			case '\\':
				value.WriteByte('\\')
			case 'n':
				value.WriteByte('\n')
			case 'r':
				value.WriteByte('\r')
			case 't':
				value.WriteByte('	')
			default:
				return "", "", fmt.Errorf("unsupported escape in string value")
			}
		case '"':
			return value.String(), text[index+1:], nil
		default:
			value.WriteByte(text[index])
		}
	}
	return "", "", fmt.Errorf("unterminated string value")
}
