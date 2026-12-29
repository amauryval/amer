package demo

import "github.com/amauryval/amer/internal/store"

const (
	loanDays  = 21
	openLoans = 40
	lateLoans = 25
)

// addLoans lends every book twice: once long ago and returned, then lately, some still under way
// and some late. A book is never lent twice at once.
func (l *library) addLoans() {
	for i := range bookCount {
		borrowed := 250 + (i*7)%110
		l.addReturned(i, (i*13)%readerCount, borrowed)
	}
	for i := range bookCount {
		reader := (i*11 + 5) % readerCount
		switch {
		case i < openLoans:
			l.addOpen(i, reader, i%loanDays)
		case i < openLoans+lateLoans:
			l.addOpen(i, reader, loanDays+2+(i*3)%50)
		default:
			l.addReturned(i, reader, 60+(i*7)%140)
		}
	}
}

// addReturned adds a loan given back 3 to 27 days later; days are counted back from today.
func (l *library) addReturned(book, reader, borrowed int) {
	values := l.loan(book, reader, borrowed, statusReturned)
	values["rendu_le"] = l.daysAgo(borrowed - 3 - (book*5)%25)
	l.add(loans, values)
}

// addOpen adds a loan not returned, late once past its term; an inactive reader has none.
func (l *library) addOpen(book, reader, borrowed int) {
	if reader%12 == 11 {
		reader--
	}
	status := statusOpen
	if borrowed > loanDays {
		status = statusLate
	}
	l.add(loans, l.loan(book, reader, borrowed, status))
}

func (l *library) loan(book, reader, borrowed int, status string) store.Record {
	return store.Record{
		"livre": l.books[book], "lecteur": l.readers[reader], "emprunte_le": l.daysAgo(borrowed),
		"a_rendre_le": l.daysAgo(borrowed - loanDays), "statut": status,
	}
}
