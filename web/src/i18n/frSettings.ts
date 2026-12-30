// What the catalog says of the settings of the instance.
export const settings = {
    title: 'Réglages',
    form: 'Instance',
    applies: 'Un changement enregistré s’applique tout de suite, sans redémarrage.',
    elsewhere:
        'Ce qui est secret ou nécessaire au démarrage (connexion, stockage des archives, adresse) reste dans la configuration du serveur.',
    maxFile: 'Taille maximale d’un fichier',
    maxFileHint:
        'Le plus gros fichier qu’on peut envoyer, de 1 à 10\u00a0240\u00a0Mo. Par défaut\u00a0: 50\u00a0Mo.',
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
    limited: 'Limiter les demandes',
    limitedHint:
        'Une adresse qui en fait trop doit attendre. Par défaut\u00a0: limite de 300 par minute.',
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
    megabytes: 'Mo',
    serverTime: 'heure du serveur',
    perMinute: 'par minute',
    saved: 'Réglages enregistrés\u00a0: ils s’appliquent tout de suite.'
}
