package linux

import "strings"

var desktopStringEscapes = strings.NewReplacer(
	`\s`, " ",
	`\n`, "\n",
	`\t`, "\t",
	`\r`, "\r",
	`\\`, `\`,
)

var desktopListEscapes = strings.NewReplacer(
	`\s`, " ",
	`\n`, "\n",
	`\t`, "\t",
	`\r`, "\r",
	`\\`, `\`,
	`\;`, ";",
)

func desktopString(value string) string {
	return desktopStringEscapes.Replace(value)
}

func desktopList(value string) []string {
	result := make([]string, 0)
	start := 0

	appendValue := func(raw string) {
		item := desktopListEscapes.Replace(strings.TrimSpace(raw))
		if item != "" {
			result = append(result, item)
		}
	}

	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) {
			i++
			continue
		}
		if value[i] == ';' {
			appendValue(value[start:i])
			start = i + 1
		}
	}

	appendValue(value[start:])
	return result
}
