package appregistry

// Pin identifies the publication a repository launch preset was built for.
type Pin struct {
	Name     string `json:"name"`
	Version  int64  `json:"version"`
	Manifest string `json:"manifest"`
}
