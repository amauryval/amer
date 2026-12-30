// What the catalog says of the codes of the server.
export const error = {
    unreachable: 'Le serveur ne répond pas.',
    unavailable: 'Le service ne répond pas pour le moment.',
    internal: 'Le serveur a rencontré une erreur.',
    host_refused: 'L’instance ne répond pas à cette adresse.',
    not_found: 'Le serveur ne connaît pas cette adresse.',
    unknown: 'Une erreur est survenue.',
    unreadable_data: 'Ce fichier ne se lit pas comme un tableau.',
    too_long: 'La lecture a pris trop de temps.',
    refused_rows:
        'Des lignes seraient refusées ({rows}). Laissez-les de côté, ou corrigez le fichier.',
    withCode: '{message} (code\u00a0: {code})',
    invalid: 'La demande a été refusée.',
    unauthenticated: 'Votre session est terminée.',
    forbidden: 'Ce compte n’est pas celui de l’administrateur.',
    origin_refused: 'La demande vient d’un autre site : elle a été refusée.',
    method_not_allowed: 'Le serveur n’accepte pas cette demande.',
    too_large: 'La demande est trop volumineuse.',
    too_many_requests: 'Trop de demandes en peu de temps\u00a0: réessayez dans un instant.',
    disk_full: 'Il ne reste plus assez de place sur le disque du serveur.',
    running: 'Cette tâche tourne déjà.',
    not_running: 'Cette tâche ne tourne pas.',
    pinned: 'Cette archive est épinglée\u00a0: retirez l’épingle d’abord.',
    not_writable: 'Les migrations ne sont pas écrites par cette instance.',
    migrations_refused:
        'Les migrations de l’application refusent cette archive\u00a0: rien n’a été changé.',
    conflict: 'La version en place a changé entre-temps.',
    referenced: 'La table « {table} » y fait encore référence (champ « {field} »).',
    unsupported:
        'Le champ « {field} » ne peut pas changer ainsi : créez-en un nouveau, puis supprimez celui-ci.',
    unknown_srid: 'Le code EPSG {srid} n’est pas connu du serveur.',
    in_use: 'La table « {table} » est nommée par une fonction du programme, référencée par un composant ou remplie par une copie en cours\u00a0: ce changement est refusé.',
    served: 'La table « {table} » est servie par des versions de l’API\u00a0: elle ne peut pas être supprimée.',
    servedField:
        'Le champ « {field} » de la table « {table} » est servi par des versions de l’API\u00a0: il ne peut être ni supprimé, ni changer de type ou de table référencée.',
    component_table: 'La table « {table} » appartient à un composant : lui seul la modifie.'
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
    accept: 'Types de fichiers acceptés : {accept}.',
    noLinks: 'Ce champ ne prend pas les liens.',
    acceptRecords:
        'Aucun enregistrement concerné. | 1 enregistrement contient un fichier que ce champ ne prendrait plus. | {count} enregistrements contiennent un fichier que ce champ ne prendrait plus.',
    shape: 'Attendu\u00a0: une géométrie de forme « {shape} », simple ou multiple.',
    shapeCollection: 'Attendu\u00a0: une collection de géométries (GeometryCollection).',
    mapStyle:
        'Une adresse https complète, avec un nom d’hôte simple, sans espace ni identifiant de connexion.',
    shapeRecords:
        'Aucun enregistrement concerné. | 1 enregistrement contient une autre forme que « {shape} ». | {count} enregistrements contiennent une autre forme que « {shape} ».',
    geometry:
        'La valeur doit être une géométrie GeoJSON\u00a0: deux ou trois nombres par position, des anneaux fermés, pas de collection dans une collection.',
    wkt_syntax: 'Ce WKT ne se lit pas.',
    wkt_measure: 'Les mesures (M) d’un WKT ne sont pas prises.',
    wkt_srid: 'Ce WKT est en EPSG:{given}, le champ en EPSG:{srid}.',
    duplicate: 'En double.',
    noChoice: 'Une liste a au moins un choix.',
    choices: 'Corrigez les choix signalés.',
    unknown: 'N’existe pas, ou n’est pas permis ici.',
    read_only: 'Réservé à Amer.',
    adminRole: 'C’est le rôle de l’administrateur\u00a0: il peut déjà tout faire.',
    target: 'Choisissez la table référencée, ou supprimez cette clé étrangère.',
    publicWhere: 'Le filtre de publication utilise ce champ : changez d’abord le filtre.',
    records:
        'Aucun enregistrement concerné. | 1 enregistrement ne le respecte pas. | {count} enregistrements ne le respectent pas.',
    at: '« {name} » : {message}'
}
