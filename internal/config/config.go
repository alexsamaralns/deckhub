package config

type Config struct {
	Version      int                `json:"version"`
	General      GeneralConfig      `json:"general"`
	Server       ServerConfig       `json:"server"`
	Applications ApplicationsConfig `json:"applications"`
	Security     SecurityConfig     `json:"security"`
}

type GeneralConfig struct {
	Language       string `json:"language"`
	Theme          string `json:"theme"`
	AutoStart      bool   `json:"autoStart"`
	MinimizeToTray bool   `json:"minimizeToTray"`
}

type ServerConfig struct {
	Port int `json:"port"`
}

type ApplicationsConfig struct {
	SortMode             string   `json:"sortMode"`
	CustomOrder          []string `json:"customOrder"`
	HiddenApplications   []string `json:"hiddenApplications"`
	ConfirmBeforeClosing bool     `json:"confirmBeforeClosing"`
}

type SecurityConfig struct {
	RequirePairing bool `json:"requirePairing"`
}
