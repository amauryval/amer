package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"slices"

	"golang.org/x/image/draw"

	"github.com/amauryval/amer/internal/rules"
)

const (
	// reductionsEach is how many images are reduced at once for one visitor, who waits for nobody else
	// below reductionsAtOnce.
	reductionsEach   = 2
	reductionsAtOnce = 6
	// transcodingsAtOnce is how many contents are written in UTF-8 at once.
	transcodingsAtOnce = 4
	// maxPixels and maxSide bound the memory a reduction takes: what is decoded, and what is scaled,
	// which holds every row of the source.
	maxPixels   = 50_000_000
	maxSide     = 10_000
	jpegQuality = 80
)

// errImage is a content said to be an image that cannot be read as one.
var errImage = errors.New("the image cannot be read")

var (
	widths    = []int{256, 512, 1024}
	reducible = []string{typeJPEG, typePNG, typeWebP}
)

// Widths are those an image may be reduced to.
func Widths() []int {
	return slices.Clone(widths)
}

// ReducibleTypes are the types of the images that may be reduced.
func ReducibleTypes() []string {
	return slices.Clone(reducible)
}

// Image is a reduced image. CacheFailure tells why it could not be kept, the image being whole.
type Image struct {
	Content      io.ReadSeekCloser
	Type         string
	CacheFailure error
}

// picture is what the header of an image says of it.
type picture struct {
	width, height int
	turn          int
}

func (p picture) tooLarge() bool {
	return max(p.width, p.height) > maxSide || p.width*p.height > maxPixels
}

// Reduce gives the image of a content no wider than the width, made once and kept in the cache. It
// reports false when the content itself is to be served: narrow enough, too large, or not readable here,
// as an animated WebP that a browser shows.
func (d *Dir) Reduce(ctx context.Context, id string, width int) (Image, bool, error) {
	if err := checkID(id); err != nil {
		return Image{}, false, err
	}
	if kept, found := d.cached(id, width); found {
		return kept, true, nil
	}
	content, err := d.root.Open(id)
	if err != nil {
		return Image{}, false, fmt.Errorf("open a content: %w", err)
	}
	reduced, made, err := d.reduceOpened(ctx, content, id, width)
	if errors.Is(err, errImage) {
		err = nil
	}
	if err = errors.Join(err, content.Close()); err != nil {
		return Image{}, false, err
	}
	return reduced, made, nil
}

func (d *Dir) reduceOpened(ctx context.Context, content io.ReadSeeker, id string, width int) (
	Image, bool, error,
) {
	source, err := readPicture(content)
	if err != nil || source.width <= width || source.tooLarge() {
		return Image{}, false, err
	}
	release, err := d.slots.Take(ctx, rules.VisitorOf(ctx))
	if err != nil {
		return Image{}, false, fmt.Errorf("wait to reduce an image: %w", err)
	}
	defer release()
	if kept, found := d.cached(id, width); found {
		return kept, true, nil
	}
	encoded, mediaType, err := shrink(content, source, width)
	if err != nil {
		return Image{}, false, err
	}
	return Image{
		Content:      inMemory{bytes.NewReader(encoded)},
		Type:         mediaType,
		CacheFailure: d.keepReduced(id, width, encoded),
	}, true, nil
}

// readPicture reads the header of an image, its sides being those of the image turned upright.
func readPicture(content io.ReadSeeker) (picture, error) {
	config, format, err := image.DecodeConfig(content)
	if err != nil {
		return picture{}, unreadable(err)
	}
	at, ok := content.(io.ReaderAt)
	if !ok || config.Width < 1 || config.Height < 1 {
		return picture{}, errImage
	}
	found := picture{width: config.Width, height: config.Height, turn: orientation("image/"+format, at)}
	if sideways(found.turn) {
		found.width, found.height = found.height, found.width
	}
	return found, nil
}

// unreadable keeps the failures of the disk apart from those of the image.
func unreadable(err error) error {
	var onDisk *fs.PathError
	if errors.As(err, &onDisk) {
		return fmt.Errorf("read an image: %w", err)
	}
	return fmt.Errorf("%w: %w", errImage, err)
}

// shrink decodes an image, scales it then turns it upright, and encodes it without its data.
func shrink(content io.ReadSeeker, source picture, width int) ([]byte, string, error) {
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return nil, "", fmt.Errorf("read an image again: %w", err)
	}
	decoded, _, err := image.Decode(content)
	if err != nil {
		return nil, "", unreadable(err)
	}
	height := max(1, int(int64(source.height)*int64(width)/int64(source.width)))
	flat := image.Rect(0, 0, width, height)
	if sideways(source.turn) {
		flat = image.Rect(0, 0, height, width)
	}
	scaled := image.NewRGBA(flat)
	draw.CatmullRom.Scale(scaled, flat, decoded, decoded.Bounds(), draw.Src, nil)
	return encode(turned(scaled, source.turn))
}

func encode(img *image.RGBA) ([]byte, string, error) {
	var out bytes.Buffer
	mediaType := typePNG
	var err error
	if img.Opaque() {
		mediaType = typeJPEG
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality})
	} else {
		err = png.Encode(&out, img)
	}
	if err != nil {
		return nil, "", fmt.Errorf("encode a reduced image: %w", err)
	}
	return out.Bytes(), mediaType, nil
}

func turned(img *image.RGBA, turn int) *image.RGBA {
	if turn == upright {
		return img
	}
	sw, sh := img.Bounds().Dx(), img.Bounds().Dy()
	w, h := sw, sh
	if sideways(turn) {
		w, h = sh, sw
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			out.SetRGBA(x, y, img.RGBAAt(sourceOf(turn, x, y, sw, sh)))
		}
	}
	return out
}

// sourceOf is the pixel of an image of sw by sh shown at x, y once turned.
func sourceOf(turn, x, y, sw, sh int) (int, int) {
	switch turn {
	case 2:
		return sw - 1 - x, y
	case 3:
		return sw - 1 - x, sh - 1 - y
	case 4:
		return x, sh - 1 - y
	case 5:
		return y, x
	case 6:
		return y, sh - 1 - x
	case 7:
		return sw - 1 - y, sh - 1 - x
	default:
		return sw - 1 - y, x
	}
}
