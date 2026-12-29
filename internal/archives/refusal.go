package archives

import (
	"errors"
	"fmt"

	"github.com/amauryval/amer/internal/sealed"
)

// The reasons an archive is refused for.
const (
	Unreadable = "unreadable"
	Damaged    = "damaged"
	OtherKey   = "key"
	Newer      = "newer"
	// MigrationsRefused is what the start would refuse of the database under the migrations given.
	MigrationsRefused = "migrations_refused"
)

// Refusal is why an archive cannot be restored, its message beginning by its reason.
type Refusal struct {
	Reason string
	cause  error
}

func (r *Refusal) Error() string { return r.Reason + ": " + r.cause.Error() }

func (r *Refusal) Unwrap() error { return r.cause }

func refuse(reason, format string, args ...any) error {
	return &Refusal{Reason: reason, cause: fmt.Errorf(format, args...)}
}

// sealedFailure tells the refusals of an encrypted content apart from the failures to read it.
func sealedFailure(err error) error {
	switch {
	case errors.Is(err, sealed.ErrKey):
		return &Refusal{Reason: OtherKey, cause: err}
	case errors.Is(err, sealed.ErrDamaged):
		return &Refusal{Reason: Damaged, cause: err}
	default:
		return err
	}
}
