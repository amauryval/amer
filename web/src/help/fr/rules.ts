import type { Chapter } from '../types'

export default {
    id: 'rules',
    title: 'Diffusion et droits',
    sections: [
        {
            id: 'overview',
            title: 'Qui peut lire et écrire',
            blocks: [
                'L’onglet **Diffusion** décide de ce que l’API donne d’une table, et à qui. Tant que **Servir cette table par l’API** est désactivé, seul l’administrateur y a accès.',
                {
                    list: [
                        '**Le public**\u00a0: lit sans connexion les champs et les enregistrements que vous ouvrez. Il n’écrit jamais directement dans une table.',
                        '**Un rôle**\u00a0: lit toute la table, ou la lit et l’écrit.',
                        '**L’administrateur**\u00a0: a tous les droits.'
                    ]
                }
            ]
        },
        {
            id: 'public',
            title: 'Ouvrir une table au public',
            blocks: [
                {
                    steps: [
                        'Activez **Servir cette table par l’API**, puis la lecture par le public.',
                        'Cochez les **Champs publics**. Les autres ne sont jamais donnés.',
                        'Ajoutez au besoin un **Filtre de publication**, par exemple un champ `publie` à Oui.',
                        'Vérifiez avec **Voir la réponse au public**.',
                        'Enregistrez.'
                    ]
                },
                {
                    note: 'Sans filtre de publication, tous les enregistrements de la table sont publics.'
                }
            ]
        },
        {
            id: 'roles',
            title: 'Donner des droits à un rôle',
            blocks: [
                'Un rôle regroupe des personnes, par exemple `redaction`. Il se donne à une personne chez le fournisseur d’identité, le service qui gère les comptes et la connexion. Amer ne gère ni compte ni mot de passe.',
                {
                    steps: [
                        'Dans **Rôles**, écrivez le nom du rôle tel qu’il est chez le fournisseur.',
                        'Choisissez **Lire** ou **Lire et écrire**.',
                        'Ajoutez le rôle, puis enregistrez.'
                    ]
                },
                'Toutes les personnes d’un rôle voient les mêmes enregistrements et tous les champs. Pour réserver un enregistrement à son auteur, il faut une fonction écrite dans le projet.'
            ]
        },
        {
            id: 'realtime',
            title: 'Temps réel',
            blocks: [
                '**Prévenir les pages ouvertes** signale chaque changement de la table aux applications connectées, qui peuvent alors la relire. Chacun n’est prévenu que de ce qu’il a le droit de voir.'
            ]
        },
        {
            id: 'withdraw',
            title: 'Retirer un accès',
            blocks: [
                'Quand un changement retire un champ ou un droit, ce qui ne sera plus donné est listé avant la confirmation. Il s’applique dès l’enregistrement.'
            ]
        }
    ]
} as const satisfies Chapter
