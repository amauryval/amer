import type { Release } from './types'

// The releases, the latest first. A change one notices adds its sentence to the first.
export default [
    {
        version: null,
        date: null,
        added: [
            'Project functions can include a searchable description in the administration.',
            'Job history shows the final step, progress and an optional result reported by the project.',
            'Geometry fields hold points, lines, polygons and collections, in the projection of your choice.',
            'The API searches geometries by rectangle and returns them as GeoJSON or WKT.',
            'Records with a geometry are shown on a map, over a background chosen in the settings.',
            'A geometry can be drawn on the map, with snapping and topological editing, measured, and copied as GeoJSON or WKT.',
            'Documentation explains every page, in a panel beside it or on a page of its own.',
            'A CSV or Parquet file can be read as a table, in the administration or through the API.',
            'A data file with geometries is shown whole on a map.',
            'A new table can be made from a CSV or Parquet file.',
            'A new table can also be made from a GeoJSON, GeoPackage, KML or zipped Shapefile file.',
            'The API overview groups versions into cards, with tables shown on demand and a shortcut to each warning.',
            'The maps of a table can be read as vector tiles by anyone allowed to read the table.',
            'A table can be exported as CSV, GeoJSON or Parquet, choosing its fields, the projection of its geometries and whether the filters of the list apply.',
            'The generated TypeScript client reads the rows of a data file and gives the addresses of the tiles.'
        ],
        changed: [
            'The main API permissions can be edited directly in the address list, with pending changes marked on each operation.',
            'API address rows show the HTTP method and path, with labels for special calls such as map tiles.',
            'API addresses are copied one operation at a time.',
            'Polygons and lines keep their kind on a map at every zoom, and neighbours keep their shared border.',
            'A table is renamed, duplicated and deleted from a menu, in the list of tables and in the header of the table.',
            'Icons are coloured by family.',
            'The beacon of the state page turns orange when something needs your attention, and red when the server does not answer.',
            'Geometry fields show a summary, with editable GeoJSON and WKT available on demand.',
            'Table names and primary actions stay readable on narrow screens, and search can open structure and access settings directly.',
            'Export shows its scope beside the download button, and import takes you from a refusal to the field you can correct.'
        ],
        fixed: [
            'A table created under the name of a deleted one no longer takes over its place in the diagram or its column settings.',
            'A renamed table keeps its hidden columns and column widths.',
            'A job started by the application shows on the jobs page within two seconds, without reloading it.',
            'Saving invalid settings focuses the field to correct, and toggling a request limit keeps its previous value in the draft.'
        ]
    },
    {
        version: '0.1.0-beta.2',
        date: '2026-12-29',
        added: [],
        changed: [],
        fixed: []
    },
    {
        version: '0.1.0-beta.1',
        date: '2026-12-29',
        added: [
            'Tables, with their fields, constraints, indexes and foreign keys, are created and changed on a running instance.',
            'A diagram shows the tables and their foreign keys, and lets you create new keys.',
            'Records are created, edited, deleted, sorted and filtered.',
            'Records hold files and links, with images resized on demand.',
            'Each table can be opened to the public and to roles, whose members are managed at the identity provider.',
            'The API reads and writes data, with filters, search, included relations and batches, and is described in OpenAPI with a TypeScript client.',
            'Several APIs, each with its own versions, serve the same tables.',
            'Open pages are told in real time when a table changes.',
            'A Go project can add its own functions, jobs and migrations, shown in the administration.',
            'The database and files are archived automatically, copied encrypted to a storage, and restored from the administration.',
            'The state page tells whether all is well or what needs your attention.'
        ],
        changed: [],
        fixed: []
    }
] as const satisfies readonly Release[]
