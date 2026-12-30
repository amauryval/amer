import type { Chapter } from '../types'

export default {
    id: 'tables',
    title: 'Tables et champs',
    sections: [
        {
            id: 'overview',
            title: 'Structure d’une table',
            blocks: [
                'Une table range des enregistrements de même nature. Chaque enregistrement a une valeur pour chacun des champs de la table.',
                'L’onglet **Structure** définit le nom de la table, ses champs, ses clés étrangères et ses index.',
                'Quatre champs sont ajoutés et tenus à jour par Amer\u00a0: `id`, la clé primaire qui identifie l’enregistrement, `created_at`, `updated_at` et `_version`.'
            ]
        },
        {
            id: 'create',
            title: 'Créer ou modifier une table',
            blocks: [
                {
                    steps: [
                        'Ouvrez **Tables**, puis **Créer une table**, ou choisissez une table et son onglet **Structure**.',
                        'Donnez-lui un nom.',
                        'Ajoutez les champs avec **Ajouter un champ**\u00a0: un nom et un type.',
                        'Ouvrez **Réglages du champ** pour ses contraintes.',
                        'Enregistrez.'
                    ]
                },
                '**Importer un fichier**, sur la page **Tables**, crée une table à partir d’un CSV ou d’un Parquet\u00a0: voir le chapitre « Fichiers de données ».',
                '**Dupliquer**, dans le menu à trois points d’une table, ouvre une nouvelle table avec les mêmes champs, sans les enregistrements.',
                {
                    note: 'Quand un changement fait perdre des valeurs, leur nombre s’affiche avant l’enregistrement et une confirmation est demandée.'
                }
            ]
        },
        {
            id: 'types',
            title: 'Choisir un type',
            blocks: [
                {
                    list: [
                        '**Texte**\u00a0: du texte libre, avec un format et une longueur si besoin.',
                        '**Liste de choix**\u00a0: un texte à prendre parmi des valeurs fixées.',
                        '**Nombre entier** et **Nombre à virgule**.',
                        '**Oui ou non**.',
                        '**Date**, ou **Date et heure**.',
                        '**Fichier** ou **Fichiers**\u00a0: des fichiers envoyés, ou des liens.',
                        '**Géométrie**\u00a0: un point, une ligne, un polygone ou une collection.',
                        '**Donnée structurée (JSON)**\u00a0: une valeur libre au format JSON.'
                    ]
                }
            ]
        },
        {
            id: 'constraints',
            title: 'Contraintes et index',
            blocks: [
                {
                    list: [
                        '**Obligatoire**\u00a0: la valeur ne peut pas être vide.',
                        '**Unique**\u00a0: deux enregistrements ne peuvent pas avoir la même valeur.',
                        '**Valeur par défaut**\u00a0: utilisée quand rien n’est donné à la création.'
                    ]
                },
                'Une contrainte est vérifiée partout, dans l’administration comme dans l’API. Si des enregistrements existants ne la respectent pas, elle est refusée et leur nombre est indiqué.',
                'Un index accélère les recherches et les tris sur les champs choisis. Il ralentit un peu les écritures\u00a0: créez-en pour les champs souvent filtrés.'
            ]
        },
        {
            id: 'relations',
            title: 'Clés étrangères',
            blocks: [
                'Une clé étrangère lie un enregistrement à un autre, d’une autre table ou de la même.',
                {
                    list: [
                        '**N → 1**\u00a0: chaque enregistrement est lié à un seul autre. Exemple\u00a0: un livre et son éditeur.',
                        '**N → N**\u00a0: chaque enregistrement est lié à plusieurs autres. Exemple\u00a0: un livre et ses auteurs.'
                    ]
                },
                'Le réglage **À la suppression (ON DELETE)** décide de ce qui arrive quand l’enregistrement référencé est supprimé\u00a0:',
                {
                    list: [
                        '**Refuser (RESTRICT)**\u00a0: la suppression est refusée tant qu’un lien existe.',
                        '**Vider la clé (SET NULL)**\u00a0: le lien est vidé, l’enregistrement reste.',
                        '**Supprimer aussi (CASCADE)**\u00a0: les enregistrements liés sont supprimés.'
                    ]
                },
                {
                    note: 'Dans une table existante, une nouvelle clé ne peut pas être obligatoire tout de suite. Enregistrez-la, remplissez-la, puis rendez-la obligatoire.'
                }
            ]
        },
        {
            id: 'geometry',
            title: 'Géométries et projections',
            blocks: [
                '**Forme** fixe ce que le champ accepte\u00a0: point, ligne, polygone, ou une collection qui les mêle. Les trois premières acceptent aussi leur version multiple, comme `MultiPoint`.',
                '**Projection** indique le système de coordonnées des données, par son code EPSG. WGS 84 (`4326`) est celui du GPS, en longitude et latitude. Lambert-93 (`2154`) est celui de la France métropolitaine, en mètres.',
                'Choisissez la projection de vos données. Amer garde les coordonnées telles qu’elles sont données.',
                {
                    note: 'Changer la projection d’un champ existant ne convertit pas ses coordonnées. Le changement sert à corriger une déclaration fausse.'
                }
            ]
        },
        {
            id: 'delete',
            title: 'Renommer et supprimer',
            blocks: [
                'Le menu à trois points propose **Renommer**, **Dupliquer** et **Supprimer**. Il est sur la ligne de chaque table de la page **Tables**, et en tête de la table sur ses onglets **Données**, **Structure** et **Diffusion**. Le nom se change aussi dans l’onglet **Structure**.',
                'Une table d’un composant se duplique seulement. Une table nommée par une fonction, ou qu’une copie est en train de remplir, n’est ni renommée ni supprimée\u00a0: la fenêtre dit pourquoi.',
                'Renommer une table change son adresse dans l’API. L’ancienne et la nouvelle sont montrées avant la confirmation. Les applications qui lisent l’ancienne adresse cessent de fonctionner, sauf si elles utilisent une version figée de l’API.',
                'Supprimer une table supprime ses enregistrements. Si elle en contient, son nom est demandé pour confirmer.',
                {
                    note: 'Une suppression ne s’annule pas. Seule la restauration d’une archive permet de revenir en arrière, pour toute l’instance.'
                }
            ]
        }
    ]
} as const satisfies Chapter
