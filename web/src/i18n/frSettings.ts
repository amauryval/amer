// What the catalog says of the settings of the instance.
export const settings = {
    title: 'Réglages',
    form: 'Instance',
    applies: 'Les changements s’appliquent sans redémarrage.',
    elsewhere:
        'Ce qui est secret ou nécessaire au démarrage (connexion, stockage des archives, adresse) reste dans la configuration du serveur.',
    maxFile: 'Taille maximale d’un fichier',
    maxFileHint:
        'Le plus gros fichier qu’on peut envoyer, de 1 à 10\u00a0240\u00a0Mio. Par défaut\u00a0: 50\u00a0Mio.',
    cadence: 'Cadence des archives',
    everyBefore: 'Tous les',
    everyAfter: 'jours',
    atBefore: 'à',
    archiveEvery: 'Nombre de jours entre deux archives',
    archiveAt: 'Heure de l’archive',
    cadenceHint:
        'De 1 à 30 jours, comptés depuis la dernière archive réussie. Par défaut\u00a0: chaque jour à 03:00.',
    daysProblem: 'Nombre de jours\u00a0: {problem}',
    hourProblem: 'Heure\u00a0: {problem}',
    limited: 'Limiter les demandes générales',
    limitedHint:
        'Par défaut, 300 demandes par minute et par adresse. Les limites des tuiles, des exports et du temps réel s’appliquent séparément.',
    rateLimit: 'Demandes par minute et par adresse',
    rateLimitHint: 'De 60 à 100\u00a0000. Par défaut\u00a0: 300.',
    maps: 'Cartes',
    background: 'Fond de carte',
    backgroundHint:
        'Son fournisseur voit l’adresse de l’appareil et le lieu regardé. Pris en compte au prochain chargement de la page. Par défaut\u00a0: OpenFreeMap.',
    backgrounds: {
        openFreeMap: 'OpenFreeMap',
        ignPlan: 'Plan IGN',
        ignPhotos: 'Photos IGN',
        none: 'Aucun',
        other: 'Autre adresse'
    },
    backgroundAddress: 'Adresse du fond de carte',
    backgroundAddressHint:
        'En https\u00a0: un style MapLibre, ou des tuiles d’images avec les repères z, x et y entre accolades.',
    files: 'Fichiers',
    archives: 'Archives',
    requests: 'Demandes',
    megabytes: 'Mio',
    serverTime: 'heure du serveur',
    perMinute: 'par minute',
    addressLimits: 'Limites par adresse',
    jobs: 'Tâches',
    zone: 'Fuseau du serveur · {zone}',
    diskReserve: 'Espace réservé · {size}',
    diskFree: 'Espace disponible · {size}',
    mapViewHint:
        'La vue de départ s’applique si la carte ne cadre aucune donnée et que son adresse ne contient pas de position.',
    resetMapView: 'Revenir à la vue mondiale',
    useMapView: 'Utiliser cette vue par défaut',
    savedMapView: 'Vue de départ enregistrée.',
    previewTitle: 'Copies susceptibles d’être supprimées',
    previewHint:
        'Aperçu d’après les copies présentes. La prochaine archive peut changer cette liste. Les archives épinglées sont conservées.',
    previewStorageError:
        'Le stockage distant est inaccessible. Ses suppressions ne peuvent pas être estimées.',
    previewNone: 'Aucune copie dans l’aperçu.',
    confirmRetention: 'Enregistrer la conservation',
    disk: 'Sur disque',
    storage: 'Sur le stockage distant',
    fields: {
        tile_rate: {
            label: 'Tuiles et descriptions par minute',
            hint: '1 200 à 6 000. Par défaut, 1 200.'
        },
        export_rate: { label: 'Exports par minute', hint: '1 à 60. Par défaut, 10.' },
        export_concurrent: { label: 'Exports simultanés', hint: '1 à 10. Par défaut, 5.' },
        socket_concurrent: {
            label: 'Connexions temps réel simultanées',
            hint: '100 à 500. Par défaut, 100.'
        },
        archive_keep_days: {
            label: 'Jours avec une archive automatique à conserver',
            hint: 'Dernière archive par jour, de 1 à 30 jours ayant une archive. Par défaut, 7.'
        },
        archive_keep_weeks: {
            label: 'Semaines avec une archive automatique à conserver',
            hint: 'Dernière archive par semaine, de 1 à 52 semaines ayant une archive. Par défaut, 4.'
        },
        archive_keep_others: {
            label: 'Autres archives à conserver',
            hint: '1 à 30, toutes raisons confondues hors archives automatiques. Par défaut, 5.'
        },
        unheld_days: {
            label: 'Délai avant suppression des fichiers sans référence',
            hint: '1 à 30 jours après leur détection. Par défaut, 1 jour. Une baisse s’applique dès le prochain nettoyage.'
        },
        job_history: {
            label: 'Exécutions conservées par tâche',
            hint: '20 à 100. Par défaut, 20. Une baisse s’applique à la prochaine fin d’exécution.'
        }
    },
    saved: 'Réglages enregistrés.'
}
