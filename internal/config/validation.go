package config

import "fmt"

func (c Config) Validate() error {
	if c.Version != CurrentVersion {
		return fmt.Errorf(
			"unsupported configuration version: %d",
			c.Version,
		)
	}

	switch c.General.Language {
	case "pt-BR", "en-US", "es":
	default:
		return fmt.Errorf(
			"unsupported language: %q",
			c.General.Language,
		)
	}

	switch c.General.Theme {
	case "light", "dark", "system":
	default:
		return fmt.Errorf(
			"unsupported theme: %q",
			c.General.Theme,
		)
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf(
			"invalid server port: %d",
			c.Server.Port,
		)
	}

	switch c.Applications.SortMode {
	case "alphabetical", "custom":
	default:
		return fmt.Errorf(
			"unsupported application sort mode: %q",
			c.Applications.SortMode,
		)
	}

	return nil
}
