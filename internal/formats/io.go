package formats

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/media"
)

// Export writes images in the requested external format. Each record's Path
// must be an absolute image path.
func Export(ctx context.Context, f Format, dir string, project *domain.Project,
	images []domain.ImageRecord, opts ExportOptions) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	switch f {
	case FormatLabelMe:
		return exportLabelMe(dir, images, opts)
	case FormatCOCO:
		return exportCOCO(dir, project, images, opts)
	case FormatYOLO:
		return exportYOLO(dir, project, images, opts)
	case FormatVOC:
		return exportVOC(dir, images, opts)
	default:
		return ErrNotImplemented
	}
}

// Import reads an external annotation directory into image records. Returned
// records carry absolute image paths and absolute pixel annotations.
func Import(ctx context.Context, f Format, dir string, opts ImportOptions) ([]domain.ImageRecord, error) {
	switch f {
	case FormatLabelMe:
		return importLabelMe(dir)
	case FormatCOCO:
		return importCOCO(dir)
	case FormatYOLO:
		return importYOLO(dir, opts)
	case FormatVOC:
		return importVOC(dir)
	default:
		return nil, ErrNotImplemented
	}
}

// ---------- helpers ----------

func stem(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func dims(rec domain.ImageRecord) (int, int) {
	if rec.Width > 0 && rec.Height > 0 {
		return rec.Width, rec.Height
	}
	w, h, err := media.Config(rec.Path)
	if err != nil {
		return 0, 0
	}
	return w, h
}

// categoryTable assigns a stable id/index to every label, in project order
// first and then any extra labels found in the data.
type categoryTable struct {
	names []string
	index map[string]int
}

func newCategoryTable(project *domain.Project, images []domain.ImageRecord) *categoryTable {
	t := &categoryTable{index: map[string]int{}}
	add := func(name string) {
		if name == "" {
			return
		}
		if _, ok := t.index[name]; ok {
			return
		}
		t.index[name] = len(t.names)
		t.names = append(t.names, name)
	}
	if project != nil {
		for _, l := range project.Labels {
			add(l.Name)
		}
	}
	for _, rec := range images {
		for _, a := range rec.Annotations {
			add(a.Label)
		}
	}
	return t
}

// pathWithin reports whether p stays inside root after cleaning.
func pathWithin(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// datasetImagePath resolves an image reference found in an annotation file.
// Absolute paths are accepted only when they stay under root; relative paths
// are resolved against base. Values that escape root (via "..", an absolute
// path outside it, or Windows-style separators) are rejected with ok=false.
func datasetImagePath(root, base, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	name = strings.ReplaceAll(name, "\\", "/")
	var p string
	if filepath.IsAbs(name) {
		p = filepath.Clean(name)
	} else {
		p = filepath.Join(base, filepath.FromSlash(name))
	}
	if !pathWithin(root, p) {
		return "", false
	}
	return p, true
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// rotatedRectCorners returns the four corners of a rotated rectangle in image
// pixels, matching the on-canvas rendering. Order is TL, TR, BR, BL.
func rotatedRectCorners(a domain.Annotation) []domain.Point {
	if a.Center == nil || a.Size == nil {
		return nil
	}
	cx, cy := a.Center.X, a.Center.Y
	hw, hh := a.Size.W/2, a.Size.H/2
	rad := a.Angle * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	local := [][2]float64{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}}
	out := make([]domain.Point, 0, 4)
	for _, l := range local {
		out = append(out, domain.Point{
			X: cx + l[0]*cos - l[1]*sin,
			Y: cy + l[0]*sin + l[1]*cos,
		})
	}
	return out
}

// ---------- LabelMe ----------

type labelMeShape struct {
	Label     string      `json:"label"`
	Points    [][]float64 `json:"points"`
	ShapeType string      `json:"shape_type"`
	Closed    bool        `json:"closed,omitempty"`
}

type labelMeFile struct {
	Version     string         `json:"version"`
	Shapes      []labelMeShape `json:"shapes"`
	ImagePath   string         `json:"imagePath"`
	ImageData   any            `json:"imageData"`
	ImageHeight int            `json:"imageHeight"`
	ImageWidth  int            `json:"imageWidth"`
}

func exportLabelMe(dir string, images []domain.ImageRecord, opts ExportOptions) error {
	for _, rec := range images {
		if opts.OnlyDone && rec.Status != domain.StatusDone {
			continue
		}
		w, h := dims(rec)
		lf := labelMeFile{
			Version: "5.0", ImagePath: filepath.Base(rec.Path),
			ImageHeight: h, ImageWidth: w,
		}
		for _, a := range rec.Annotations {
			sh := labelMeShape{Label: a.Label}
			switch a.Type {
			case domain.ShapeRectangle:
				sh.ShapeType = "rectangle"
			case domain.ShapePolygon:
				sh.ShapeType = "polygon"
			case domain.ShapePolyline:
				sh.ShapeType = "linestrip"
			case domain.ShapePoint:
				sh.ShapeType = "point"
			case domain.ShapeRotatedRect:
				// LabelMe has no rotated-rectangle type; emit the four corners
				// as a polygon so the rotation survives the round-trip.
				sh.ShapeType = "polygon"
			default:
				sh.ShapeType = string(a.Type)
			}
			pts := a.Points
			if a.Type == domain.ShapeRotatedRect {
				pts = rotatedRectCorners(a)
			}
			for _, p := range pts {
				sh.Points = append(sh.Points, []float64{p.X, p.Y})
			}
			lf.Shapes = append(lf.Shapes, sh)
		}
		data, err := json.MarshalIndent(lf, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, stem(rec.Path)+".json"), data, 0o644); err != nil {
			return err
		}
		if opts.CopyImages {
			_ = copyFile(rec.Path, filepath.Join(dir, filepath.Base(rec.Path)))
		}
	}
	return nil
}

func importLabelMe(dir string) ([]domain.ImageRecord, error) {
	var out []domain.ImageRecord
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".json") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var lf labelMeFile
		if json.Unmarshal(data, &lf) != nil {
			return nil
		}
		imgPath, ok := datasetImagePath(dir, filepath.Dir(path), lf.ImagePath)
		if !ok {
			return nil
		}
		if _, err := os.Stat(imgPath); err != nil {
			return nil
		}
		rec := domain.NewImageRecord(imgPath, lf.ImageWidth, lf.ImageHeight)
		for _, sh := range lf.Shapes {
			ann := annotationFromShape(sh, rec.Path)
			if ann != nil {
				rec.Annotations = append(rec.Annotations, *ann)
			}
		}
		if len(rec.Annotations) > 0 {
			rec.Status = domain.StatusInProgress
		}
		out = append(out, *rec)
		return nil
	})
	return out, err
}

