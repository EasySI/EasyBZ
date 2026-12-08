// Package formats defines the adapter contracts between the internal annotation
// model and external dataset formats (COCO, YOLO, Pascal VOC, LabelMe, ...).
//
// Concrete importers and exporters live in subpackages and are wired up by the
// application layer.
package formats

import (
	"context"
	"errors"

	"github.com/EasySI/EasyBZ/internal/domain"
)

type Format string

const (
	FormatLabelMe Format = "labelme"
	FormatCOCO    Format = "coco"
	FormatYOLO    Format = "yolo"
	FormatVOC     Format = "voc"
)

var ErrNotImplemented = errors.New("format adapter not implemented")

type ImportOptions struct {
	ClassesFile string
	Overwrite   bool
}

type ExportOptions struct {
	CopyImages bool
	OnlyDone   bool
}

// Importer converts an external annotation format into the internal model.
type Importer interface {
	Format() Format
	Import(ctx context.Context, dir string, opts ImportOptions) ([]domain.ImageRecord, error)
}

// Exporter converts the internal model into an external annotation format.
type Exporter interface {
	Format() Format
	Export(ctx context.Context, dir string, project *domain.Project, images []domain.ImageRecord, opts ExportOptions) error
}
