// What the catalog says of the export of a table.
export const dataExport = {
    action: 'Exporter',
    title: 'Exporter la table «\u00a0{name}\u00a0»',
    format: 'Format',
    csv: 'CSV',
    csvUse: 'Pour un tableur, comme Excel ou LibreOffice.',
    geojson: 'GeoJSON',
    geojsonUse: 'Pour une carte ou un logiciel de géographie, comme QGIS.',
    parquet: 'Parquet',
    parquetUse: 'Pour analyser les données\u00a0: les types sont gardés, le fichier est compact.',
    geometry: 'Géométrie du GeoJSON',
    mixedSrid:
        'Les géométries de cette table n’ont pas la même projection\u00a0: toutes sont converties dans celle choisie.',
    notWgs84: 'Certains logiciels attendent un GeoJSON en WGS 84.',
    separator: 'Séparateur',
    comma: 'Virgule',
    semicolon: 'Point-virgule',
    separatorHint:
        'Pour ouvrir le fichier d’un double-clic dans un Excel en français, choisissez le point-virgule\u00a0: les nombres sont alors écrits avec une virgule (2,5).',
    raw: 'Pour un programme',
    rawHint:
        "Sans cette option, un texte qui commence comme une formule (=, +, -, {'@'}) reçoit une apostrophe, pour qu’un tableur n’exécute rien.",
    selectFields: 'Champs à exporter',
    fields: 'Champs\u00a0: {shown} sur {total}',
    searchFields: 'Chercher un champ',
    noField: 'Aucun champ ne correspond à cette recherche.',
    selectAllFields: 'Tout sélectionner',
    deselectAllFields: 'Tout désélectionner',
    records: 'Enregistrements',
    counting: 'Comptage en cours…',
    scope: '{rows} · {fields}',
    selectedFields: 'Aucun champ | {count} champ | {count} champs',
    noCount: 'Nombre indisponible',
    asList: 'Comme la liste, avec ses filtres et son tri',
    all: 'Tous, sans filtre ni tri',
    preparing: 'Préparation…',
    started: 'Export lancé\u00a0: suivez le fichier dans les téléchargements du navigateur.'
}