func annotationFromShape(sh labelMeShape, imgPath string) *domain.Annotation {
	pts := make([]domain.Point, 0, len(sh.Points))
	for _, p := range sh.Points {
		if len(p) >= 2 {
			pts = append(pts, domain.Point{X: p[0], Y: p[1]})
		}
	}
	var typ domain.ShapeType
	switch sh.ShapeType {
	case "rectangle":
		typ = domain.ShapeRectangle
	case "polygon":
		typ = domain.ShapePolygon
	case "point":
		typ = domain.ShapePoint
	case "linestrip", "line":
		typ = domain.ShapePolyline
	default:
		return nil
	}
	a := domain.NewAnnotation("", typ, sh.Label, pts)
	a.Closed = typ == domain.ShapePolygon
	return &a
}

// ---------- COCO ----------

type cocoImage struct {
	ID       int    `json:"id"`
	FileName string `json:"file_name"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type cocoCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type cocoAnnotation struct {
	ID           int       `json:"id"`
	ImageID      int       `json:"image_id"`
	CategoryID   int       `json:"category_id"`
	BBox         []float64 `json:"bbox"`
	Area         float64   `json:"area"`
	Segmentation any       `json:"segmentation,omitempty"`
	ISCrowd      int       `json:"iscrowd"`
}

type cocoDoc struct {
	Images      []cocoImage      `json:"images"`
	Annotations []cocoAnnotation `json:"annotations"`
	Categories  []cocoCategory   `json:"categories"`
}

func exportCOCO(dir string, project *domain.Project, images []domain.ImageRecord, opts ExportOptions) error {
	tab := newCategoryTable(project, images)
	doc := cocoDoc{}
	for _, name := range tab.names {
		doc.Categories = append(doc.Categories, cocoCategory{ID: tab.index[name] + 1, Name: name})
	}
	annID := 1
	for i, rec := range images {
		if opts.OnlyDone && rec.Status != domain.StatusDone {
			continue
		}
		w, h := dims(rec)
		imgID := i + 1
		doc.Images = append(doc.Images, cocoImage{
			ID: imgID, FileName: filepath.Base(rec.Path), Width: w, Height: h,
		})
		for _, a := range rec.Annotations {
			cid, ok := tab.index[a.Label]
			if !ok {
				continue
			}
			ca := cocoAnnotation{ID: annID, ImageID: imgID, CategoryID: cid + 1}
			switch a.Type {
			case domain.ShapePolygon:
				b := a.Bounds()
				ca.BBox = []float64{b.MinX, b.MinY, b.Width(), b.Height()}
				ca.Area = b.Area()
				seg := make([]float64, 0, len(a.Points)*2)
				for _, p := range a.Points {
					seg = append(seg, p.X, p.Y)
				}
				ca.Segmentation = [][]float64{seg}
			case domain.ShapeRectangle:
				b := a.Bounds()
				ca.BBox = []float64{b.MinX, b.MinY, b.Width(), b.Height()}
				ca.Area = b.Area()
			case domain.ShapeRotatedRect:
				// COCO segmentation keeps the true rotated outline; bbox stays
				// axis-aligned and area is the rectangle's real W×H area.
				corners := rotatedRectCorners(a)
				if len(corners) == 0 {
					continue
				}
				seg := make([]float64, 0, len(corners)*2)
				for _, p := range corners {
					seg = append(seg, p.X, p.Y)
				}
				ca.Segmentation = [][]float64{seg}
				b := a.Bounds()
				ca.BBox = []float64{b.MinX, b.MinY, b.Width(), b.Height()}
				ca.Area = a.Size.W * a.Size.H
			default:
				b := a.Bounds()
				if b.Width() <= 0 || b.Height() <= 0 {
					continue
				}
				ca.BBox = []float64{b.MinX, b.MinY, b.Width(), b.Height()}
				ca.Area = b.Area()
			}
			doc.Annotations = append(doc.Annotations, ca)
			annID++
		}
		if opts.CopyImages {
			_ = copyFile(rec.Path, filepath.Join(dir, filepath.Base(rec.Path)))
		}
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "annotations.json"), data, 0o644)
}

// segmentationPoints extracts a polygon from a COCO segmentation value. COCO
// allows a single flat ring [x1,y1,...] or a list of rings [[...],...]. RLE
// (an object) is not a polygon and yields nil so the caller falls back to bbox.
func segmentationPoints(seg any) []domain.Point {
	flat, ok := seg.([]any)
	if !ok || len(flat) == 0 {
		return nil
	}
	// Unwrap one ring level when segmentation is a list of rings.
	if _, nested := flat[0].([]any); nested {
		flat, _ = flat[0].([]any)
	}
	pts := make([]domain.Point, 0, len(flat)/2)
	for i := 0; i+1 < len(flat); i += 2 {
		x, okx := flat[i].(float64)
		y, oky := flat[i+1].(float64)
		if !okx || !oky {
			return nil
		}
		pts = append(pts, domain.Point{X: x, Y: y})
	}
	if len(pts) < 3 {
		return nil
	}
	return pts
}

func importCOCO(dir string) ([]domain.ImageRecord, error) {
	var doc cocoDoc
	found := false
	walkErr := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || found || !strings.HasSuffix(strings.ToLower(path), ".json") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var probe cocoDoc
		if json.Unmarshal(data, &probe) == nil && len(probe.Annotations) > 0 && len(probe.Images) > 0 {
			doc = probe
			found = true
		}
		return nil
	})
	if !found {
		if walkErr != nil {
			return nil, walkErr
		}
		return nil, errors.New("未找到 COCO annotations.json")
	}
	catName := map[int]string{}
	for _, c := range doc.Categories {
		catName[c.ID] = c.Name
	}
	byImage := map[int]*domain.ImageRecord{}
	order := []int{}
	seen := map[int]bool{}
	for _, im := range doc.Images {
		if seen[im.ID] {
			continue // duplicate image id: keep the first entry
		}
		seen[im.ID] = true
		imgPath, ok := datasetImagePath(dir, dir, im.FileName)
		if !ok {
			continue // image reference escapes the dataset directory
		}
		w, h := im.Width, im.Height
		if w <= 0 || h <= 0 {
			if cw, ch, err := media.Config(imgPath); err == nil {
				w, h = cw, ch
			}
		}
		rec := domain.NewImageRecord(imgPath, w, h)
		byImage[im.ID] = rec
		order = append(order, im.ID)
	}
	for _, ca := range doc.Annotations {
		rec, ok := byImage[ca.ImageID]
		if !ok {
			continue
		}
		name := catName[ca.CategoryID]
		if name == "" {
			continue // unknown category: skip rather than import a blank label
		}
		typ := domain.ShapeRectangle
		var pts []domain.Point
		if poly := segmentationPoints(ca.Segmentation); len(poly) > 0 {
			typ = domain.ShapePolygon
			pts = poly
		}
		if len(pts) == 0 && len(ca.BBox) == 4 && ca.BBox[2] > 0 && ca.BBox[3] > 0 {
			pts = []domain.Point{
				{X: ca.BBox[0], Y: ca.BBox[1]},
				{X: ca.BBox[0] + ca.BBox[2], Y: ca.BBox[1] + ca.BBox[3]},
			}
		}
		if len(pts) == 0 {
			continue
		}
		a := domain.NewAnnotation("", typ, name, pts)
		a.Closed = typ == domain.ShapePolygon
		rec.Annotations = append(rec.Annotations, a)
	}
	out := make([]domain.ImageRecord, 0, len(order))
	for _, id := range order {
		rec := byImage[id]
		if _, err := os.Stat(rec.Path); err != nil {
			continue
		}
		if len(rec.Annotations) > 0 {
			rec.Status = domain.StatusInProgress
		}
		out = append(out, *rec)
	}
	return out, nil
}

// ---------- YOLO ----------

func exportYOLO(dir string, project *domain.Project, images []domain.ImageRecord, opts ExportOptions) error {
	tab := newCategoryTable(project, images)
	labelsDir := filepath.Join(dir, "labels")
	imagesDir := filepath.Join(dir, "images")
	if err := os.MkdirAll(labelsDir, 0o755); err != nil {
		return err
	}
	if opts.CopyImages {
		if err := os.MkdirAll(imagesDir, 0o755); err != nil {
			return err
		}
	}
	for _, rec := range images {
		if opts.OnlyDone && rec.Status != domain.StatusDone {
			continue
		}
		w, h := dims(rec)
		if w <= 0 || h <= 0 {
			continue
		}
		var b strings.Builder
		for _, a := range rec.Annotations {
			cid, ok := tab.index[a.Label]
			if !ok {
				continue
			}
			// YOLO TXT export only supports axis-aligned boxes, so rotated
			// rectangles are written as their bounding box (angle dropped).
			bb := a.Bounds()
			if bb.Width() <= 0 || bb.Height() <= 0 {
				continue
			}
			cx := (bb.MinX + bb.Width()/2) / float64(w)
			cy := (bb.MinY + bb.Height()/2) / float64(h)
			nw := bb.Width() / float64(w)
			nh := bb.Height() / float64(h)
			fmt.Fprintf(&b, "%d %.6f %.6f %.6f %.6f\n", cid, cx, cy, nw, nh)
		}
		if err := os.WriteFile(filepath.Join(labelsDir, stem(rec.Path)+".txt"), []byte(b.String()), 0o644); err != nil {
			return err
		}
		if opts.CopyImages {
			_ = copyFile(rec.Path, filepath.Join(imagesDir, filepath.Base(rec.Path)))
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "classes.txt"), []byte(strings.Join(tab.names, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	var y strings.Builder
	fmt.Fprintf(&y, "path: .\ntrain: images\nnc: %d\nnames:\n", len(tab.names))
	for i, n := range tab.names {
		fmt.Fprintf(&y, "  %d: %s\n", i, n)
	}
	return os.WriteFile(filepath.Join(dir, "data.yaml"), []byte(y.String()), 0o644)
}

func importYOLO(dir string, opts ImportOptions) ([]domain.ImageRecord, error) {
	names := loadYOLOClasses(dir, opts.ClassesFile)
	if len(names) == 0 {
		return nil, errors.New("未找到 YOLO 类别文件（classes.txt / data.yaml）")
	}
	var out []domain.ImageRecord
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !media.IsSupported(path) {
			return nil
		}
		w, h, e := media.Config(path)
		if e != nil {
			return nil
		}
		labelPath := findLabelFile(dir, path)
		rec := domain.NewImageRecord(path, w, h)
		if labelPath != "" {
			if data, e := os.ReadFile(labelPath); e == nil {
				for _, line := range strings.Split(string(data), "\n") {
					f := strings.Fields(line)
					if len(f) < 5 {
						continue
					}
					ci, e1 := strconv.Atoi(f[0])
					cx, e2 := strconv.ParseFloat(f[1], 64)
					cy, e3 := strconv.ParseFloat(f[2], 64)
					nw, e4 := strconv.ParseFloat(f[3], 64)
					nh, e5 := strconv.ParseFloat(f[4], 64)
					if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || ci < 0 || ci >= len(names) {
						continue
					}
					x0 := (cx - nw/2) * float64(w)
					y0 := (cy - nh/2) * float64(h)
					x1 := (cx + nw/2) * float64(w)
					y1 := (cy + nh/2) * float64(h)
					a := domain.NewAnnotation("", domain.ShapeRectangle, names[ci],
						[]domain.Point{{X: x0, Y: y0}, {X: x1, Y: y1}})
					rec.Annotations = append(rec.Annotations, a)
				}
			}
		}
		if len(rec.Annotations) > 0 {
			rec.Status = domain.StatusInProgress
		}
		out = append(out, *rec)
		return nil
	})
	return out, err
}

func loadYOLOClasses(dir, classesFile string) []string {
	if classesFile != "" {
		if data, err := os.ReadFile(classesFile); err == nil {
			return splitLines(string(data))
		}
	}
	if data, err := os.ReadFile(filepath.Join(dir, "classes.txt")); err == nil {
		return splitLines(string(data))
	}
	if data, err := os.ReadFile(filepath.Join(dir, "data.yaml")); err == nil {
		var out []string
		inNames := false
		for _, line := range strings.Split(string(data), "\n") {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, "names:") {
				inNames = true
				continue
			}
			if inNames && strings.Contains(t, ":") {
				parts := strings.SplitN(t, ":", 2)
				name := strings.TrimSpace(parts[1])
				name = strings.Trim(name, "'\"")
				if name != "" {
					out = append(out, name)
				}
			}
		}
		return out
	}
	return nil
}

func splitLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// findLabelFile locates the YOLO .txt for an image, checking common layouts.
func findLabelFile(root, imgPath string) string {
	s := stem(imgPath)
	candidates := []string{
		filepath.Join(filepath.Dir(imgPath), s+".txt"),
		filepath.Join(root, "labels", s+".txt"),
	}
	// labels/train vs images/train mirroring.
	rel, err := filepath.Rel(root, imgPath)
	if err == nil {
		candidates = append(candidates, filepath.Join(root, strings.Replace(rel, string(filepath.Separator)+"images"+string(filepath.Separator), string(filepath.Separator)+"labels"+string(filepath.Separator), 1)))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// ---------- Pascal VOC ----------

type vocBox struct {
	XMin int `xml:"xmin"`
	YMin int `xml:"ymin"`
	XMax int `xml:"xmax"`
	YMax int `xml:"ymax"`
}

type vocObject struct {
	Name string `xml:"name"`
	Box  vocBox `xml:"bndbox"`
}

type vocDoc struct {
	XMLName  xml.Name    `xml:"annotation"`
	Filename string      `xml:"filename"`
	Width    int         `xml:"size>width"`
	Height   int         `xml:"size>height"`
	Objects  []vocObject `xml:"object"`
}

func exportVOC(dir string, images []domain.ImageRecord, opts ExportOptions) error {
	for _, rec := range images {
		if opts.OnlyDone && rec.Status != domain.StatusDone {
			continue
		}
		w, h := dims(rec)
		doc := vocDoc{Filename: filepath.Base(rec.Path), Width: w, Height: h}
		for _, a := range rec.Annotations {
			// VOC only supports axis-aligned boxes, so rotated rectangles are
			// written as their bounding box (angle dropped).
			b := a.Bounds()
			if b.Width() <= 0 || b.Height() <= 0 {
				continue
			}
			doc.Objects = append(doc.Objects, vocObject{
				Name: a.Label,
				Box: vocBox{
					XMin: int(b.MinX), YMin: int(b.MinY),
					XMax: int(b.MaxX), YMax: int(b.MaxY),
				},
			})
		}
		data, err := xml.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		data = append([]byte(`<?xml version="1.0" encoding="utf-8"?>`+"\n"), data...)
		if err := os.WriteFile(filepath.Join(dir, stem(rec.Path)+".xml"), data, 0o644); err != nil {
			return err
		}
		if opts.CopyImages {
			_ = copyFile(rec.Path, filepath.Join(dir, filepath.Base(rec.Path)))
		}
	}
	return nil
}

func importVOC(dir string) ([]domain.ImageRecord, error) {
	var out []domain.ImageRecord
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".xml") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var doc vocDoc
		if xml.Unmarshal(data, &doc) != nil {
			return nil
		}
		imgPath, ok := datasetImagePath(dir, filepath.Dir(path), doc.Filename)
		if !ok {
			return nil
		}
		if _, err := os.Stat(imgPath); err != nil {
			return nil
		}
		rec := domain.NewImageRecord(imgPath, doc.Width, doc.Height)
		for _, o := range doc.Objects {
			a := domain.NewAnnotation("", domain.ShapeRectangle, o.Name, []domain.Point{
				{X: float64(o.Box.XMin), Y: float64(o.Box.YMin)},
				{X: float64(o.Box.XMax), Y: float64(o.Box.YMax)},
			})
			rec.Annotations = append(rec.Annotations, a)
		}
		if len(rec.Annotations) > 0 {
			rec.Status = domain.StatusInProgress
		}
		out = append(out, *rec)
		return nil
	})
	return out, err
}
