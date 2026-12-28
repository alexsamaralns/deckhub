package linux

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func isVisibleDesktopEntry(values map[string]string) bool {
	if values["Type"] != "Application" {
		return false
	}
	if values["Hidden"] == "true" || values["NoDisplay"] == "true" {
		return false
	}
	if values["Terminal"] == "true" {
		return false
	}
	if values["Name"] == "" {
		return false
	}
	if values["Exec"] == "" && values["DBusActivatable"] != "true" {
		return false
	}

	desktops := strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":")
	if onlyShowIn, exists := values["OnlyShowIn"]; exists {
		if !matchesDesktop(desktopList(onlyShowIn), desktops) {
			return false
		}
	}
	if matchesDesktop(desktopList(values["NotShowIn"]), desktops) {
		return false
	}

	if tryExec := desktopString(values["TryExec"]); tryExec != "" {
		if strings.Contains(tryExec, "/") && !filepath.IsAbs(tryExec) {
			return false
		}
		if _, err := exec.LookPath(tryExec); err != nil {
			return false
		}
	}
	return true
}

func matchesDesktop(allowed, current []string) bool {
	for _, desktop := range current {
		for _, candidate := range allowed {
			if desktop != "" && desktop == candidate {
				return true
			}
		}
	}
	return false
}
