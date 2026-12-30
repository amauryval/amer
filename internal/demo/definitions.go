package demo

import (
	"slices"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/schema"
)

const (
	authors   = "auteurs"
	genres    = "genres"
	libraries = "bibliotheques"
	books     = "livres"
	readers   = "lecteurs"
	loans     = "emprunts"
	datasets  = "jeux_de_donnees"
	proposals = "suggestions"
	stocktake = "inventaires"
	roleName  = "bibliothecaire"

	statusReturned = "rendu"
	statusOpen     = "en cours"
	statusLate     = "en retard"
)

type table struct {
	name       string
	definition schema.Definition
}

func conditions() []string {
	return []string{"neuf", "bon", "usé"}
}

// definitions are the tables, each after those it references.
func definitions() []table {
	return []table{
		{genres, genresDefinition()},
		{authors, authorsDefinition()},
		{libraries, librariesDefinition()},
		{books, booksDefinition()},
		{readers, readersDefinition()},
		{loans, loansDefinition()},
		{datasets, datasetsDefinition()},
		{proposals, proposalsDefinition()},
		{stocktake, stocktakeDefinition()},
	}
}

func field(name string, kind schema.Type) schema.FieldDefinition {
	return schema.FieldDefinition{Name: name, Type: kind}
}

func required(name string, kind schema.Type) schema.FieldDefinition {
	return schema.FieldDefinition{Name: name, Type: kind, Required: true}
}

func choice(name string, values []string) schema.FieldDefinition {
	f := field(name, schema.Text)
	for _, value := range values {
		f.Values = append(f.Values, value)
	}
	return f
}

func relation(name, target string, onDelete schema.OnDelete) schema.FieldDefinition {
	return schema.FieldDefinition{Name: name, Type: schema.Relation, Table: target, OnDelete: onDelete}
}

func requiredRelation(name, target string, onDelete schema.OnDelete) schema.FieldDefinition {
	f := relation(name, target, onDelete)
	f.Required = true
	return f
}

// geometry is a field holding that shape in longitude and latitude.
func geometry(name string, shape schema.Shape) schema.FieldDefinition {
	f := field(name, schema.Geometry)
	f.Shape, f.SRID = shape, new(4326.0)
	return f
}

// open serves every field of the definition to visitors, but for those left out.
func open(definition schema.Definition, where map[string]any, leftOut ...string) *schema.PublicDefinition {
	public := &schema.PublicDefinition{Where: where}
	for _, f := range definition.Fields {
		if !slices.Contains(leftOut, f.Name) {
			public.Fields = append(public.Fields, f.Name)
		}
	}
	return public
}

func genresDefinition() schema.Definition {
	name := required("nom", schema.Text)
	name.Unique = true
	definition := schema.Definition{API: true, Fields: []schema.FieldDefinition{name, choice("couleur", colourNames())}}
	definition.Public = open(definition, nil)
	return definition
}

func authorsDefinition() schema.Definition {
	definition := schema.Definition{
		API: true,
		Fields: []schema.FieldDefinition{
			required("nom", schema.Text), field("prenom", schema.Text), field("pays", schema.Text),
			field("naissance", schema.Date), field("biographie", schema.Text),
		},
		Indexes: []schema.IndexDefinition{{Fields: []string{"nom", "prenom"}}},
	}
	definition.Public = open(definition, nil)
	return definition
}

func librariesDefinition() schema.Definition {
	name := required("nom", schema.Text)
	name.Unique = true
	location := geometry("emplacement", schema.PointShape)
	location.Required = true
	definition := schema.Definition{
		API: true,
		Fields: []schema.FieldDefinition{
			name, location, geometry("secteur", schema.PolygonShape), geometry("tournee", schema.LineStringShape),
			geometry("plan", schema.CollectionShape),
		},
	}
	definition.Public = open(definition, nil)
	return definition
}

func datasetsDefinition() schema.Definition {
	name := required("nom", schema.Text)
	name.Unique = true
	file := required("fichier", schema.File)
	file.Accept = []string{files.TypeCSV, files.TypeParquet}
	definition := schema.Definition{
		API: true, Fields: []schema.FieldDefinition{name, field("description", schema.Text), file},
	}
	definition.Public = open(definition, nil)
	return definition
}

// proposalsDefinition is served and nobody may read it.
func proposalsDefinition() schema.Definition {
	return schema.Definition{
		API: true,
		Fields: []schema.FieldDefinition{
			required("titre", schema.Text), field("auteur", schema.Text), field("motif", schema.Text),
		},
	}
}

// stocktakeDefinition is served nowhere.
func stocktakeDefinition() schema.Definition {
	return schema.Definition{
		Fields: []schema.FieldDefinition{
			requiredRelation("bibliotheque", libraries, schema.Cascade), required("fait_le", schema.Date),
			field("remarque", schema.Text),
		},
	}
}

func booksDefinition() schema.Definition {
	isbn := field("isbn", schema.Text)
	isbn.Unique, isbn.Pattern = true, "97[89][0-9]{10}"
	pages := field("pages", schema.Integer)
	pages.Min, pages.Max = new(1.0), new(5000.0)
	price := field("prix", schema.Decimal)
	price.Min = new(0.0)
	cover := field("couverture", schema.File)
	cover.Accept = []string{"image/*"}
	documents := field("documents", schema.Files)
	documents.Accept = []string{"text/plain", "application/pdf"}
	definition := schema.Definition{
		API: true, Realtime: true,
		Fields: []schema.FieldDefinition{
			required("titre", schema.Text), requiredRelation("auteur", authors, schema.Refuse),
			{Name: "genres", Type: schema.Relations, Table: genres},
			relation("bibliotheque", libraries, schema.Empty),
			isbn, pages, price, field("parution", schema.Date), choice("etat", conditions()), cover, documents,
			field("resume", schema.Text), field("visible", schema.Boolean), field("note_interne", schema.Text),
		},
		Indexes: []schema.IndexDefinition{{Fields: []string{"titre"}}, {Fields: []string{"auteur"}}},
		Roles:   map[string]schema.Right{roleName: schema.RightWrite},
	}
	definition.Public = open(definition, map[string]any{"visible": true}, "note_interne")
	return definition
}

func readersDefinition() schema.Definition {
	email := required("email", schema.Text)
	email.Unique = true
	return schema.Definition{
		API: true,
		Fields: []schema.FieldDefinition{
			field("nom", schema.Text), field("prenom", schema.Text), email, field("inscription", schema.Date),
			field("actif", schema.Boolean), relation("genre_prefere", genres, schema.Empty),
		},
		Roles: map[string]schema.Right{roleName: schema.RightRead},
	}
}

func loansDefinition() schema.Definition {
	return schema.Definition{
		API: true, Realtime: true,
		Fields: []schema.FieldDefinition{
			requiredRelation("livre", books, schema.Cascade), requiredRelation("lecteur", readers, schema.Cascade),
			required("emprunte_le", schema.Date), required("a_rendre_le", schema.Date), field("rendu_le", schema.Date),
			choice("statut", []string{statusOpen, statusReturned, statusLate}),
		},
		Indexes: []schema.IndexDefinition{{Fields: []string{"statut", "a_rendre_le"}}, {Fields: []string{"livre"}}},
		Roles:   map[string]schema.Right{roleName: schema.RightWrite},
	}
}
