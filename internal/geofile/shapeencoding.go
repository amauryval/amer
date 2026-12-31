package geofile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/files"
)

const (
	shapeCode  = 9994
	shapeHead  = 100
	dbfHead    = 32
	dbfDeleted = '*'
	dbfField   = 32
	dbfName    = 11
	dbfEnd     = 0x0D

	cpgUTF8   = "UTF-8"
	cpgLatin1 = "ISO-8859-1"
)

// The names of the encodings a .cpg is read as, in upper case and without their separators.
var (
	utf8Names   = []string{"UTF8", "65001"}
	singleNames = []string{"1252", "CP1252", "WINDOWS1252", "ANSI1252", "ISO88591", "88591", "LATIN1", "28591"}
)

// recoding is what is left to do of the texts read. The one driver of this build recodes ISO-8859-1
// alone, so that Windows-1252 is read as such and its characters of its own are put back.
type recoding struct {
	windows bool
}

func (r recoding) text(read string) string {
	if !r.windows {
		return read
	}
	return strings.Map(files.Windows1252, read)
}

// checkShapefile refuses a .shp that is none or a file cut short, which GDAL reads in part without a
// word, and writes the .cpg the driver reads the texts by.
func checkShapefile(directory string) (recoding, error) {
	var found recoding
	if err := checkShapes(filepath.Join(directory, opened+shpSuffix)); err != nil {
		return found, err
	}
	ascii, utf, err := checkTable(filepath.Join(directory, opened+dbfSuffix))
	if err != nil {
		return found, err
	}
	cpg := filepath.Join(directory, opened+cpgSuffix)
	declared, err := os.ReadFile(cpg) //nolint:gosec // a file of ours
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return found, fmt.Errorf("read a .cpg: %w", err)
	}
	name := strings.Map(func(c rune) rune {
		if strings.ContainsRune("-_ \r\n\t\x00", c) {
			return -1
		}
		return c
	}, strings.ToUpper(string(bytes.TrimPrefix(declared, []byte(byteOrderMark)))))
	written := cpgUTF8
	switch {
	case name == "" && utf, slices.Contains(utf8Names, name), ascii:
	case name == "" || slices.Contains(singleNames, name):
		written, found.windows = cpgLatin1, true
	default:
		return found, errors.New("an encoding that cannot be read")
	}
	if err := os.WriteFile(cpg, []byte(written), 0o600); err != nil {
		return found, fmt.Errorf("write a .cpg: %w", err)
	}
	return found, nil
}

func checkShapes(path string) (err error) {
	file, size, err := measured(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	head := make([]byte, shapeHead)
	if _, err := io.ReadFull(file, head); err != nil || binary.BigEndian.Uint32(head) != shapeCode {
		return datafile.Unreadable(datafile.ReasonFormat, err)
	}
	if words := int64(binary.BigEndian.Uint32(head[24:])); 2*words > size {
		return errors.New("a .shp cut short")
	}
	return nil
}

// checkTable reports whether the texts of a .dbf are ASCII and whether they are UTF-8, which none at all
// are.
func checkTable(path string) (ascii, utf bool, err error) {
	file, size, err := measured(path)
	if errors.Is(err, os.ErrNotExist) {
		return true, true, nil
	}
	if err != nil {
		return false, false, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	head := make([]byte, dbfHead)
	if _, err := io.ReadFull(file, head); err != nil {
		return false, false, fmt.Errorf("read a .dbf: %w", err)
	}
	rows := int64(binary.LittleEndian.Uint32(head[4:]))
	start, length := int64(binary.LittleEndian.Uint16(head[8:])), int(binary.LittleEndian.Uint16(head[10:]))
	if start < dbfHead || length < 1 || start+rows*int64(length) > size {
		return false, false, errors.New("a .dbf cut short")
	}
	// The names of the fields are read with the records, so that their accents count.
	if _, err := file.Seek(dbfHead, io.SeekStart); err != nil {
		return false, false, err
	}
	fields := make([]byte, start-dbfHead)
	if _, err := io.ReadFull(file, fields); err != nil {
		return false, false, fmt.Errorf("read a .dbf: %w", err)
	}
	ascii, utf = true, true
	// A field is described in 32 bytes, its name first; a mark ends the list.
	for at := 0; at+dbfName <= len(fields) && fields[at] != dbfEnd; at += dbfField {
		name, _, _ := bytes.Cut(fields[at:at+dbfName], []byte{0})
		ascii, utf = ascii && isASCII(name), utf && utf8.Valid(name)
	}
	record := make([]byte, length)
	for range rows {
		if _, err := io.ReadFull(file, record); err != nil {
			return false, false, fmt.Errorf("read a .dbf: %w", err)
		}
		if record[0] == dbfDeleted {
			continue
		}
		ascii = ascii && isASCII(record)
		utf = utf && utf8.Valid(record)
	}
	return ascii, utf, nil
}

func isASCII(text []byte) bool {
	return !slices.ContainsFunc(text, func(b byte) bool { return b >= utf8.RuneSelf })
}

func measured(path string) (*os.File, int64, error) {
	file, err := os.Open(path) //nolint:gosec // a file of ours
	if err != nil {
		return nil, 0, fmt.Errorf("open a file taken out: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		return nil, 0, errors.Join(err, file.Close())
	}
	return file, info.Size(), nil
}
