package demo

import (
	"bytes"
	"context"
	"fmt"
	"strings"
)

// document is one file a book holds.
type document struct {
	name    string
	content []byte
}

// bookDocuments are those of a book by its rank: one book in three holds an extract, a sheet or
// both.
func bookDocuments(rank int) []document {
	if rank%3 != 1 {
		return nil
	}
	title := bookTitle(rank)
	slug := slugOf(title)
	extract := document{"extrait-" + slug + ".txt", extractOf(rank, title)}
	sheet := document{"fiche-" + slug + ".pdf", sheetOf(title)}
	switch rank / 3 % 3 {
	case 0:
		return []document{extract, sheet}
	case 1:
		return []document{extract}
	default:
		return []document{sheet}
	}
}

// keepDocuments keeps those of every book and returns their ids by the rank of the book.
func (l *loading) keepDocuments(ctx context.Context) ([][]string, error) {
	ids := make([][]string, bookCount)
	for rank := range bookCount {
		for _, held := range bookDocuments(rank) {
			id, err := l.keepFile(ctx, held.name, held.content)
			if err != nil {
				return nil, fmt.Errorf("keep the document %q: %w", held.name, err)
			}
			ids[rank] = append(ids[rank], id)
		}
	}
	return ids, nil
}

func slugOf(title string) string {
	plain := strings.NewReplacer("é", "e", "è", "e", "ê", "e", "à", "a", "â", "a", "î", "i", "ô", "o",
		"'", "-", " ", "-")
	return plain.Replace(strings.ToLower(title))
}

func extractOf(rank int, title string) []byte {
	texts := summaries()
	return fmt.Appendf(nil, "%s\n\nExtrait du premier chapitre.\n\n%s\nOn n'en parla d'abord qu'à voix basse, "+
		"puis tout le monde voulut savoir la suite.\n", title, texts[rank%len(texts)])
}

// sheetOf is the smallest PDF of one page holding the title, in the Latin-1 its font reads.
func sheetOf(title string) []byte {
	text := []byte("BT /F1 18 Tf 72 760 Td (")
	for _, letter := range "Fiche : " + title {
		switch {
		case letter == '(' || letter == ')' || letter == '\\':
			text = append(text, '\\', byte(letter))
		case letter < 256:
			text = append(text, byte(letter))
		default:
			text = append(text, '?')
		}
	}
	text = append(text, ") Tj ET"...)
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(text), text),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
	}
	return pdf(objects)
}

// pdf writes the objects, numbered from 1, the first being the root, with where each starts.
func pdf(objects []string) []byte {
	out := bytes.NewBufferString("%PDF-1.4\n")
	starts := make([]int, len(objects))
	for i, object := range objects {
		starts[i] = out.Len()
		fmt.Fprintf(out, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	table := out.Len()
	fmt.Fprintf(out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, start := range starts {
		fmt.Fprintf(out, "%010d 00000 n \n", start)
	}
	fmt.Fprintf(out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, table)
	return out.Bytes()
}
