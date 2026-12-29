package api

import (
	"context"
	"maps"
	"net/http"
	"slices"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	keyCards      = "cards"
	keyX          = "x"
	keyY          = "y"
	maxCoordinate = 100_000
)

// Diagram keeps the place of the tables in the diagram of the administration.
type Diagram interface {
	ReadDiagram(ctx context.Context) (map[string]store.Place, error)
	WriteDiagram(ctx context.Context, places map[string]store.Place) (map[string]store.Place, error)
}

// DiagramCards is the place of the cards of the diagram, by table.
type DiagramCards struct {
	Cards map[string]store.Place `json:"cards"`
}

func (s *server) diagramRoutes() []Route {
	path := "/api/diagram"
	return []Route{
		{Method: http.MethodGet, Pattern: path, Access: AccessAdmin, handle: s.readDiagram},
		{Method: http.MethodPut, Pattern: path, Access: AccessAdmin, handle: s.writeDiagram},
	}
}

// readDiagram serves the place of the tables in the diagram.
//
//	@Summary	The place of the tables in the diagram
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	DiagramCards
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/diagram [get]
func (s *server) readDiagram(w http.ResponseWriter, r *http.Request) {
	cards, err := s.diagram.ReadDiagram(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, DiagramCards{Cards: cards})
}

// writeDiagram replaces the place of every table of the diagram.
//
//	@Summary	Replace the place of the tables in the diagram
//	@Tags		amer
//	@Param		body	body	DiagramCards	true	"The place of the cards, none to leave them to the administration"
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	DiagramCards
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/diagram [put]
func (s *server) writeDiagram(w http.ResponseWriter, r *http.Request) {
	places, err := diagramBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	cards, err := s.diagram.WriteDiagram(r.Context(), places)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, DiagramCards{Cards: cards})
}

// diagramBody reads the cards of a body, and notes all that is wrong with them.
func diagramBody(r *http.Request) (map[string]store.Place, error) {
	body, err := writtenBody(r)
	if err != nil {
		return nil, err
	}
	var p problems
	p.unknownKeys("", body, keyCards)
	cards := p.object(keyCards, body, keyCards)
	places := make(map[string]store.Place, len(cards))
	for _, name := range slices.Sorted(maps.Keys(cards)) {
		path := keyCards + "." + name
		card := p.object(path, cards, name)
		if card == nil {
			continue
		}
		p.unknownKeys(path+".", card, keyX, keyY)
		places[name] = store.Place{X: p.coordinate(path, card, keyX), Y: p.coordinate(path, card, keyY)}
	}
	return places, p.err()
}

// object reads a key that is an object, nil when, noted, it is not.
func (p *problems) object(path string, values map[string]any, key string) map[string]any {
	given, present := values[key]
	if !present {
		p.Add(path, schema.CodeRequired, nil)
		return nil
	}
	object, ok := given.(map[string]any)
	if !ok {
		p.wrongType(path, "object")
	}
	return object
}

func (p *problems) unknownKeys(prefix string, values map[string]any, known ...string) {
	for _, key := range slices.Sorted(maps.Keys(values)) {
		if !slices.Contains(known, key) {
			p.Unknown(prefix + key)
		}
	}
}

func (p *problems) coordinate(path string, card map[string]any, key string) int {
	path += "." + key
	given, present := card[key]
	number := p.wholeNumber(path, given, present, 0)
	if number > maxCoordinate {
		p.Add(path, schema.CodeMax, map[string]any{keyMax: maxCoordinate})
	}
	return int(number)
}
