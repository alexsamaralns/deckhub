package linux

import (
	"os"
	"strings"
)

func currentLocale() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return "C"
}

func localeCandidates(locale string) []string {
	base, modifier, _ := strings.Cut(locale, "@")
	base, _, _ = strings.Cut(base, ".")
	language, country, _ := strings.Cut(base, "_")

	if language == "" || language == "C" || language == "POSIX" {
		return nil
	}

	candidates := make([]string, 0, 4)
	if country != "" {
		if modifier != "" {
			candidates = append(candidates, language+"_"+country+"@"+modifier)
		}
		candidates = append(candidates, language+"_"+country)
	}
	if modifier != "" {
		candidates = append(candidates, language+"@"+modifier)
	}
	return append(candidates, language)
}

func localizedDesktopString(values map[string]string, key, locale string) string {
	for _, candidate := range localeCandidates(locale) {
		if value, exists := values[key+"["+candidate+"]"]; exists {
			return desktopString(value)
		}
	}
	return desktopString(values[key])
}
