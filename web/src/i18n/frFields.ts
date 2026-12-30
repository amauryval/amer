// The types and the settings of a field.
export const fieldType = {
    text: 'Texte',
    choices: 'Liste de choix',
    integer: 'Nombre entier',
    decimal: 'Nombre à virgule',
    boolean: 'Oui ou non',
    date: 'Date',
    instant: 'Date et heure',
    json: 'Donnée structurée (JSON)',
    geometry: 'Géométrie',
    relation: 'Clé étrangère (N\u00a0→\u00a01)',
    relations: 'Clés étrangères (N\u00a0→\u00a0N)',
    file: 'Fichier',
    files: 'Fichiers',
    other: 'Type non géré'
}

export const fieldProp = {
    name: 'Nom du champ',
    type: 'Type',
    required: 'Obligatoire',
    unique: 'Unique',
    default: 'Valeur par défaut',
    noDefault: 'Aucune',
    emptyText: 'Texte vide',
    someValue: 'Une valeur',
    defaultTyped: 'Valeur par défaut saisie',
    textBounds: 'Format et longueur',
    pattern: 'Format (expression régulière)',
    min: 'Minimum',
    max: 'Maximum',
    minLength: 'Longueur minimale',
    maxLength: 'Longueur maximale',
    values: 'Valeurs autorisées',
    table: 'Table référencée',
    onDelete: 'À la suppression (ON DELETE)',
    accept: 'Ce champ accepte',
    shape: 'Forme',
    srid: 'Projection'
}
