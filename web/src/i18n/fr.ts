export const fr = {
    app: {
        name: 'Amer',
        mark: 'A',
        pageTitle: '{page} · Amer'
    },
    shell: {
        navigation: 'Navigation principale',
        openMenu: 'Ouvrir le menu',
        reducePanel: 'Réduire le panneau',
        widenPanel: 'Agrandir le panneau',
        version: 'Version',
        versionDetails: 'Commit {commit} du {date}',
        versionWithDetails: '{version} · {details}'
    },
    theme: {
        title: 'Thème',
        light: 'Clair',
        dark: 'Sombre',
        system: 'Système'
    },
    error: {
        unreachable: 'Le serveur ne répond pas.',
        unavailable: 'Le serveur est en train de s’arrêter.',
        internal: 'Le serveur a rencontré une erreur.',
        host_refused: 'L’instance ne répond pas à cette adresse.',
        not_found: 'Le serveur ne connaît pas cette adresse.',
        unknown: 'Une erreur est survenue.'
    },
    state: {
        title: 'État',
        loading: 'Chargement…',
        retry: 'Réessayer',
        stale: 'Le serveur ne répond plus. Dernières valeurs\u00a0: {time}'
    },
    version: {
        title: 'Version',
        amer: 'Amer',
        commit: 'Commit',
        date: 'Date du commit',
        sqlite: 'SQLite'
    },
    storage: {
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
    },
    migrations: {
        title: 'Migrations',
        schemaVersion: 'Version du schéma\u00a0: {version}',
        component: 'Composant',
        project: 'Projet',
        number: 'Numéro',
        name: 'Titre',
        appliedAt: 'Appliquée le',
        emptyTitle: 'Aucune migration appliquée',
        emptyMessage:
            'Placez un fichier tel que 0001_titre.sql dans le répertoire «\u00a0migrations\u00a0».'
    },
    units: {
        kilobytes: '{value}\u00a0Ko',
        megabytes: '{value}\u00a0Mo',
        gigabytes: '{value}\u00a0Go',
        milliseconds: '{value}\u00a0ms'
    },
    notFound: {
        title: 'Page introuvable',
        hint: 'Cette adresse ne correspond à aucune page.',
        back: 'Revenir à l’état de l’instance'
    }
}
