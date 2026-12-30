package versions

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
)

func Test_Access_Projection(t *testing.T) {
	cases := []struct {
		name     string
		find     bool
		params   url.Values
		wantSRID int
	}{
		{name: "the list in another projection", params: url.Values{"srid": {"3857"}}, wantSRID: 3857},
		{name: "the record in another projection", find: true, params: url.Values{"srid": {"3857"}}, wantSRID: 3857},
		{name: "the list without srid, nothing to convert"},
		{name: "the record without srid, nothing to convert", find: true},
	}
	for _, at := range servedAt {
		for _, c := range cases {
			t.Run(at.api+"/"+at.version+" "+c.name, func(t *testing.T) {
				s := setupStore(t)
				ids := setupPlaces(t, s)
				access := setupAt(s, at.api, at.version)

				var projection *schema.Projection
				if c.find {
					item, err := access.Find(context.Background(), "a", ids["first"], admin, c.params)
					require.NoError(t, err)
					projection = item.Projection
				} else {
					page, err := access.List(context.Background(), "a", admin, c.params)
					require.NoError(t, err)
					projection = page.Projection
				}

				if c.wantSRID == 0 {
					assert.Nil(t, projection)
					return
				}
				require.NotNil(t, projection)
				assert.Equal(t, c.wantSRID, projection.SRID)
			})
		}
	}
}
