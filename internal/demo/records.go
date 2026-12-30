package demo

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	authorCount = 40
	bookCount   = 150
	readerCount = 60
)

// library is the records being made, with the ids those pointing at them name.
type library struct {
	now    time.Time
	writes []store.Write

	genres, authors, libraries, books, readers []string
}

// records are those of every table, each after those it references; covers are by genre, documents
// by the rank of their book, dataFiles in the order of datasetFiles.
func records(now time.Time, covers []string, documents [][]string, dataFiles []string) []store.Write {
	l := &library{now: now}
	l.addGenres()
	l.addAuthors()
	l.addLibraries()
	l.addBooks(covers, documents)
	l.addReaders()
	l.addLoans()
	l.addDatasets(dataFiles)
	l.addProposals()
	l.addStocktakes()
	return l.writes
}

// add notes the creation of a record and returns its id.
func (l *library) add(name string, values store.Record) string {
	id := uuid.NewV7().String()
	values[schema.ColumnID] = id
	l.writes = append(l.writes, store.Write{Op: store.Create, Table: name, Values: values})
	return id
}

// daysAgo is the day that many days before today, or after it when negative.
func (l *library) daysAgo(days int) string {
	return l.now.AddDate(0, 0, -days).Format(time.DateOnly)
}

func day(year, month, date int) string {
	return time.Date(year, time.Month(month), date, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

func (l *library) addGenres() {
	palette := colourNames()
	for i, name := range genreNames() {
		l.genres = append(l.genres, l.add(genres, store.Record{"nom": name, "couleur": palette[i]}))
	}
}

func (l *library) addAuthors() {
	first, last, lands := firstNames(), authorNames(), countries()
	for i := range authorCount {
		given, land := first[(i*3)%len(first)], lands[i%len(lands)]
		l.authors = append(l.authors, l.add(authors, store.Record{
			"nom": last[i], "prenom": given, "pays": land,
			"naissance":  day(1935+(i*7)%40, 1+i%12, 1+(i*11)%28),
			"biographie": fmt.Sprintf("%s %s publie depuis %d ans (%s).", given, last[i], 3+i%30, land),
		}))
	}
}

func (l *library) addLibraries() {
	for _, place := range libraryPlaces() {
		values := store.Record{
			"nom": place.name, "emplacement": json.RawMessage(place.location), "secteur": json.RawMessage(place.area),
		}
		if place.round != "" {
			values["tournee"] = json.RawMessage(place.round)
		}
		if place.plan != "" {
			values["plan"] = json.RawMessage(place.plan)
		}
		l.libraries = append(l.libraries, l.add(libraries, values))
	}
}

func (l *library) addDatasets(ids []string) {
	for i, dataset := range datasetFiles() {
		l.add(datasets, store.Record{"nom": dataset.name, "description": dataset.description, "fichier": ids[i]})
	}
}

func (l *library) addProposals() {
	for i, author := range authorNames()[:3] {
		l.add(proposals, store.Record{
			"titre": bookTitle(bookCount - 1 - i), "auteur": author, "motif": "Demandé à l'accueil.",
		})
	}
}

func (l *library) addStocktakes() {
	for i, id := range l.libraries[:3] {
		l.add(stocktake, store.Record{
			"bibliotheque": id, "fait_le": l.daysAgo(30 + i*45), "remarque": "Rayonnages vérifiés.",
		})
	}
}

func bookTitle(rank int) string {
	heads, tails := titleHeads(), titleTails()
	return heads[rank%len(heads)] + " " + tails[rank/len(heads)]
}

func (l *library) addBooks(covers []string, documents [][]string) {
	texts, states := summaries(), conditions()
	for i := range bookCount {
		main := i % len(l.genres)
		listed := []string{l.genres[main]}
		if i%3 == 0 {
			listed = append(listed, l.genres[(main+1+i%5)%len(l.genres)])
		}
		note := ""
		if i%9 == 0 {
			note = "Exemplaire à vérifier au prochain inventaire."
		}
		values := store.Record{
			"titre":  bookTitle(i),
			"auteur": l.authors[(i*7)%len(l.authors)], "genres": listed, "isbn": isbn(i),
			"pages": 96 + (i*37)%620, "prix": float64(650+(i*130)%2400) / 100,
			"parution": day(1995+(i*13)%28, 1+i%12, 1+i%28),
			"etat":     states[(i/4)%len(states)], "couverture": covers[main],
			"resume": texts[i%len(texts)], "visible": i%10 != 7, "note_interne": note,
		}
		if i%10 != 9 {
			values["bibliotheque"] = l.libraries[(i*3)%len(l.libraries)]
		}
		if len(documents[i]) > 0 {
			values["documents"] = documents[i]
		}
		l.books = append(l.books, l.add(books, values))
	}
}

// isbn is a number of the right shape, its last digit checking the others.
func isbn(rank int) string {
	digits := "978" + strconv.Itoa(200_000_000+rank*7919)
	sum := 0
	for i, digit := range digits {
		sum += int(digit-'0') * (1 + 2*(i%2))
	}
	return digits + strconv.Itoa((10-sum%10)%10)
}

func (l *library) addReaders() {
	first, last := firstNames(), readerNames()
	ascii := strings.NewReplacer("é", "e", "è", "e", "É", "e", "ë", "e", "ï", "i")
	for i := range readerCount {
		given, family := first[i%len(first)], last[i%len(last)]
		values := store.Record{
			"nom": family, "prenom": given,
			"email":       strings.ToLower(ascii.Replace(given+"."+family)) + "@example.org",
			"inscription": l.daysAgo(400 + (i*17)%700), "actif": i%12 != 11,
		}
		if i%3 != 2 {
			values["genre_prefere"] = l.genres[(i*5)%len(l.genres)]
		}
		l.readers = append(l.readers, l.add(readers, values))
	}
}
