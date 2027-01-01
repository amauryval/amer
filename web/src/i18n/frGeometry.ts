// The shapes and the projections of the geometries.
export const geometry = {
    kind: 'Géométrie\u00a0: {shape}',
    shape: {
        point: 'Point',
        linestring: 'Ligne',
        polygon: 'Polygone',
        geometrycollection: 'Collection'
    },
    shapeTaking: '{shape} ({types})',
    mixed: 'Mêle points, lignes et polygones.',
    projection: {
        epsg4326: 'WGS 84',
        epsg3857: 'Web Mercator',
        epsg2154: 'Lambert-93',
        cc: 'CC{zone}',
        epsg2972: 'Guyane (UTM 22N)',
        epsg2975: 'La Réunion (UTM 40S)',
        epsg4471: 'Mayotte (UTM 38S)',
        epsg5490: 'Antilles (UTM 20N)',
        utmNorth: 'WGS 84, UTM {zone} nord',
        utmSouth: 'WGS 84, UTM {zone} sud',
        other: 'Autre code',
        coded: '{name} (EPSG:{code})',
        bare: 'EPSG:{code}'
    },
    code: 'Code EPSG',
    empty: 'Aucune géométrie',
    unreadable: 'Géométrie à vérifier',
    rawText: 'Coordonnées',
    vertexCount: 'Aucun sommet | {count} sommet | {count} sommets',
    types: {
        Point: 'Point',
        MultiPoint: 'Multipoint',
        LineString: 'Ligne',
        MultiLineString: 'Multiligne',
        Polygon: 'Polygone',
        MultiPolygon: 'Multipolygone',
        GeometryCollection: 'Collection'
    },
    placeholder: 'GeoJSON ou WKT',
    copy: 'Copier la géométrie',
    copyGeoJson: 'Copier en GeoJSON',
    copyWkt: 'Copier en WKT',
    utmHint: 'Zones UTM\u00a0: 32601 à 32660 au nord, 32701 à 32760 au sud.',
    notConverted: 'Les coordonnées ne sont pas converties\u00a0: seule leur déclaration change.',
    expected:
        'GeoJSON attendu\u00a0: {single}, ou «\u00a0{multiple}\u00a0» pour plusieurs. Coordonnées en EPSG:{srid}, x avant y, puis une altitude facultative. Le WKT est pris aussi.',
    expectedAlone:
        'GeoJSON attendu\u00a0: {single}. Coordonnées en EPSG:{srid}, x avant y, puis une altitude facultative. Le WKT est pris aussi.'
}
