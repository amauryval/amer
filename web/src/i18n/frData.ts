// What the catalog says of a data file read as a table.
export const data = {
    title: 'Fichier de données',
    view: 'Voir les données',
    rows: 'Aucune ligne | {count} ligne | {count} lignes',
    readOnly: 'Lecture seule\u00a0: pour changer les données, remplacez le fichier.',
    reading:
        'Lecture du fichier… La première lecture d’un gros CSV peut demander plusieurs secondes.',
    refresh: 'Relire le fichier',
    emptyTitle: 'Aucune ligne',
    emptyMessage: 'Ce fichier ne contient aucune ligne.',
    unnamed: '(sans nom)',
    changeType: 'Changer le type de la colonne {name}',
    typeTitle: 'Type de la colonne {name}',
    found: 'Type trouvé dans le fichier\u00a0: {type}',
    current: 'Type actuel\u00a0: {type}',
    newType: 'Nouveau type',
    corrected: 'corrigé',
    correctedFrom: 'Type corrigé. Type trouvé\u00a0: {type}',
    checking: 'Vérification des valeurs…',
    lost: 'Aucune valeur ne sera vidée. | {count} valeur ne va pas avec ce type et sera vide. | {count} valeurs ne vont pas avec ce type et seront vides.',
    reset: 'Revenir au type trouvé',
    saved: 'Type de la colonne enregistré.',
    failure: {
        format: 'Ce fichier n’est pas d’un genre qui se lit comme un tableau.',
        content:
            'Ce fichier ne se lit pas\u00a0: il est abîmé. Un CSV doit être en UTF-8 ou en Windows-1252.',
        tooLong:
            'La lecture a pris trop de temps. Ajoutez un filtre, ou remplacez le fichier par un Parquet.',
        unavailable: 'La lecture de ce fichier n’est pas disponible pour le moment.'
    },
    map: {
        count: 'Aucune ligne avec une géométrie | {count} ligne avec une géométrie | {count} lignes avec une géométrie',
        none: 'Aucune ligne n’a de géométrie.',
        noSrid: 'Ces géométries n’ont pas de code EPSG\u00a0: la carte ne sait pas où les placer.',
        unknownSrid: 'La projection EPSG:{srid} n’est pas connue\u00a0: pas de carte.',
        unavailable:
            'La carte ne peut pas être dressée pour le moment\u00a0; la liste des lignes fonctionne.',
        unsupported:
            'Ce navigateur ne peut pas dessiner la carte (WebGL\u00a02 absent). La liste des lignes fonctionne.',
        clicked: 'Lignes cliquées',
        row: 'Ligne {rank} du fichier',
        here: 'Ligne au même endroit',
        previous: 'Ligne cliquée précédente',
        next: 'Ligne cliquée suivante'
    }
}
