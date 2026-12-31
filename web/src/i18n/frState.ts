// What the catalog says of the state of the instance.
export const version = {
    title: 'Version',
    amer: 'Amer',
    commit: 'Commit',
    date: 'Date du commit',
    sqlite: 'SQLite'
}

export const storage = {
    title: 'Stockage',
    database: 'Taille de la base',
    wal: 'Taille du journal',
    walHint: 'Les écritures pas encore reportées dans la base.',
    writes: 'Écritures',
    writesHint: 'Depuis le démarrage.',
    groupSize: 'Écritures par validation',
    groupSizeHint: 'En moyenne.',
    median: 'Latence médiane',
    medianHint: 'La moitié des validations sont plus rapides.',
    p99: 'Latence, 99ᵉ centile',
    p99Hint: '99 validations sur 100 sont plus rapides.'
}

export const realtime = {
    title: 'Temps réel',
    connections: 'Connexions ouvertes'
}

export const diagnostics = {
    title: 'Informations',
    schemaVersion: 'Version du schéma',
    maxFileSize: 'Taille maximale d’un fichier'
}
