package files

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	// The decoders of the images whose size is read.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"

	_ "golang.org/x/image/webp"

	"github.com/amauryval/amer/internal/store"
)

const (
	sniffed = 512
	// prologLimit bounds what is read before the root element of an XML.
	prologLimit = 1 << 20

	typeJPEG = "image/jpeg"
	typePNG  = "image/png"
	typeGIF  = "image/gif"
	typeWebP = "image/webp"
	typeSVG  = "image/svg+xml"
	typeHEIC = "image/heic"
)

// brands are the types of the ftyp boxes the standard library ignores.
var brands = map[string]string{
	"avif": "image/avif",
	"avis": "image/avif",
	"heic": typeHEIC,
	"heix": typeHEIC,
	"mif1": typeHEIC,
	"msf1": typeHEIC,
	"qt  ": "video/quicktime",
	"M4A ": "audio/mp4",
}

// inspect finds the type of a content, and the width and height of an image.
func inspect(content io.ReaderAt, name string, data *store.FileData) error {
	head := make([]byte, sniffed)
	n, err := content.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read a content: %w", err)
	}
	data.Type = typeOf(head[:n], io.NewSectionReader(content, 0, min(data.Size, prologLimit)))
	data.Type = toldApart(data.Type, head[:n], name, content, data.Size)
	data.Width, data.Height = dimensions(data.Type, io.NewSectionReader(content, 0, data.Size))
	return nil
}

func typeOf(head []byte, start io.Reader) string {
	if len(head) >= 12 && string(head[4:8]) == "ftyp" {
		if branded, known := brands[string(head[8:12])]; known {
			return branded
		}
	}
	detected, _, _ := strings.Cut(http.DetectContentType(head), ";")
	// An SVG opening on a comment is taken for HTML.
	if strings.HasPrefix(detected, "text/") && isSVG(start) {
		return typeSVG
	}
	return detected
}

// isSVG reports whether the root element of an XML is svg.
func isSVG(content io.Reader) bool {
	text, err := io.ReadAll(content)
	if err != nil {
		return false
	}
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(text, []byte("\ufeff"))))
	decoder.Strict = false
	// Only the name of the root is read, whatever the encoding declared.
	decoder.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) { return input, nil }
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch part := token.(type) {
		case xml.StartElement:
			return part.Name.Local == "svg"
		case xml.CharData:
			if len(bytes.TrimSpace(part)) > 0 {
				return false
			}
		}
	}
}

// dimensions are those of the image turned upright, 0 and 0 for what is no image read.
func dimensions(mediaType string, content *io.SectionReader) (width, height int64) {
	switch mediaType {
	case typeJPEG, typePNG, typeGIF, typeWebP:
		config, _, err := image.DecodeConfig(content)
		if err != nil {
			break
		}
		if sideways(orientation(mediaType, content)) {
			return int64(config.Height), int64(config.Width)
		}
		return int64(config.Width), int64(config.Height)
	}
	return 0, 0
}
