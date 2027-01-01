// What the catalog says of a table made of a data file.
export const tableCopy = {
    title: 'Convertir en table',
    name: 'Nom de la table',
    columns: 'Colonnes',
    take: 'Copier la colonne {name}',
    geometryOfFile: 'Projection du fichier\u00a0: {projection}',
    shapeCounted: '{shape}\u00a0: {count}',
    correctColumn: 'Corriger la colonne {name}',
    backToReport: 'Revenir au bilan',
    reportTitle: 'Ce que ferait la copie',
    checking: 'Lecture du fichier en cours…',
    invalid: 'Corrigez les points signalés pour voir ce que ferait la copie.',
    copied: 'Aucune ligne ne serait copiée. | {count} ligne serait copiée. | {count} lignes seraient copiées.',
    refused:
        'Aucune ligne ne serait refusée. | {count} ligne serait refusée. | {count} lignes seraient refusées.',
    reason: '{name}\u00a0: {message}',
    reasonRows: 'Aucune ligne | {count} ligne | {count} lignes',
    example: 'Ligne {row}',
    emptyValue: '(vide)',
    leaveOut: 'Laisser les lignes refusées de côté',
    tooManyRows: 'Le fichier a trop de lignes\u00a0: {max} au plus peuvent être copiées.',
    backToFile: 'Revenir au fichier',
    backToTables: 'Revenir aux tables',
    import: {
        title: 'Importer un fichier',
        kinds: 'CSV, Parquet, GeoJSON, GeoPackage, KML ou Shapefile (.zip)',
        retention:
            'Le fichier sert uniquement à l’import. Une fois détecté sans référence, il est supprimé au bout de {count} jour. | Le fichier sert uniquement à l’import. Une fois détecté sans référence, il est supprimé au bout de {count} jours.',
        alone: 'Le fichier ne sert qu’à l’import\u00a0: aucun enregistrement ne le retient, il est supprimé après le délai défini dans Réglages.',
        wrongKind:
            'Seul un fichier CSV, Parquet, GeoJSON, GeoPackage, KML ou un Shapefile en .zip peut être importé.',
        bareShapefile:
            'Un .shp seul ne suffit pas\u00a0: envoyez le .zip qui le contient avec ses fichiers compagnons (.dbf, .shx, .prj).'
    },
    layers: {
        choose: 'Choisissez une couche',
        chosen: 'Couche\u00a0: {name}',
        geometry: 'Avec géométries, {projection}',
        noGeometry: 'Sans géométrie',
        noProjection: 'sans code EPSG',
        unknown: 'Ce fichier n’a pas de couche «\u00a0{name}\u00a0».',
        emptyTitle: 'Aucune couche',
        emptyMessage: 'Ce fichier ne contient aucune couche à copier.',
        another: 'Importer une autre couche',
        kml: 'D’un KML, seuls le nom, la description et la géométrie sont repris.',
        geoJsonTooLarge:
            'Un GeoJSON de plus de {size} ne peut pas être importé\u00a0: convertissez-le en GeoPackage.',
        failure: {
            format: 'Ce fichier n’est pas reconnu, ou il renvoie vers d’autres fichiers\u00a0: il ne peut pas être importé.',
            content:
                'Ce fichier ne se lit pas\u00a0: il est abîmé ou incomplet, un de ses nombres est trop grand, ou deux de ses champs ne diffèrent que par les majuscules.'
        }
    },
    create: 'Créer la table',
    starting: 'Préparation de la copie…',
    running: 'Copie en cours',
    into: 'Table\u00a0:',
    other: 'Une copie est en cours. Une seule peut avoir lieu à la fois.',
    mayLeave: 'Vous pouvez quitter cette page\u00a0: la copie continue, et les tâches la montrent.',
    seeJobs: 'Voir les tâches',
    asked: 'La copie est demandée…',
    doneTitle: 'Table créée',
    made: 'Aucun enregistrement créé. | {count} enregistrement créé. | {count} enregistrements créés.',
    leftOut: 'Aucune ligne écartée. | {count} ligne écartée. | {count} lignes écartées.',
    nobody: 'Personne ne la lit encore\u00a0: son API est désactivée, seul l’administrateur la voit.',
    open: 'Ouvrir la table',
    failed: 'La copie a échoué\u00a0: sa table a été retirée.',
    canceled: 'La copie a été arrêtée\u00a0: sa table a été retirée.',
    interrupted: 'La copie a été interrompue\u00a0: sa table est retirée.',
    again: 'Revenir aux réglages'
}
