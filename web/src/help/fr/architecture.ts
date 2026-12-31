import type { Chapter } from '../types'

export default {
    id: 'architecture',
    title: 'Architecture d Amer',
    sections: [
        {
            id: 'overview',
            title: 'Du schéma au moteur',
            blocks: [
                'Amer construit son stockage et son API à partir du schéma des tables. L’administration crée les tables, leurs champs, leurs contraintes et les règles qui les servent.',
                'Chaque enregistrement appartient à une table et possède `id`, `created_at`, `updated_at` et `_version`.',
                'Le schéma décrit à la fois les données et leur place dans l’application\u00a0: types, valeurs autorisées, clés étrangères, diffusion, rôles et temps réel.'
            ]
        },
        {
            id: 'storage',
            title: 'Une base, des règles',
            blocks: [
                'SQLite tient les tables, les colonnes, les clés, les index et les relations. Il reste accessible aux projets qui ont besoin de requêtes SQL.',
                'La table interne `_meta` porte en JSON les règles que SQL ne décrit pas\u00a0: types avancés, contraintes, champs publiés, filtres, droits et exposition des fonctions.',
                'Les contraintes sont vérifiées pour chaque écriture, depuis l’administration comme depuis l’API.'
            ]
        },
        {
            id: 'change',
            title: 'Changer le schéma',
            blocks: [
                'Une modification peut ajouter ou supprimer un champ, changer son type, ses contraintes ou ses index, renommer une table ou modifier ses règles.',
                'Amer applique les tables et les règles en une transaction. Sur erreur, le schéma reste tel qu’il était\u00a0; il n’y a aucune copie de base ni redémarrage pour servir la nouvelle structure.',
                'Une conversion peut perdre une valeur\u00a0: Amer compte les pertes avant l’enregistrement et demande confirmation quand elles sont possibles.',
                {
                    note: 'Une règle de publication ne peut pas être retirée avec un champ qu’elle expose encore. Le changement est refusé jusqu’à ce que le filtre soit corrigé.'
                }
            ]
        },
        {
            id: 'api',
            title: 'De la structure à l’API',
            blocks: [
                'Les routes et les contrats de lecture et d’écriture suivent les tables du schéma. Le moteur vérifie les types, les contraintes et les droits avant de stocker une valeur.',
                'Une API principale peut servir toutes les tables choisies. Une API nommée ou une version peut figer des noms, choisir des champs et exposer seulement les opérations prévues.',
                'Changer une table met à jour ses adresses dans les contrats actifs. Une version figée garde son contrat jusqu’à ce qu’elle soit retirée.'
            ]
        },
        {
            id: 'relations',
            title: 'Enregistrements liés',
            blocks: [
                {
                    list: [
                        '**N → 1**\u00a0: chaque enregistrement peut pointer vers un seul enregistrement d’une autre table.',
                        '**N → N**\u00a0: plusieurs enregistrements peuvent être liés plusieurs fois, dans un ordre conservé.',
                        'À la suppression\u00a0: Amer peut refuser la suppression, retirer le lien ou supprimer les enregistrements liés selon la règle choisie.'
                    ]
                },
                'Amer garde une liste de relations dans une table de liens avec l’enregistrement, sa position et sa cible.',
                'Une clé peut être obligatoire, unique ou optionnelle. Elle est vérifiée avec les autres contraintes à chaque écriture.'
            ]
        }
    ]
} as const satisfies Chapter
