package linux

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

const defaultIconTheme = "hicolor"

func currentIconTheme(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	desktops := strings.Split(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), ":")
	for _, desktop := range desktops {
		var command *exec.Cmd
		switch desktop {
		case "cinnamon", "x-cinnamon":
			command = exec.CommandContext(ctx, "gsettings", "get", "org.cinnamon.desktop.interface", "icon-theme")
		case "gnome", "ubuntu":
			command = exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.interface", "icon-theme")
		case "mate":
			command = exec.CommandContext(ctx, "gsettings", "get", "org.mate.interface", "icon-theme")
		case "xfce":
			command = exec.CommandContext(ctx, "xfconf-query", "-c", "xsettings", "-p", "/Net/IconThemeName")
		default:
			continue
		}
		output, err := command.Output()
		if err != nil {
			continue
		}
		theme := strings.Trim(strings.TrimSpace(string(output)), "'\"")
		if isValidIconThemeName(theme) {
			return theme
		}
	}
	return defaultIconTheme
}

func isValidIconThemeName(name string) bool {
	return name != "" &&
		name != "." &&
		name != ".." &&
		!strings.ContainsAny(name, "/\\, \t\r\n")
}
