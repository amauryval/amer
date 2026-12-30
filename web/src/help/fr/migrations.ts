import type { Chapter } from '../types'

export default {
    id: 'migrations',
    title: 'Migrations',
    sections: [
        {
            id: 'overview',
            title: 'À quoi servent les migrations',
            blocks: [
                'Une migration est un fichier SQL qui décrit un changement de structure. Rangées avec le code de l’application, les migrations donnent la même structure à toutes ses instances\u00a0: développement, test et production.',
                'Si vous n’avez qu’une instance, vous pouvez vous en passer. Tant qu’aucune n’est donnée, la page reste vide.'
            ]
        },
        {
            id: 'apply',
            title: 'Comment elles s’appliquent',
            blocks: [
                'Les migrations nouvelles sont appliquées au démarrage du serveur, toutes ensemble. En cas d’erreur, rien n’est changé et le serveur ne démarre pas\u00a0: son journal indique le fichier en cause.',
                'Une archive est faite avant, si la base contient déjà des tables.'
            ]
        },
        {
            id: 'bring',
            title: 'Rapporter un changement fait ici',
            blocks: [
                'Un changement de structure fait dans l’administration crée lui aussi une migration. Si elle n’est pas dans le code de l’application, elle apparaît sous **À rapporter dans le dépôt**.',
                {
                    steps: [
                        'Téléchargez le fichier.',
                        'Ajoutez-le au dossier des migrations de l’application, sans changer son nom ni son contenu.',
                        'Livrez l’application.'
                    ]
                },
                {
                    note: 'Tant qu’une migration n’est pas rapportée, la prochaine mise à jour qui en apporte de nouvelles s’arrête.'
                }
            ]
        },
        {
            id: 'gather',
            title: 'Regrouper',
            blocks: [
                '**Regrouper jusqu’ici** réunit les dernières migrations en un seul fichier. Cette action est proposée là où les fichiers sont écrits directement, en général en développement.',
                { note: 'Ne regroupez pas des migrations déjà appliquées par une autre instance.' }
            ]
        }
    ]
} as const satisfies Chapter
