package domain

import "time"

type ImageStatus string

const (
	StatusUnlabeled  ImageStatus = "unlabeled"
	StatusInProgress ImageStatus = "in_progress"
	StatusDone       ImageStatus = "done"
	StatusSkipped    ImageStatus = "skipped"
)

// ImageRecord is the per-image annotation document stored under annotations/.
// Path is relative to the project when images are copied, or an absolute path
// in reference mode.
type ImageRecord struct {
	SchemaVersion int          `json:"schemaVersion"`
	Path          string       `json:"path"`
	Width         int          `json:"width"`
	Height        int          `json:"height"`
	SHA256        string       `json:"sha256,omitempty"`
	Status        ImageStatus  `json:"status"`
	Tags          []string     `json:"tags,omitempty"`
	Annotations   []Annotation `json:"annotations"`
	// Derived marks app-generated output images (crop / baked annotations) that
	// are written to disk but kept out of the project's image list.
	Derived   bool      `json:"derived,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func NewImageRecord(path string, width, height int) *ImageRecord {
	now := time.Now().UTC()
	return &ImageRecord{
		SchemaVersion: SchemaVersion,
		Path:          path,
		Width:         width,
		Height:        height,
		Status:        StatusUnlabeled,
		Annotations:   []Annotation{},
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}
