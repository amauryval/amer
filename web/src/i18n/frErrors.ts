// What the catalog says of the codes of the server.
export const error = {
    unreachable: 'Le serveur ne répond pas.',
    unavailable: 'Le service ne répond pas pour le moment.',
    internal: 'Le serveur a rencontré une erreur.',
    host_refused: 'L’instance ne répond pas à cette adresse.',
    not_found: 'Le serveur ne connaît pas cette adresse.',
    unknown: 'Une erreur est survenue.',
    withCode: '{message} (code\u00a0: {code})',
    invalid: 'La demande a été refusée.',
    unauthenticated: 'Votre session est terminée.',
    forbidden: 'Ce compte n’est pas celui de l’administrateur.',
    origin_refused: 'La demande vient d’un autre site : elle a été refusée.',
    method_not_allowed: 'Le serveur n’accepte pas cette demande.',
    too_large: 'La demande est trop volumineuse.',
    conflict: 'La version en place a changé entre-temps.',
    referenced: 'La table « {table} » y fait encore référence (champ « {field} »).',
    schema_read_only: 'Le schéma est en lecture seule ici.',
    by_hand: 'Ce changement de la table « {table} » demande une migration écrite à la main.',
    by_hand_field: 'Ce changement du champ « {field} » demande une migration écrite à la main.',
    in_use: 'Le programme utilise la table « {table} » : elle ne peut pas être supprimée.',
    component_table:
        'La table « {table} » appartient à un composant : seules ses migrations la modifient.',
    migrations_changed:
        'Le répertoire des migrations ne correspond plus à la base : voir le fichier « {file} ».'
}

export const problem = {
    required: 'Obligatoire.',
    type: 'Ce n’est pas une valeur du type « {type} ».',
    name: 'Des lettres minuscules sans accent, des chiffres et «\u00a0_\u00a0», en commençant par une lettre.',
    pattern: 'Ne respecte pas le format attendu : {pattern}',
    min: 'Au minimum {min}.',
    max: 'Au maximum {max}.',
    values: 'Valeurs possibles : {values}.',
    unique: 'Déjà pris : deux fois la même valeur n’est pas permise.',
    unknown_record: 'Aucun enregistrement de la table « {table} » ne correspond.',
    duplicate: 'En double.',
    unknown: 'N’existe pas, ou n’est pas permis ici.',
    read_only: 'Réservé à Amer.',
    target: 'Choisissez la table référencée, ou supprimez cette clé étrangère.',
    publicWhere: 'Le filtre de publication utilise ce champ : changez d’abord le filtre.',
    records:
        'Aucun enregistrement concerné. | 1 enregistrement ne le respecte pas. | {count} enregistrements ne le respectent pas.',
    at: '« {name} » : {message}'
}
