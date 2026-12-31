package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"
)

const (
	utf8Suffix = "-utf8"
	chunkSize  = 1 << 20
)

// ErrNotText is a content that is no text of one byte a character: UTF-16, or holding NUL bytes.
var ErrNotText = errors.New("the content is no text")

var errNotUTF8 = errors.New("not UTF-8")

// windows1252 are the characters of the bytes 0x80 to 0x9F, U+FFFD for those it does not define. The
// others are those of the same number.
var windows1252 = [32]rune{
	'\u20AC', utf8.RuneError, '\u201A', '\u0192', '\u201E', '\u2026', '\u2020', '\u2021',
	'\u02C6', '\u2030', '\u0160', '\u2039', '\u0152', utf8.RuneError, '\u017D', utf8.RuneError,
	utf8.RuneError, '\u2018', '\u2019', '\u201C', '\u201D', '\u2022', '\u2013', '\u2014',
	'\u02DC', '\u2122', '\u0161', '\u203A', '\u0153', utf8.RuneError, '\u017E', '\u0178',
}

// Windows1252 is the character a byte of Windows-1252 writes, given the one ISO-8859-1 reads in it.
func Windows1252(latin rune) rune {
	if latin < 0x80 || latin >= 0xA0 {
		return latin
	}
	return windows1252[latin-0x80]
}

// UTF8 is where a content is read in UTF-8: the content itself when it is, else its version read as
// Windows-1252, made in the cache when it is not there, one at a time, in the room asked for it.
func (d *Dir) UTF8(ctx context.Context, id string, room func(size int64) (release func(), err error)) (
	_ string, err error,
) {
	path, err := d.Path(id)
	if err != nil {
		return "", err
	}
	version := filepath.Join(d.cache, id+utf8Suffix)
	if found, err := exists(version); found || err != nil {
		return version, err
	}
	select {
	case d.transcoding <- struct{}{}:
		defer func() { <-d.transcoding }()
	case <-ctx.Done():
		return "", fmt.Errorf("wait to write a content in UTF-8: %w", ctx.Err())
	}
	if found, err := exists(version); found || err != nil {
		return version, err
	}
	content, err := d.root.Open(id)
	if err != nil {
		return "", fmt.Errorf("open a content: %w", err)
	}
	defer func() { err = errors.Join(err, content.Close()) }()
	valid, err := isUTF8(ctx, content)
	if err != nil || valid {
		return path, err
	}
	return version, d.writeUTF8(ctx, content, version, room)
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// writeUTF8 keeps the version of a content, asking for twice its size, which a text of accented
// letters never passes.
func (d *Dir) writeUTF8(ctx context.Context, content *os.File, version string,
	room func(size int64) (release func(), err error),
) error {
	info, err := content.Stat()
	if err != nil {
		return fmt.Errorf("measure a content: %w", err)
	}
	release, err := room(2 * info.Size())
	if err != nil {
		return err
	}
	defer release()
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("read a content again: %w", err)
	}
	return d.keepCached(version, func(out io.Writer) error { return transcode(ctx, out, content) })
}

// eachChunk reads a content piece by piece, given up with the context.
func eachChunk(ctx context.Context, content io.Reader,
	visit func(chunk []byte, last bool) (rest int, err error),
) error {
	buffer := make([]byte, chunkSize)
	held := 0
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read a content: %w", err)
		}
		n, err := io.ReadFull(content, buffer[held:])
		last := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
		if err != nil && !last {
			return fmt.Errorf("read a content: %w", err)
		}
		chunk := buffer[:held+n]
		rest, err := visit(chunk, last)
		if err != nil || last {
			return err
		}
		held = copy(buffer, chunk[len(chunk)-rest:])
	}
}

func isUTF8(ctx context.Context, content io.Reader) (bool, error) {
	err := eachChunk(ctx, content, func(chunk []byte, last bool) (int, error) {
		// A character cut by the end of the piece is checked with the next.
		end := len(chunk)
		if !last {
			start := end - 1
			for start > end-utf8.UTFMax && !utf8.RuneStart(chunk[start]) {
				start--
			}
			if !utf8.FullRune(chunk[start:]) {
				end = start
			}
		}
		if !utf8.Valid(chunk[:end]) {
			return 0, errNotUTF8
		}
		return len(chunk) - end, nil
	})
	if errors.Is(err, errNotUTF8) {
		return false, nil
	}
	return err == nil, err
}

// transcode writes a content of Windows-1252 in UTF-8.
func transcode(ctx context.Context, out io.Writer, content io.Reader) error {
	written := make([]byte, 0, chunkSize*utf8.UTFMax)
	first := true
	return eachChunk(ctx, content, func(chunk []byte, _ bool) (int, error) {
		marked := first && (bytes.HasPrefix(chunk, []byte{0xFF, 0xFE}) || bytes.HasPrefix(chunk, []byte{0xFE, 0xFF}))
		first = false
		if marked || bytes.IndexByte(chunk, 0) >= 0 {
			return 0, ErrNotText
		}
		written = written[:0]
		for _, b := range chunk {
			switch {
			case b < utf8.RuneSelf:
				written = append(written, b)
			case b < 0xA0:
				written = utf8.AppendRune(written, windows1252[b-0x80])
			default:
				written = utf8.AppendRune(written, rune(b))
			}
		}
		if _, err := out.Write(written); err != nil {
			return 0, fmt.Errorf("write a content in UTF-8: %w", err)
		}
		return 0, nil
	})
}
