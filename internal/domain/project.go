package domain

import "time"

// SchemaVersion is the current version of the on-disk data model.
const SchemaVersion = 1

// ImageMode controls whether images are copied into the workspace or referenced
// in place.
type ImageMode string

const (
	ImageModeCopy      ImageMode = "copy"
	ImageModeReference ImageMode = "reference"
)

// Project is the manifest stored in project.easybz.
type Project struct {
	SchemaVersion int       `json:"schemaVersion"`
	Name          string    `json:"name"`
	ImageRoot     string    `json:"imageRoot"`
	ImageMode     ImageMode `json:"imageMode"`
	Labels        []Label   `json:"labels"`
	Settings      Settings  `json:"settings"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// Settings holds project-scoped preferences.
type Settings struct {
	DefaultExport string `json:"defaultExport,omitempty"`
	AutoSave      bool   `json:"autoSave"`
	Language      string `json:"language,omitempty"`
	Theme         string `json:"theme,omitempty"`
}

func NewProject(name, imageRoot string, mode ImageMode) *Project {
	now := time.Now().UTC()
	return &Project{
		SchemaVersion: SchemaVersion,
		Name:          name,
		ImageRoot:     imageRoot,
		ImageMode:     mode,
		Labels:        []Label{},
		Settings: Settings{
			AutoSave: true,
			Language: "zh-CN",
			Theme:    "system",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}
