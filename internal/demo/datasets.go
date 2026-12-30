package demo

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const (
	visitDays        = 365
	acquisitionCount = 300
	frenchDay        = "02/01/2006"
)

// datasetFile is one record of the data files, with what makes its content.
type datasetFile struct {
	name, description, file string
	content                 func(ctx context.Context, now time.Time) ([]byte, error)
}

func datasetFiles() []datasetFile {
	return []datasetFile{
		{
			name: "Fréquentation des bibliothèques",
			description: "Une année de visites, bibliothèque par bibliothèque, lue telle quelle. " +
				"Essayez de la filtrer sur une bibliothèque ou de la trier par visites.",
			file: "frequentation.csv", content: visitsCSV,
		},
		{
			name: "Acquisitions (export Excel)",
			description: "Un export d'Excel en français, où la colonne « prix » est lue comme du texte. " +
				"Corrigez-la en nombre décimal : les prix « n.c. » deviennent des valeurs vides.",
			file: "acquisitions-excel.csv", content: acquisitionsCSV,
		},
		{
			name: "Historique des prêts",
			description: "Cent mille prêts sur dix ans, au format Parquet. " +
				"Essayez de les trier et de les filtrer.",
			file: "historique-prets.parquet", content: loanHistoryParquet,
		},
		{
			name: "Points de lecture",
			description: "Des boîtes à livres, des arrêts du bibliobus et des quartiers desservis, " +
				"au format GeoParquet. Regardez-les sur la carte.",
			file: "points-de-lecture.parquet", content: readingPointsParquet,
		},
	}
}

// keepDatasets makes and keeps the data files and returns their ids, in their order.
func (l *loading) keepDatasets(ctx context.Context, now time.Time) ([]string, error) {
	var ids []string
	for _, dataset := range datasetFiles() {
		content, err := dataset.content(ctx, now)
		if err != nil {
			return nil, fmt.Errorf("make the data file %q: %w", dataset.file, err)
		}
		id, err := l.keepFile(ctx, dataset.file, content)
		if err != nil {
			return nil, fmt.Errorf("keep the data file %q: %w", dataset.file, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// visitsCSV counts the visits of each library on each day of the year ending yesterday.
func visitsCSV(_ context.Context, now time.Time) ([]byte, error) {
	out := []byte("jour;code;bibliotheque;visites;temperature;ouverte\n")
	for day := range visitDays {
		date := now.AddDate(0, 0, day-visitDays).Format(frenchDay)
		for i, place := range libraryPlaces() {
			open := (day+i)%7 != 0
			visits := 0
			if open {
				visits = 20 + (day*37+i*53)%180
			}
			temperature := float64(40+(day*7+i*3)%190) / 10
			out = fmt.Appendf(out, "%s;%04d;%s;%d;%.1f;%t\n", date, 101+i, place.name, visits, temperature, open)
		}
	}
	return out, nil
}

// acquisitionsCSV is written as Excel does in French: Windows-1252, CRLF and decimal commas.
func acquisitionsCSV(_ context.Context, now time.Time) ([]byte, error) {
	genreList := genreNames()
	var out strings.Builder
	out.WriteString("reference;titre;genre;prix;acquis_le\r\n")
	for i := range acquisitionCount {
		title := strings.ReplaceAll(bookTitle(i%bookCount), "'", "’")
		switch i % 11 {
		case 3:
			title += " (chef-d’œuvre)"
		case 7:
			title += ", coffret à 30 €"
		}
		price := strings.Replace(fmt.Sprintf("%.2f", float64(650+(i*130)%2400)/100), ".", ",", 1)
		if i%40 == 17 {
			price = "n.c."
		}
		fmt.Fprintf(&out, "ACQ-%04d;%s;%s;%s;%s\r\n", i+1, title, genreList[(i*5)%len(genreList)], price,
			now.AddDate(0, 0, -(1+(i*29)%730)).Format(frenchDay))
	}
	return windows1252(out.String()), nil
}

// windows1252 writes a text of Latin-1 letters, œ, ’ and €.
func windows1252(text string) []byte {
	out := make([]byte, 0, len(text))
	for _, letter := range text {
		switch letter {
		case 'œ':
			out = append(out, 0x9C)
		case '’':
			out = append(out, 0x92)
		case '€':
			out = append(out, 0x80)
		default:
			out = append(out, byte(letter))
		}
	}
	return out
}
