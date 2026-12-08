package domain

// Label defines a class that annotations can be assigned to.
type Label struct {
	Name        string         `json:"name"`
	Color       string         `json:"color,omitempty"`
	Hotkey      string         `json:"hotkey,omitempty"`
	Description string         `json:"description,omitempty"`
	Attributes  []AttributeDef `json:"attributes,omitempty"`
}

type AttributeType string

const (
	AttributeString AttributeType = "string"
	AttributeEnum   AttributeType = "enum"
	AttributeBool   AttributeType = "bool"
	AttributeNumber AttributeType = "number"
)

// AttributeDef describes an editable attribute attached to annotations of a label.
type AttributeDef struct {
	Name    string        `json:"name"`
	Type    AttributeType `json:"type"`
	Default any           `json:"default,omitempty"`
	Options []string      `json:"options,omitempty"`
}
