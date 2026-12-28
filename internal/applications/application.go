package applications

type Application struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Categories    []string `json:"categories"`
	IconURL       string   `json:"iconUrl,omitempty"`
	IconReference string   `json:"-"`
}
