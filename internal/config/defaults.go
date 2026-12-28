package config

const CurrentVersion = 1

func DefaultConfig() Config {
	return Config{
		Version: CurrentVersion,
		General: GeneralConfig{
			Language:       "pt-BR",
			Theme:          "system",
			AutoStart:      false,
			MinimizeToTray: true,
		},
		Server: ServerConfig{
			Port: 28467,
		},
		Applications: ApplicationsConfig{
			SortMode:             "alphabetical",
			CustomOrder:          []string{},
			HiddenApplications:   []string{},
			ConfirmBeforeClosing: true,
		},
		Security: SecurityConfig{
			RequirePairing: true,
		},
	}
}
