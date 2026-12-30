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
                'Rien n’est copié dans SQLite, la base où sont les tables.'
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
                'La carte montre les lignes de la page de la liste, et elles seules. Un clic sur un objet montre les valeurs de sa ligne.',
                'Sans code EPSG, ou dans une projection que l’administration ne dessine pas, il n’y a pas de carte.'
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
