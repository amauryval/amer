package jobs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Reserved(t *testing.T) {
	cases := []struct {
		name string
		job  string
		want bool
	}{
		{name: "the archive job of Amer", job: ArchiveJob, want: true},
		{name: "the restore job of Amer", job: RestoreJob, want: true},
		{name: "another name under the prefix", job: "_other", want: true},
		{name: "a project's job", job: "nightly", want: false},
		{name: "an empty name", job: "", want: false},
		{name: "a prefix inside the name", job: "a_b", want: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, Reserved(c.job))
		})
	}
}
