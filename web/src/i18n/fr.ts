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
    common: {
        loading: 'Chargement…',
        retry: 'Réessayer'
    },
    auth: {
        accountMenu: 'Compte',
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
    error: {
        unreachable: 'Le serveur ne répond pas.',
        unavailable: 'Le service ne répond pas pour le moment.',
        internal: 'Le serveur a rencontré une erreur.',
        host_refused: 'L’instance ne répond pas à cette adresse.',
        not_found: 'Le serveur ne connaît pas cette adresse.',
        unknown: 'Une erreur est survenue.',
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
    },
    problem: {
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
        publicWhere: 'Le filtre de publication utilise ce champ : changez d’abord le filtre.',
        records:
            'Aucun enregistrement concerné. | 1 enregistrement ne le respecte pas. | {count} enregistrements ne le respectent pas.',
        at: '« {name} » : {message}'
    },
    action: {
        save: 'Enregistrer',
        remove: 'Supprimer',
        undo: 'Annuler les modifications',
        cancel: 'Annuler',
        confirm: 'Confirmer',
        close: 'Fermer',
        back: 'Revenir à la liste',
        readAgain: 'Relire le schéma'
    },
    confirm: {
        title: 'Confirmation',
        discard: 'Des modifications ne sont pas enregistrées. Les abandonner ?'
    },
    fieldType: {
        text: 'Texte',
        integer: 'Nombre entier',
        decimal: 'Nombre à virgule',
        boolean: 'Oui ou non',
        date: 'Date',
        instant: 'Date et heure',
        json: 'Donnée structurée (JSON)',
        relation: 'Lien vers un enregistrement',
        relations: 'Liste de liens',
        other: 'Type non géré'
    },
    value: {
        none: '—',
        yes: 'Oui',
        no: 'Non'
    },
    schema: {
        dirty: 'Modifiée',
        unchanged: 'Rien à enregistrer.',
        no_directory:
            'Le schéma est en lecture seule : l’instance n’a pas de répertoire de migrations.',
        not_writable:
            'Le schéma est en lecture seule : le répertoire des migrations ne peut pas être modifié.'
    },
    channels: {
        title: 'Diffusion',
        search: 'Chercher une table ou une fonction',
        selectOne: 'Choisissez une table ou une fonction dans la liste.',
        emptyTables: 'Créez d’abord une table sur la page Tables.',
        saved: 'Réglages enregistrés.',
        table: 'Voir la structure de cette table',
        api: 'API REST',
        publicRead: 'Lecture par le public',
        apiOff: 'L’API est désactivée\u00a0: seul l’administrateur lit cette table.',
        adminOnly: 'La table est servie à l’administrateur seul.',
        everyRecord: 'Tous les enregistrements sont ouverts au public.',
        onlyId: 'Aucun champ public\u00a0: le public ne reçoit que l’identifiant (id).',
        fields: 'Champs publics',
        allFields: 'Cocher tous les champs',
        noFields: 'Décocher tous les champs',
        filter: 'Filtre de publication',
        filterHint: 'Seuls les enregistrements qui ont toutes ces valeurs sont publics.',
        filterField: 'Champ du filtre {position}',
        filterValue: 'Valeur du champ {name}',
        addFilter: 'Ajouter une condition',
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
        copied: 'Copié.',
        copyFailed: 'La copie a échoué\u00a0: sélectionnez le texte et copiez-le.',
        notServed: 'Ce qui est enregistré n’est pas servi\u00a0: aucune adresse à donner.',
        functions: 'Fonctions',
        public: 'Publique',
        closed: 'Non publique',
        missing: 'Absente de ce programme',
        publicFunction: 'Ouverte au public',
        missingHint:
            'Ce programme n’a pas cette fonction\u00a0: vous pouvez seulement la fermer au public.',
        missingFunctionTitle: 'Fonction introuvable',
        missingFunctionMessage: 'Aucune fonction ne porte ce nom.'
    },
    tables: {
        title: 'Tables',
        search: 'Chercher une table',
        add: 'Créer une table',
        selectOne: 'Choisissez une table dans la liste.',
        newTitle: 'Nouvelle table',
        served: 'Servie',
        notServed: 'Non servie',
        component: 'Composant {name}',
        records: 'Aucun enregistrement | 1 enregistrement | {count} enregistrements',
        noMatch: 'Aucune table ne porte ce nom.',
        emptyTitle: 'Aucune table',
        emptyMessage: 'Créez la première avec le bouton + à côté de la recherche.',
        missingTitle: 'Table introuvable',
        missingMessage: 'Aucune table ne porte ce nom.',
        channels: 'Voir la diffusion de cette table',
        componentOwned:
            'Cette table appartient au composant « {name} » : seules les migrations de ce composant la modifient.',
        saved: 'Table enregistrée.',
        dropped: 'Table supprimée.',
        name: 'Nom de la table',
        fields: 'Champs',
        noFields: 'Aucun champ.',
        addField: 'Ajouter un champ',
        removeField: 'Supprimer le champ',
        details: 'Réglages du champ',
        indexes: 'Index',
        noIndexes: 'Aucun index.',
        addIndex: 'Ajouter un index',
        removeIndex: 'Supprimer l’index',
        indexColumns: 'Champs de l’index',
        indexOrder: 'Ordre : {names}',
        uniqueIndex: 'Valeurs uniques'
    },
    fieldProp: {
        name: 'Nom du champ',
        type: 'Type',
        required: 'Obligatoire',
        unique: 'Unique',
        default: 'Valeur par défaut',
        pattern: 'Format (expression régulière)',
        min: 'Minimum',
        max: 'Maximum',
        minLength: 'Longueur minimale',
        maxLength: 'Longueur maximale',
        values: 'Valeurs autorisées, une par ligne',
        table: 'Table liée',
        onDelete: 'Si l’enregistrement lié est supprimé',
        refuse: 'Refuser la suppression',
        cascade: 'Supprimer aussi',
        empty: 'Retirer le lien'
    },
    review: {
        saveTitle: 'Vérifier les changements',
        dropTitle: 'Supprimer la table',
        sql: 'Migration qui sera écrite',
        lost: 'Valeurs perdues',
        lostLine:
            '« {name} » : aucune valeur perdue | « {name} » : 1 enregistrement perd sa valeur | « {name} » : {count} enregistrements perdent leur valeur',
        droppedLine:
            '« {name} » : aucun enregistrement supprimé | « {name} » : 1 enregistrement supprimé | « {name} » : {count} enregistrements supprimés',
        hidden: 'L’API ne donnera plus ces champs au public',
        typeName: 'Pour confirmer, écrivez le nom de la table : {name}'
    },
    notice: {
        notInProject: 'Ce changement n’est pas encore dans les fichiers du projet.',
        download: 'Télécharger la migration {number}'
    },
    state: {
        title: 'État',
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
        file: 'Fichier',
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
