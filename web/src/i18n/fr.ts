import { data } from './frData'
import { diagram } from './frDiagram'
import { archives } from './frArchives'
import { changelog } from './frChangelog'
import { error, problem } from './frErrors'
import { dataExport } from './frExport'
import { fieldProp, fieldType } from './frFields'
import { geometry } from './frGeometry'
import { help } from './frHelp'
import { map } from './frMap'
import { accept, fileKind, files } from './frFiles'
import { filters } from './frFilters'
import { jobs } from './frJobs'
import { choices, links } from './frLinks'
import { migrations } from './frMigrations'
import { settings } from './frSettings'
import { tableCopy } from './frTableCopy'
import { tables } from './frTables'
import { apis } from './frApis'
import { access, app, nav, notFound, search, shell } from './frShell'
import { diagnostics, realtime, storage, version } from './frState'

export const fr = {
    app,
    shell,
    nav,
    search,
    access,
    diagnostics,
    common: {
        loading: 'Chargement…',
        retry: 'Réessayer',
        copied: 'Copié.',
        copyFailed: 'La copie a échoué\u00a0: sélectionnez le texte et copiez-le.'
    },
    auth: {
        accountMenu: 'Compte',
        tagline: 'Un point fixe pour vos données.',
        intro: 'Connectez-vous pour administrer cette instance.',
        signIn: 'Se connecter',
        signOut: 'Se déconnecter',
        signedInAs: 'Vous êtes connecté en tant que {name}.',
        notAdministrator: 'Ce compte n’est pas celui de l’administrateur.',
        simulated: 'connexion simulée',
        expired: 'La connexion a pris trop de temps. Recommencez.',
        refused: 'La connexion a été refusée.',
        failed: 'La connexion a échoué. Réessayez.',
        unavailable:
            'Connexion impossible pour le moment\u00a0: le service qui vérifie les comptes ne répond pas.'
    },
    theme: {
        title: 'Thème',
        light: 'Clair',
        dark: 'Sombre',
        system: 'Système'
    },
    error,
    problem,
    dataExport,
    action: {
        save: 'Enregistrer',
        remove: 'Supprimer',
        undo: 'Annuler les modifications',
        cancel: 'Annuler',
        confirm: 'Confirmer',
        close: 'Fermer',
        back: 'Revenir',
        readAgain: 'Relire le schéma'
    },
    confirm: {
        title: 'Confirmation',
        discard: 'Des modifications ne sont pas enregistrées. Les abandonner ?'
    },
    fieldType,
    value: {
        none: '—',
        yes: 'Oui',
        no: 'Non'
    },
    schema: {
        dirty: 'Modifiée',
        unchanged: 'Rien à enregistrer.'
    },
    records: {
        selectOne: 'Choisissez une table dans la liste.',
        emptyTables: 'Créez d’abord une table sur la page Tables.',
        emptyTitle: 'Aucun enregistrement',
        emptyMessage: 'La table listera ce qui est créé ici ou par l’API.',
        add: 'Créer un enregistrement',
        refresh: 'Actualiser',
        createdAt: 'Créé le',
        updatedAt: 'Modifié le',
        id: 'Identifiant (id)',
        open: 'Modifier {name}',
        edit: 'Modifier',
        list: 'Revenir aux enregistrements',
        newTitle: 'Nouvel enregistrement',
        missingTitle: 'Enregistrement introuvable',
        missingMessage: 'Aucun enregistrement ne porte cet identifiant.',
        required: '{name} (obligatoire)',
        created: 'Enregistrement créé.',
        saved: 'Modifications enregistrées.',
        removed: 'Enregistrement supprimé.',
        removeQuestion: 'Supprimer l’enregistrement «\u00a0{name}\u00a0»\u00a0?',
        gone: 'Cet enregistrement a été supprimé entre-temps\u00a0: ce que vous avez saisi ne peut plus y être enregistré.',
        changed:
            'L’enregistrement a changé entre-temps et n’a pas été supprimé\u00a0: le voici tel qu’il est en place.',
        conflictTitle: 'L’enregistrement a changé entre-temps',
        conflictNone: 'Ce que vous avez saisi est déjà en place.',
        inPlace: 'En place',
        typed: 'Saisi',
        before: 'Avant',
        emptyValue: 'Vide',
        keepTyped: 'Garder ma saisie',
        takeInPlace: 'Prendre l’enregistrement tel qu’il est',
        search: 'Chercher pour {name}',
        results: 'Choix pour {name}',
        noResult: 'Aucun résultat.',
        unlink: 'Retirer le lien {name}',
        moveUp: 'Monter {name}',
        moveDown: 'Descendre {name}',
        removeItem: 'Retirer {name}',
        more: '+{count}',
        requiredMark: 'obligatoire',
        nothing: 'Aucun'
    },
    dataTable: {
        previous: 'Page précédente',
        next: 'Page suivante',
        page: 'Page {number}',
        range: '{from}–{to} sur {count}',
        resize: 'Largeur de la colonne {name}',
        resizeHint: 'Glissez, ou utilisez les flèches ; double-clic ou Entrée la remet',
        columns: 'Choisir les colonnes',
        searchColumns: 'Chercher une colonne',
        shown: '{shown} affichées sur {total}',
        noColumn: 'Aucune colonne ne porte ce nom.',
        reset: 'Remettre les colonnes d’origine'
    },
    channels: {
        title: 'Fonctions',
        search: 'Chercher une fonction',
        selectOne: 'Choisissez une fonction dans la liste.',
        httpRoutes: 'Routes HTTP personnalisées',
        rpcCalls: 'Appels RPC',
        otherFunctions: 'Fonctions sans adresse',
        noMatch: 'Aucune fonction ne porte ce nom.',
        emptyTitle: 'Aucune fonction',
        emptyMessage:
            'Une fonction est une route propre au projet, écrite en Go et déclarée à Amer. Cette page choisit ensuite qui peut l’appeler.',
        saved: 'Réglages enregistrés.',
        api: 'Servir cette table par l’API',
        filtered: 'Tout le monde lit les enregistrements qui passent le filtre.',
        filterFieldShort: 'Champ',
        filterValueShort: 'Valeur',
        publicRead: 'Lecture par le public',
        apiOff: 'L’API est désactivée\u00a0: seul l’administrateur lit cette table.',
        adminOnly: 'La table est servie à l’administrateur seul.',
        everyRecord: 'Tous les enregistrements sont ouverts au public.',
        onlyId: 'Aucun champ public\u00a0: le public ne reçoit que l’identifiant (id).',
        fields: 'Champs publics',
        allFields: 'Tout cocher',
        noFields: 'Tout décocher',
        filter: 'Filtre de publication',
        filterHint: 'Seuls les enregistrements qui ont toutes ces valeurs sont publics.',
        filterField: 'Champ du filtre {position}',
        filterValue: 'Valeur du champ {name}',
        addFilter: 'Ajouter une condition',
        chooseFile: 'Choisir un fichier',
        removeFilter: 'Retirer la condition sur {name}',
        preview: 'Voir la réponse au public',
        previewOff: 'Voici la réponse une fois l’API activée.',
        previewCount: 'Aucun enregistrement | 1 enregistrement | {count} enregistrements',
        previewMore: 'D’autres enregistrements suivent.',
        previewAnswer: 'Réponse au public',
        address: 'Adresse',
        example: 'Exemple d’appel',
        copyAddress: 'Copier l’adresse',
        copyExample: 'Copier l’exemple',
        notServed: 'Ce qui est enregistré n’est pas servi\u00a0: aucune adresse à donner.',
        status: 'État de la diffusion',
        public: 'Public',
        previewTitle: 'Aperçu du visiteur',
        realtimeOn: 'Prévenir les pages ouvertes',
        caller: 'Qui peut l’appeler',
        callerAdmin: 'L’administrateur seul',
        callerRoles: 'Des rôles',
        callerUsers: 'Toute personne connectée',
        callerAnyone: 'Tout le monde',
        callerAdminHint: 'Personne d’autre ne peut l’appeler.',
        callerRolesHint: 'Les personnes qui ont l’un des rôles choisis, et l’administrateur.',
        callerUsersHint: 'Toute personne qui s’est connectée, avec ou sans rôle.',
        callerAnyoneHint: 'Sans connexion\u00a0: la fonction est ouverte à tous.',
        badgeAdmin: 'Administrateur',
        badgeRoles: 'Rôles',
        badgeUsers: 'Connectés',
        badgeAnyone: 'Public',
        roleNeeded:
            'Ajoutez au moins un rôle\u00a0: sans rôle, rien n’est enregistré. Sinon, choisissez l’administrateur seul.',
        functionRolesHint: 'Un rôle se donne à une personne chez le fournisseur d’identité.',
        missing: 'Absente de ce programme',
        missingHint:
            'Ce programme n’a pas cette fonction\u00a0: vous pouvez seulement la fermer, en la réservant à l’administrateur.',
        missingFunctionTitle: 'Fonction introuvable',
        missingFunctionMessage: 'Aucune fonction ne porte ce nom.',
        rolesOnly:
            'Le public ne lit rien\u00a0: la table est servie à l’administrateur et aux rôles.',
        roles: 'Rôles',
        rolesHint:
            'Un rôle se donne à une personne chez le fournisseur d’identité, et tous ceux qui l’ont voient les mêmes enregistrements.',
        roleRight: 'Rôle «\u00a0{name}\u00a0»',
        rightRead: 'Lire',
        rightWrite: 'Lire et écrire',
        removeRole: 'Retirer le rôle {name}',
        roleName: 'Nom du rôle',
        newRoleRight: 'Droit du nouveau rôle',
        addRole: 'Ajouter le rôle',
        roleTaken: 'Ce rôle est déjà dans la liste.',
        realtime: 'Temps réel',
        realtimeHint:
            'Activé, une page ouverte est prévenue dès que la table change, pour la relire. Chacun n’est prévenu que des changements qu’il a le droit de voir.',
        noEffect: 'Sans effet tant que l’API est désactivée.'
    },
    tables,
    diagram,
    links,
    choices,
    fieldProp,
    accept,
    fileKind,
    files,
    filters,
    geometry,
    map,
    help,
    changelog,
    review: {
        saveTitle: 'Vérifier les changements',
        dropTitle: 'Supprimer la table',
        dropEmpty: 'La table « {name} » est vide.',
        lost: 'Valeurs perdues',
        lostLine:
            '« {name} » : aucune valeur perdue | « {name} » : 1 enregistrement perd sa valeur | « {name} » : {count} enregistrements perdent leur valeur',
        droppedLine:
            '« {name} » : aucun enregistrement supprimé | « {name} » : 1 enregistrement supprimé | « {name} » : {count} enregistrements supprimés',
        hidden: 'L’API ne donnera plus ces champs au public',
        revoked: 'L’API ne donnera plus ces droits',
        roleRemoved: '«\u00a0{name}\u00a0»\u00a0: plus aucun droit',
        roleReadOnly: '«\u00a0{name}\u00a0»\u00a0: lecture seule, plus d’écriture',
        withdrawn: 'Ne pourront plus appeler la fonction',
        withdrawnVisitors: 'Les visiteurs sans connexion',
        withdrawnUsers: 'Les personnes connectées',
        withdrawnUnlisted: 'Les personnes connectées qui n’ont aucun des rôles retenus',
        withdrawnRole: 'Le rôle «\u00a0{name}\u00a0»',
        moved: 'Nouvelle adresse dans l’API',
        movedAddress: '{from} → {to}',
        movedWarning: 'Ce qui lit l’ancienne adresse cessera de fonctionner.',
        typeName: 'Pour confirmer, écrivez le nom de la table : {name}'
    },
    state: {
        title: 'État',
        stale: 'Le serveur ne répond plus. Dernières valeurs\u00a0: {time}',
        watch: 'La veille',
        checking: 'Vérification en cours…',
        well: 'Tout va bien.',
        points: 'Un point demande votre attention. | {count} points demandent votre attention.',
        unread: 'La veille est incomplète\u00a0: les tâches, les archives ou les tables n’ont pas pu être lues.',
        remoteArchive: 'Dernière copie distante du {time} ({age}).',
        checked: 'Tâches et archives vérifiées à {time}',
        serverDown: 'Le serveur ne répond plus.',
        jobFailed: 'La tâche «\u00a0{name}\u00a0» a échoué à sa dernière exécution.',
        migrationsWaiting:
            '1 migration faite ici manque à l’application. | {count} migrations faites ici manquent à l’application.',
        open: 'Ce qui est ouvert',
        noTables: 'Aucune table pour le moment.',
        served: 'Aucune table servie sur {total} | 1 table servie sur {total} | {count} tables servies sur {total}',
        publicRead: 'Le public n’en lit aucune. | Le public en lit 1. | Le public en lit {count}.',
        seeTables: 'Voir les tables'
    },
    version,
    storage,
    realtime,
    jobs,
    archives,
    migrations,
    settings,
    apis,
    units: {
        kilobytes: '{value}\u00a0Ko',
        megabytes: '{value}\u00a0Mo',
        gigabytes: '{value}\u00a0Go',
        milliseconds: '{value}\u00a0ms',
        seconds: '{value}\u00a0s',
        minutes: '{value}\u00a0min',
        hours: '{value}\u00a0h',
        justNow: 'à l’instant'
    },
    notFound,
    data,
    tableCopy
}
