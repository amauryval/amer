// Foreign keys and lists of choices.
export const links = {
    title: 'Clés étrangères',
    none: 'Aucune clé étrangère.',
    add: 'Ajouter une clé étrangère',
    remove: 'Supprimer la clé étrangère',
    kind: 'Clé étrangère',
    details: 'Réglages de la clé',
    holder: 'Dans {table}',
    holderUnnamed: 'Dans cette table',
    field: 'Champ',
    newField: 'Nouveau champ',
    unnamed: 'champ sans nom',
    pointsTo: 'Pointe vers',
    target: 'Table référencée',
    targetShort: 'Table',
    choose: 'Choisir une table…',
    itself: '{name} (cette table)',
    itselfUnnamed: 'Cette table',
    primaryKey: 'clé primaire',
    to: '→ {to}.id',
    toChoose: '→ table à choisir',
    count: 'Chaque enregistrement de {table} est lié à',
    countUnnamed: 'Chaque enregistrement de cette table est lié à',
    countOne: 'un seul enregistrement de {to} (N\u00a0→\u00a01)',
    countOneOther: 'un seul enregistrement de l’autre table (N\u00a0→\u00a01)',
    countMany: 'plusieurs enregistrements de {to} (N\u00a0→\u00a0N)',
    countManyOther: 'plusieurs enregistrements de l’autre table (N\u00a0→\u00a0N)',
    notMany: 'Un champ existant ne peut pas devenir une clé N\u00a0→\u00a0N.',
    one: 'N\u00a0→\u00a01',
    manyShort: 'N\u00a0→\u00a0N',
    reference: '{from}.{field} → {to}.id',
    onDelete: 'Quand un enregistrement de {to} est supprimé (ON DELETE)',
    onDeleteOther: 'Quand un enregistrement de l’autre table est supprimé (ON DELETE)',
    refuse: 'Refuser (RESTRICT)',
    empty: 'Vider la clé (SET NULL)',
    cascade: 'Supprimer aussi (CASCADE)',
    refuseMeaning:
        'La suppression est refusée tant qu’un enregistrement de {table} pointe vers lui.',
    refuseMeaningUnnamed:
        'La suppression est refusée tant qu’un enregistrement de cette table pointe vers lui.',
    emptyMeaning: 'Les enregistrements de {table} qui pointaient vers lui gardent une clé vide.',
    emptyMeaningUnnamed:
        'Les enregistrements de cette table qui pointaient vers lui gardent une clé vide.',
    cascadeMeaning: 'Les enregistrements de {table} qui pointent vers lui sont supprimés aussi.',
    cascadeMeaningUnnamed:
        'Les enregistrements de cette table qui pointent vers lui sont supprimés aussi.',
    required: 'Obligatoire (NOT NULL)',
    unique: 'Unique (1\u00a0→\u00a01)',
    notRequiredYet:
        'Une nouvelle clé d’une table existante ne peut pas être obligatoire tout de suite\u00a0: enregistrez-la, remplissez-la, puis rendez-la obligatoire.',
    notRequired: 'Une clé vidée à la suppression ne peut pas être obligatoire.',
    notEmptied: 'Une clé obligatoire ne peut pas être vidée.',
    lost: 'Les valeurs de «\u00a0{name}\u00a0» qui ne sont l’id d’aucun enregistrement de «\u00a0{to}\u00a0» seront vidées\u00a0; leur nombre s’affiche avant d’enregistrer.',
    makePlain: 'En faire un champ simple',
    manyNotPlain:
        'Une clé N\u00a0→\u00a0N ne devient pas un champ simple\u00a0: passez-la d’abord en N\u00a0→\u00a01 et enregistrez.',
    savedDefault: 'Valeur par défaut\u00a0:',
    removeDefault: 'Retirer la valeur par défaut',
    from: 'Référencée par'
}

export const choices = {
    title: 'Choix',
    line: 'Choix {position}',
    add: 'Ajouter un choix',
    up: 'Monter le choix {position}',
    down: 'Descendre le choix {position}',
    remove: 'Retirer le choix {position}',
    empty: 'Choix vide.',
    twice: 'Ce choix est déjà dans la liste.'
}
