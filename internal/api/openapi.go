package api

import (
	"encoding/json"
	"net/http"

	"github.com/amauryval/amer/internal/gen"
)

// openAPI serves the description of the tables switched on, made from the schema in place.
//
//	@Summary	The OpenAPI description of the tables switched on and of the public functions
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	object	"OpenAPI 3.1"
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/openapi.json [get]
func (s *server) openAPI(w http.ResponseWriter, r *http.Request) {
	current, version := s.schema.Current()
	described, err := gen.OpenAPI(current, s.base, version, s.addresses())
	s.answerDescription(w, r, described, err)
}

func (s *server) answerDescription(w http.ResponseWriter, r *http.Request, described []byte, err error) {
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, json.RawMessage(described))
}
