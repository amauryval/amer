package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Fold(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{name: "lower case stays", text: "élan", want: "élan"},
		{name: "capitals become lower case", text: "ÉLAN", want: "élan"},
		{name: "a mix of both", text: "Élan Vital", want: "élan vital"},
		{name: "an accented capital folds too", text: "Ä Ö", want: "ä ö"},
		{name: "no letter is changed", text: "a%b_1", want: "a%b_1"},
		{name: "empty", text: "", want: ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, Fold(c.text))
		})
	}
}
