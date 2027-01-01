import type { Chapter } from '../types'

export default {
    id: 'archives',
    title: 'Archives',
    sections: [
        {
            id: 'overview',
            title: 'Ce que contient une archive',
            blocks: [
                'Une archive est une copie complète de l’instance à un moment donné\u00a0: la base et les fichiers. Elle est faite automatiquement, chaque jour à 03:00 par défaut, et sans interrompre le service.',
                'Le haut de la page indique si vos données sont à l’abri.'
            ]
        },
        {
            id: 'storage',
            title: 'Copie hors du serveur',
            blocks: [
                'Sans stockage extérieur, les archives sont sur le même serveur que les données\u00a0: une panne du serveur peut faire perdre les deux.',
                'Le stockage se règle dans la configuration du serveur. Les archives y sont envoyées chiffrées.',
                {
                    note: 'Gardez la clé des archives ailleurs que sur le serveur. Sans elle, les copies ne peuvent pas être lues.'
                }
            ]
        },
        {
            id: 'make',
            title: 'Faire et garder une archive',
            blocks: [
                '**Faire une archive maintenant** est utile avant un changement important.',
                'Les anciennes archives sont retirées automatiquement. Pour les archives automatiques, la conservation par défaut garde la dernière de chacun des sept jours et des quatre semaines ayant une archive. Pour les autres, elle garde les cinq dernières. Modifiez la politique dans **Réglages**. En cas de baisse, un aperçu indique les copies qui pourraient être supprimées lors de la prochaine rotation.',
                'Épinglez une archive pour la garder sans limite de temps.'
            ]
        },
        {
            id: 'restore',
            title: 'Restaurer une archive',
            blocks: [
                {
                    steps: [
                        'Choisissez l’archive, puis **Restaurer**.',
                        'Lisez ce qui va se passer et écrivez le mot demandé.',
                        'Attendez\u00a0: le service est coupé un moment, puis la page se recharge.'
                    ]
                },
                'L’archive est vérifiée avant tout changement. Si elle est abîmée, rien n’est remplacé.',
                {
                    note: 'Tout ce qui a été écrit depuis cette archive est perdu, pour toute l’instance. Une archive de l’état actuel est faite d’abord et permet de revenir en arrière.'
                }
            ]
        }
    ]
} as const satisfies Chapter
