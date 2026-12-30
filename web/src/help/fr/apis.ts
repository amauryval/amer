import type { Chapter } from '../types'

export default {
    id: 'apis',
    title: 'API',
    sections: [
        {
            id: 'overview',
            title: 'Les adresses de vos données',
            blocks: [
                'Cette page donne les adresses que vos applications utilisent. L’API principale sert toutes les tables dont l’API est activée.',
                'Chaque adresse se copie en entier. **Description (openapi.json)** est un fichier que les outils de développement savent lire. **Tuiles (TileJSON)** montre un champ géométrie sur une carte web ou dans QGIS.'
            ]
        },
        {
            id: 'tree',
            title: 'Tout voir d’un coup',
            blocks: [
                'Le bouton à côté de la liste passe à la vue en arbre\u00a0: les API, leurs versions, les tables que chacune sert, ce qu’elle permet et qui peut les lire. Rien ne s’y modifie, et chaque ligne mène à sa page.',
                'En haut, chaque compte mène au premier point à regarder\u00a0: une version dépréciée encore utilisée, une version ou une API jamais utilisée, une table que personne ne peut lire.'
            ]
        },
        {
            id: 'allowed',
            title: 'Limiter les opérations',
            blocks: [
                'Pour chaque table, vous choisissez ce que l’API permet\u00a0: lire, créer, modifier, supprimer.',
                {
                    note: 'Ces cases retirent des possibilités, elles n’en donnent pas. Les droits réglés dans l’onglet **Diffusion** s’appliquent toujours.'
                }
            ]
        },
        {
            id: 'versions',
            title: 'Versions',
            blocks: [
                'La version actuelle suit vos tables\u00a0: renommer un champ change ce qu’elle donne. Une application déjà installée peut alors cesser de fonctionner.',
                'Une version figée garde les noms d’un moment donné. L’application continue de la lire pendant que vous changez les tables.',
                {
                    steps: [
                        'Avant un changement qui gênerait une application, passez à la version suivante avec le bouton jaune de la page.',
                        'Confirmez\u00a0: l’ancienne version garde les tables et les champs actuels.',
                        'Faites vos changements. Ils n’apparaissent que dans la nouvelle version.'
                    ]
                },
                {
                    note: 'Une version figée garde les noms, pas les données. Une table ou un champ qu’elle sert ne peut pas être supprimé\u00a0: retirez-le d’abord de la version, ou supprimez la version.'
                }
            ]
        },
        {
            id: 'retire',
            title: 'Retirer une ancienne version',
            blocks: [
                'La page indique le dernier usage de chaque version.',
                {
                    list: [
                        '**Déprécier**\u00a0: la version fonctionne encore et annonce sa fin aux applications.',
                        '**Éteinte**\u00a0: elle ne répond plus, mais peut être rallumée.',
                        '**Supprimer**\u00a0: elle ne répond plus et son numéro n’est jamais redonné.'
                    ]
                }
            ]
        },
        {
            id: 'named',
            title: 'Plusieurs API',
            blocks: [
                '**Nouvelle API** crée une API à part, avec son nom, ses tables et ses champs. Elle sert à donner à une application ce dont elle a besoin, et rien d’autre. Les droits restent ceux des tables.',
                {
                    note: 'Renommer une API change toutes ses adresses, celles de ses anciennes versions comprises. Les anciennes adresses cessent aussitôt de répondre.'
                }
            ]
        }
    ]
} as const satisfies Chapter
