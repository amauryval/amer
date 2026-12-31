import type { Chapter } from '../types'

export default {
    id: 'architecture',
    title: 'Architecture d Amer',
    sections: [
        {
            id: 'overview',
            title: 'Vue d’ensemble des couches',
            blocks: [
                'Amer tourne dans un seul processus Go. `cmd/amer` est le binaire prêt à lancer ; un projet peut aussi importer le paquet racine `amer` et y ajouter ses fonctions, ses hooks et ses composants.',
                'L’administration Vue est intégrée au binaire et appelle l’API HTTP, comme le front et les autres clients. `internal/api` reçoit les requêtes, applique les gardes et transmet les opérations aux paquets du moteur.',
                {
                    list: [
                        '`Navigateur ou client → HTTP → internal/api → internal/store → SQLite`',
                        '`cmd/amer ou projet Go → amer → assemblage de l’API, du stockage et des services`',
                        '`Administration → API → schéma, règles et données de l’instance`'
                    ]
                },
                '`internal/` contient le moteur ; le code d’un projet passe par `amer`, et les modules optionnels passent eux aussi par cette porte d’entrée.'
            ]
        },
        {
            id: 'storage',
            title: 'SQLite et DuckDB, deux rôles',
            blocks: [
                'SQLite est la base principale de l’instance. Les tables des projets, leurs enregistrements, les clés étrangères et les index y sont conservés dans `amer.db`.',
                'Les colonnes SQL décrivent les valeurs et les contraintes que SQLite sait appliquer. `_meta` conserve en JSON les règles complémentaires d’Amer : types de champs, filtres, champs diffusés, rôles, temps réel et accès aux fonctions.',
                {
                    list: [
                        '`Écritures → écrivain unique → transaction SQLite`',
                        '`Lectures → pool en lecture seule → SQLite`',
                        '`SQLite : données durables et autorité sur les enregistrements`',
                        '`SQLite → lignes choisies par Amer → DuckDB → analyse ou tuiles`',
                        '`Fichiers CSV / Parquet → DuckDB → aperçu, lecture ou import`',
                        '`DuckDB → résultats → Amer → réponse API ou écritures validées dans SQLite`'
                    ]
                },
                'DuckDB est un moteur analytique, pas une seconde base de l’instance. Il ne remplace pas SQLite, ne conserve pas les enregistrements de façon durable et n’ouvre pas directement `amer.db`.',
                '`internal/analysis` exécute les analyses du projet ; `internal/tiles` fabrique les tuiles ; `internal/datafile` lit les formats de données. Ces services utilisent DuckDB pour leur travail spécialisé, tandis que `internal/store` garde la responsabilité des enregistrements persistants.',
                'Les fichiers de données peuvent être lus par DuckDB sans être copiés dans SQLite. Pour une importation, Amer valide les lignes puis les écrit dans SQLite par le chemin normal.',
                'Chaque écriture passe par le même chemin du moteur, quelle que soit son origine. La transaction est validée avant que la réussite et les notifications soient envoyées.'
            ]
        },
        {
            id: 'change',
            title: 'Du schéma aux opérations',
            blocks: [
                'Le schéma logique rassemble les tables, les champs, les types, les relations, les contraintes et les règles de diffusion. `internal/schema` le vérifie et prépare les changements ; `internal/store` les applique à la base.',
                'Les contraintes sont vérifiées pour les écritures venant de l’administration comme de l’API. Les règles d’accès deviennent des filtres de lecture et des vérifications d’écriture : une table non diffusée reste fermée.',
                'Un changement de schéma applique les tables et les règles dans une transaction unique. En cas d’erreur, rien du changement n’est conservé ; après validation, les requêtes suivantes utilisent le nouveau schéma, sans redémarrage.',
                'Une conversion qui perdrait des valeurs est comptée et annoncée avant confirmation. La base n’est pas copiée pour modifier le schéma.'
            ]
        },
        {
            id: 'api',
            title: 'Du schéma au contrat API',
            blocks: [
                '`internal/api` expose les lectures et écritures permises par le schéma. Les règles et les types contrôlent les valeurs ; l’API OpenAPI et le client TypeScript sont produits à partir de ce contrat par `internal/gen`.',
                'L’API principale suit les tables diffusées. Les APIs nommées et leurs versions peuvent fixer un sous-ensemble de tables, de champs, d’opérations et de noms sans dupliquer les enregistrements.',
                'Une version figée protège le contrat de ses clients ; les données continuent d’être lues et écrites dans les mêmes tables de l’instance.'
            ]
        },
        {
            id: 'relations',
            title: 'Relations entre enregistrements',
            blocks: [
                {
                    list: [
                        '**N → 1** : la colonne est une vraie clé étrangère SQL, par exemple `parent_id TEXT REFERENCES parent(id)`.',
                        '**N → N** : Amer crée une vraie table de liens `_rel_<table>_<champ>` ; `record` référence la table source et `target` la table cible, tous deux par leur `id`. `position` conserve l’ordre.',
                        'À la suppression : la règle peut refuser l’opération, supprimer les enregistrements qui pointent vers la cible, ou vider leur lien si le champ le permet.'
                    ]
                },
                'Les clés étrangères SQLite assurent l’intégrité des références. Amer applique la règle de suppression choisie dans son chemin d’écriture, puis valide la transaction avec les clés étrangères vérifiées.',
                'Les relations font partie du même schéma logique que les champs. Lors d’un changement de table, Amer garde cohérents les clés étrangères et les tables de liens.'
            ]
        }
    ]
} as const satisfies Chapter
