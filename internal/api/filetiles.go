package api

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/tiles"
)

const (
	fileExtentPattern = "/api/files/{id}/tiles/{column}"
	fileTilePattern   = fileExtentPattern + "/{z}/{x}/{y}"
)

// FileMaps reads one row of a data file, and what the tiles of a geometry column are made of.
type FileMaps interface {
	Row(ctx context.Context, src datafile.Source, rank int64) (map[string]any, error)
	Tiled(ctx context.Context, src datafile.Source, column string, params url.Values) (datafile.Tiled, error)
}

// FileTurns makes the readings a description of tiles takes wait their turn, with the tiles.
type FileTurns interface {
	Turn(ctx context.Context, caller string) (release func(), err error)
}

// fileRow serves one row of a data file.
//
//	@Summary	One row of a data file, by its rank from 1 in the order of the file
//	@Tags		amer
//	@Param		id	path	string	true	"File id"
//	@Param		row	path	int		true	"Rank of the row, from 1"
//	@Param		as	query	string	false	"Answer as to visitor, user or admin"
//	@Produce	json
//	@Success	200	{object}	map[string]interface{}
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	422	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@Failure	507	{object}	Problem
//	@x-access	"rules"
//	@Router		/files/{id}/rows/{row} [get]
func (s *server) fileRow(w http.ResponseWriter, r *http.Request) {
	src, params, err := s.fileRequest(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var p problems
	p.unknownParams(params)
	if err := p.err(); err != nil {
		s.fail(w, r, err)
		return
	}
	rank, err := strconv.ParseInt(r.PathValue("row"), 10, 64)
	if err != nil {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	row, err := reading(r, s, func(ctx context.Context) (map[string]any, error) {
		return s.fileMaps.Row(ctx, src, rank)
	})
	if err != nil {
		s.fail(w, r, s.contentGone(r, src, err))
		return
	}
	s.writeJSON(w, r, http.StatusOK, row)
}

// fileRequest finds the file of the request as who may open it, and gives the parameters but as.
func (s *server) fileRequest(r *http.Request) (datafile.Source, url.Values, error) {
	var p problems
	params, who, err := p.dataRequest(r)
	if err != nil {
		return datafile.Source{}, nil, err
	}
	src, err := s.dataSource(r, who)
	return src, withoutAs(params), err
}

// fileTiled reads what the request asks of the geometry column it names.
func (s *server) fileTiled(r *http.Request, src datafile.Source, params url.Values) (datafile.Tiled, error) {
	tiled, err := s.fileMaps.Tiled(r.Context(), src, r.PathValue("column"), params)
	if err == nil {
		err = refuseTaken(tiled.Properties, tiles.RankProperty, tiles.GeometryProperty)
	}
	return tiled, s.contentGone(r, src, err)
}

// readFileTile serves one vector tile of a geometry column of a data file.
//
//	@Summary		A vector tile of a geometry column of a data file
//	@Description	As the tiles of a table, its objects having row, the rank of their row in the file, and the columns
//	@Description	asked. It takes the filters of the rows of the file, and has the limit of the tiles.
//	@Tags			amer
//	@Produce		application/vnd.mapbox-vector-tile
//	@Param			id				path		string	true	"File id"
//	@Param			column			path		string	true	"geometry column"
//	@Param			z				path		int		true	"zoom, 0 to 22"
//	@Param			x				path		int		true	"column"
//	@Param			y				path		int		true	"row, from the north"
//	@Param			fields			query		string	false	"columns the objects carry, separated by commas"
//	@Param			as				query		string	false	"Answer as to visitor, user or admin"
//	@Param			If-None-Match	header		string	false	"the ETag of the tile held"
//	@Success		200				{file}		file
//	@Success		204				"nothing in the tile"
//	@Success		304				"the tile held has not changed"
//	@Failure		400				{object}	Problem
//	@Failure		401				{object}	Problem
//	@Failure		403				{object}	Problem
//	@Failure		404				{object}	Problem
//	@Failure		405				{object}	Problem
//	@Failure		422				{object}	Problem
//	@Failure		429				{object}	Problem
//	@Failure		500				{object}	Problem
//	@Failure		503				{object}	Problem
//	@Failure		507				{object}	Problem
//	@x-access		"rules"
//	@Router			/files/{id}/tiles/{column}/{z}/{x}/{y} [get]
func (s *server) readFileTile(w http.ResponseWriter, r *http.Request) {
	content, err := s.fileTile(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeTile(w, r, content)
}

func (s *server) fileTile(r *http.Request) ([]byte, error) {
	tile, found := tiles.ParseTile(r.PathValue("z"), r.PathValue("x"), r.PathValue("y"))
	if !found {
		return nil, store.ErrNotFound
	}
	src, params, err := s.fileRequest(r)
	if err != nil {
		return nil, err
	}
	tiled, err := s.fileTiled(r, src, params)
	if err != nil {
		return nil, err
	}
	// No table bears a name holding a space, and a content never changes: what is kept is never stale.
	content, err := s.tiles.Make(r.Context(), tiles.Layer{Table: "file " + tiled.Content, Name: tiled.Column,
		SRID: tiled.SRID, Properties: tiled.Properties, Key: tiled.Key, Caller: s.asker(r),
		Direct: &tiles.Direct{Lend: tiled.Lend, Select: tiled.Select}}, tile)
	return content, s.contentGone(r, src, err)
}

// readFileTileSet describes the tiles of a geometry column of a data file.
//
//	@Summary		The tiles of a geometry column of a data file
//	@Description	A TileJSON 3.0, as that of the tiles of a table, under the filters of the rows of the file.
//	@Tags			amer
//	@Produce		json
//	@Param			id		path		string	true	"File id"
//	@Param			column	path		string	true	"geometry column"
//	@Param			fields	query		string	false	"columns the objects carry, separated by commas"
//	@Param			as		query		string	false	"Answer as to visitor, user or admin"
//	@Success		200		{object}	TileSet
//	@Failure		400		{object}	Problem
//	@Failure		401		{object}	Problem
//	@Failure		403		{object}	Problem
//	@Failure		404		{object}	Problem
//	@Failure		405		{object}	Problem
//	@Failure		422		{object}	Problem
//	@Failure		429		{object}	Problem
//	@Failure		500		{object}	Problem
//	@Failure		503		{object}	Problem
//	@Failure		507		{object}	Problem
//	@x-access		"rules"
//	@Router			/files/{id}/tiles/{column} [get]
func (s *server) readFileTileSet(w http.ResponseWriter, r *http.Request) {
	set, err := s.fileTileSet(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, set)
}

func (s *server) fileTileSet(r *http.Request) (TileSet, error) {
	src, params, err := s.fileRequest(r)
	if err != nil {
		return TileSet{}, err
	}
	tiled, err := s.fileTiled(r, src, params)
	if err != nil {
		return TileSet{}, err
	}
	asked, err := queryParams(r)
	if err != nil {
		return TileSet{}, err
	}
	path := "/files/" + url.PathEscape(r.PathValue("id")) + "/tiles/" + url.PathEscape(r.PathValue("column"))
	set := s.describedTiles(r, asked, path, tiled.Column, tiled.Properties)
	if _, shared := r.Context().Value(sharedFileKey{}).(string); shared {
		address := originOf(s.origin, r) + strings.TrimSuffix(r.URL.EscapedPath(), "/") + "/{z}/{x}/{y}"
		if query := asked.Encode(); query != "" {
			address += "?" + query
		}
		set.Tiles[0] = address
	}
	release, err := s.fileTurns.Turn(r.Context(), s.asker(r))
	if err != nil {
		return TileSet{}, err
	}
	defer release()
	set.Count, set.Bounds, err = s.where(r, tiled.SRID, tiled.Extent)
	return set, s.contentGone(r, src, err)
}
