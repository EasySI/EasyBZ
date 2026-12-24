package ui

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/op/paint"

	"github.com/EasySI/EasyBZ/internal/media"
)

// decodeResult is delivered by a background decoder to the UI goroutine.
type decodeResult struct {
	key   string
	thumb bool
	img   image.Image
	ok    bool
}

// decodeKey distinguishes full-image requests from thumbnail requests for the
// same path.
func decodeKey(path string, thumb bool) string {
	if thumb {
		return "t:" + path
	}
	return "i:" + path
}

// decodeJob is one queued background decode.
type decodeJob struct {
	path  string
	thumb bool
	max   int // thumbnail bounding size
}

// decodeWorkers bounds how many images are decoded at once. Without a cap a
// burst of cache misses (scrolling a large workspace) would spawn hundreds of
// goroutines, each holding a decoded image in memory.
const (
	decodeWorkers = 4
	decodeQueue   = 64
)

// ensureDecodeWorkers lazily starts the fixed-size decode pool on first use. It
// runs on the UI goroutine, so the pool is created exactly once.
func (u *UI) ensureDecodeWorkers() {
	if u.jobs != nil {
		return
	}
	u.jobs = make(chan decodeJob, decodeQueue)
	for i := 0; i < decodeWorkers; i++ {
		go u.decodeWorker()
	}
}

// decodeWorker decodes queued jobs and posts results back to the UI goroutine.
// It only writes to the results channel, keeping the caches and pending map
// owned by the UI goroutine.
func (u *UI) decodeWorker() {
	for job := range u.jobs {
		res := decodeResult{key: job.path, thumb: job.thumb}
		if img, err := media.Decode(job.path); err == nil {
			if job.thumb {
				img = media.Thumbnail(img, job.max)
			}
			res.img, res.ok = img, true
		}
		u.results <- res
		if u.onDecoded != nil {
			u.onDecoded() // schedule a frame so the result is drained promptly
		}
	}
}

// LRU caps bound how many decoded images stay in memory. Full images are large
// (often several MB each) so only a handful are retained; thumbnails are small
// enough that a whole sidebar window plus scroll margin fits.
const (
	maxFullImages = 32
	maxThumbs     = 512
)

// keyLRU records the last-use order of cache keys so the least-recently-used
// entry can be evicted once a cache exceeds its cap. It is owned by the UI
// goroutine, like the caches it accompanies.
type keyLRU struct {
	clock uint64
	tick  map[string]uint64
}

func (l *keyLRU) touch(key string) {
	if l.tick == nil {
		l.tick = make(map[string]uint64)
	}
	l.clock++
	l.tick[key] = l.clock
}

// trim evicts least-recently-used keys from cache until it holds at most limit
// entries. Keys without a recorded tick (seeded directly outside the decode
// path) are evicted first.
func (l *keyLRU) trim(cache map[string]sceneImage, limit int) {
	for len(cache) > limit {
		oldest := ""
		var oldestTick uint64
		found := false
		for k := range cache {
			t, ok := l.tick[k]
			if !ok {
				oldest, found = k, true
				break
			}
			if !found || t < oldestTick {
				oldest, oldestTick, found = k, t, true
			}
		}
		if !found {
			return
		}
		delete(cache, oldest)
		delete(l.tick, oldest)
	}
}

// clearImageCache drops every decoded image and thumbnail together with their
// LRU bookkeeping. Called when switching workspaces so memory held for the
// previous project is released; decodes still in flight simply land in the
// fresh caches and age out normally.
func (u *UI) clearImageCache() {
	u.imgs = make(map[string]sceneImage)
	u.thumbs = make(map[string]sceneImage)
	u.imgLRU = keyLRU{}
	u.thumbLRU = keyLRU{}
}

// imageOp returns the cached full-resolution image at path. On a cache miss it
// schedules a background decode and returns false so the caller can draw a
// placeholder; a later frame swaps in the real image.
func (u *UI) imageOp(path string) (sceneImage, bool) {
	if path == "" {
		return sceneImage{}, false
	}
	if s, ok := u.imgs[path]; ok {
		u.imgLRU.touch(path)
		return s, s.size.X > 0
	}
	u.scheduleDecode(path, false)
	return sceneImage{}, false
}

// thumbOp returns the cached downscaled thumbnail for path, scheduling a
// background decode on a miss.
func (u *UI) thumbOp(path string) (sceneImage, bool) {
	if path == "" {
		return sceneImage{}, false
	}
	if s, ok := u.thumbs[path]; ok {
		u.thumbLRU.touch(path)
		return s, s.size.X > 0
	}
	u.scheduleDecode(path, true)
	return sceneImage{}, false
}

// scheduleDecode starts a background decode for path unless one is already in
// flight. It must run on the UI goroutine; the worker only sends its result on
// the results channel, so imgs/thumbs/pending stay UI-goroutine-owned.
func (u *UI) scheduleDecode(path string, thumb bool) {
	if u.results == nil {
		u.results = make(chan decodeResult, 128)
	}
	if u.pending == nil {
		u.pending = make(map[string]bool)
	}
	k := decodeKey(path, thumb)
	if u.pending[k] {
		return
	}
	u.ensureDecodeWorkers()
	u.pending[k] = true
	max := u.cfg.ThumbnailSize
	if max <= 0 {
		max = 320
	}
	select {
	case u.jobs <- decodeJob{path: path, thumb: thumb, max: max}:
	default:
		// Queue is full: drop the request and unmark it so a later frame
		// retries once the backlog drains.
		delete(u.pending, k)
	}
}

// drainDecodes moves any completed background decodes into the caches. It runs
// on the UI goroutine at the start of each frame.
func (u *UI) drainDecodes() {
	if u.results == nil {
		return
	}
	if u.imgs == nil {
		u.imgs = make(map[string]sceneImage)
	}
	if u.thumbs == nil {
		u.thumbs = make(map[string]sceneImage)
	}
	for {
		select {
		case r := <-u.results:
			delete(u.pending, decodeKey(r.key, r.thumb))
			var s sceneImage
			if r.ok {
				s = sceneImage{op: paint.NewImageOp(r.img), size: r.img.Bounds().Size()}
			}
			if r.thumb {
				u.thumbs[r.key] = s
				u.thumbLRU.touch(r.key)
				u.thumbLRU.trim(u.thumbs, maxThumbs)
			} else {
				u.imgs[r.key] = s
				u.imgLRU.touch(r.key)
				u.imgLRU.trim(u.imgs, maxFullImages)
			}
		default:
			return
		}
	}
}

// parseColor turns "#rrggbb" (or "rrggbb") into a colour, falling back to def.
func parseColor(s string, def color.NRGBA) color.NRGBA {
	s = strings.TrimSpace(strings.TrimPrefix(s, "#"))
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return def
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return def
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// labelPalette is the default colour cycle for labels without an explicit one.
var labelPalette = []color.NRGBA{
	c(0xf97316), c(0x3b82f6), c(0x10b981), c(0xef4444),
	c(0x8b5cf6), c(0xec4899), c(0x06b6d4), c(0xf59e0b),
}

func paletteColor(i int) color.NRGBA {
	if len(labelPalette) == 0 {
		return c(0x3b82f6)
	}
	return labelPalette[((i%len(labelPalette))+len(labelPalette))%len(labelPalette)]
}
