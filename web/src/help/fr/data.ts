import type { Chapter } from '../types'

export default {
    id: 'data',
    title: 'Fichiers de données',
    sections: [
        {
            id: 'overview',
            title: 'Où sont les données',
            blocks: [
                'Un fichier CSV, Parquet ou GeoParquet se lit comme un tableau.',
                'Le fichier reste sur le disque de l’instance. DuckDB, un moteur qui lit ces formats sur place, le relit à chaque demande et ne garde rien.',
                'Le lire ne copie rien dans SQLite, la base où sont les tables. Seule la commande **Convertir en table** le fait.'
            ]
        },
        {
            id: 'open',
            title: 'Voir les données',
            blocks: [
                {
                    steps: [
                        'Ajoutez à une table un champ **Fichier** ou **Fichiers**.',
                        'Dans un enregistrement, déposez le fichier sur ce champ, ou choisissez-le, puis enregistrez.',
                        'Choisissez **Voir les données** à côté du fichier.'
                    ]
                },
                'La page donne le nombre de lignes et les colonnes. Elles se choisissent, s’élargissent, se trient et se filtrent comme les enregistrements d’une table. Une colonne dont le nom contient `[` ou `]` ne se filtre pas.'
            ]
        },
        {
            id: 'table',
            title: 'Fichier ou table',
            blocks: [
                {
                    list: [
                        'Un fichier de données est en lecture seule. Pour changer les données, remplacez le fichier entier.',
                        'Ses droits sont ceux du fichier entier\u00a0: aucune règle ligne par ligne.',
                        'Il n’a pas de clé étrangère, et rien n’y est en temps réel.'
                    ]
                },
                'Un fichier convient à de grandes données de référence. Des données qui changent vont dans une table.'
            ]
        },
        {
            id: 'copy',
            title: 'Convertir un fichier en table',
            blocks: [
                'L’administrateur peut copier les lignes d’un fichier dans les enregistrements d’une nouvelle table. Le fichier ne change pas, et la table ne garde aucun lien avec lui.',
                {
                    steps: [
                        'Sur la page **Voir les données**, choisissez **Convertir en table**. Ou, sur la page **Tables**, choisissez **Importer un fichier** et donnez un fichier d’un des formats ci-dessous.',
                        'Quand le fichier a plusieurs couches, choisissez-en une\u00a0: chacune montre son nombre de lignes, si elle a des géométries et sa projection.',
                        'Nommez la table. Pour chaque colonne, choisissez si elle est copiée, le nom de son champ, son type (celui de la colonne, ou Texte) et s’il est obligatoire ou unique.',
                        'Pour une géométrie, choisissez sa forme\u00a0: Point, LineString, Polygon ou GeometryCollection, au sens de GeoJSON. Indiquez aussi son code EPSG quand le fichier n’en donne pas.',
                        'Lisez ce que ferait la copie\u00a0: les lignes copiées, les lignes refusées, la raison de chaque refus et des exemples.',
                        'Choisissez **Créer la table**.'
                    ]
                },
                'Une fois la table créée, **Importer une autre couche** revient au choix des couches.',
                'Un fichier envoyé par **Importer un fichier** ne sert qu’à l’import\u00a0: aucun enregistrement ne le retient, il est supprimé après le délai défini dans **Réglages**. Le délai par défaut est d’un jour après la première détection du fichier sans référence.',
                'Une ligne est refusée pour ce qui ferait refuser un enregistrement\u00a0: une valeur obligatoire vide, une géométrie d’une autre forme, une valeur déjà prise dans un champ unique. Vous la laissez de côté, ou vous corrigez le fichier.',
                'La table reçoit la clé primaire `id` de toute table. Les clés étrangères, les bornes et les valeurs par défaut se règlent ensuite, sur la page de la table.',
                'La copie montre son avancement et s’arrête à la demande. Vous pouvez quitter la page\u00a0: la page **Tâches** la suit aussi. Une copie arrêtée ou échouée retire sa table.',
                {
                    note: 'La table naît fermée\u00a0: son API est désactivée, et seul l’administrateur la lit. Un fichier de plus d’un million de lignes n’est pas copié.'
                }
            ]
        },
        {
            id: 'formats',
            title: 'Formats géographiques',
            blocks: [
                '**Importer un fichier** prend aussi ces formats. Ils servent à l’import seul\u00a0: ils ne se lisent pas par **Voir les données**.',
                {
                    list: [
                        'GeoJSON (`.geojson`, `.json`), en WGS 84, longitude d’abord, sauf si son `crs` nomme un autre code EPSG. Au-delà de 200\u00a0Mo, il n’est pas importé\u00a0: préférez un GeoPackage.',
                        'GeoPackage (`.gpkg`).',
                        'KML (`.kml`), en WGS 84\u00a0: seuls le nom, la description et la géométrie sont repris.',
                        'Shapefile dans un `.zip`, avec ses `.dbf`, `.shx`, `.prj` et `.cpg`. Un `.shp` seul n’est pas accepté.'
                    ]
                },
                'Quand le fichier ne donne pas de code EPSG, indiquez-le pour la géométrie.'
            ]
        },
        {
            id: 'types',
            title: 'Types d’un CSV',
            blocks: [
                'Un Parquet dit le type de ses colonnes. Ceux d’un CSV sont trouvés à la lecture. Une colonne dont des valeurs commencent par un zéro reste un texte.',
                {
                    steps: [
                        'Choisissez le crayon à côté du titre de la colonne.',
                        'Choisissez le **Nouveau type**. Le nombre de valeurs qui seront vides est dit avant d’enregistrer.',
                        'Choisissez **Enregistrer**. **Revenir au type trouvé** annule la correction.'
                    ]
                },
                'La correction vaut pour tous les lecteurs, API comprise. Un nombre peut s’écrire avec une virgule.',
                {
                    note: 'Le fichier ne change jamais. Un nouveau contenu fait oublier les corrections.'
                }
            ]
        },
        {
            id: 'geometries',
            title: 'Géométries',
            blocks: [
                'Un GeoParquet porte des géométries. La page s’affiche alors en **Liste** ou en **Carte**.',
                'La carte montre tout le fichier, sous les filtres de la liste. De loin, les objets proches sont réunis\u00a0: un clic zoome dessus. Un clic sur un objet montre les valeurs de sa ligne.',
                'Sans code EPSG, ou dans une projection inconnue, il n’y a pas de carte.'
            ]
        },
        {
            id: 'limits',
            title: 'Limites',
            blocks: [
                {
                    list: [
                        'La taille visée est d’environ 1\u00a0Go. La première lecture d’un CSV est plus lente.',
                        'Une lecture s’arrête après 20 secondes\u00a0: ajoutez un filtre, ou préférez un Parquet, plus rapide qu’un CSV.',
                        'Le plus gros fichier qu’on peut envoyer se règle dans les **Réglages**, sous **Taille maximale d’un fichier**.',
                        'Un CSV doit être en UTF-8 ou en Windows-1252.'
                    ]
                }
            ]
        },
        {
            id: 'api',
            title: 'Par l’API',
            blocks: [
                '`GET /api/files/{id}/columns` donne les colonnes et le nombre de lignes.',
                '`GET /api/files/{id}/rows` donne les lignes, avec `limit`, `cursor`, `sort` et `filter` comme pour une liste d’enregistrements.',
                'Peut lire les lignes qui peut ouvrir le fichier.'
            ]
        }
    ]
} as const satisfies Chapter
