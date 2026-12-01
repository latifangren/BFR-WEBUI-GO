package proxy

import (
	"regexp"
	"strings"
)

var settingsListSplit = regexp.MustCompile(`[",]+`)

func parseSettingsStringList(raw string) []string {
	parts := settingsListSplit.Split(strings.Trim(raw, "()[] \t\r\n"), -1)
	result := make([]string, 0, len(parts))
	seen := make(map[string]bool)
	for _, part := range parts {
		value := strings.TrimSpace(strings.Trim(part, `"'`))
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func formatSettingsStringList(values []string) string {
	formatted := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		value = strings.NewReplacer("\\", "", "\"", "", "'", "", "\n", "", "\r", "").Replace(value)
		if value != "" {
			formatted = append(formatted, `"`+value+`"`)
		}
	}
	return strings.Join(formatted, " ")
}
