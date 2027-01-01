import type { Chapter } from '../types'

export default {
    id: 'jobs',
    title: 'Tâches',
    sections: [
        {
            id: 'overview',
            title: 'Les travaux de fond',
            blocks: [
                'Une tâche est un travail que le serveur fait à heure fixe ou à la demande. Celles du projet sont écrites en Go par un développeur. Amer y ajoute les siennes\u00a0: l’archivage et la restauration.',
                'La page montre pour chacune quand elle se lance, sa prochaine heure et le résultat de sa dernière exécution.'
            ]
        },
        {
            id: 'run',
            title: 'Lancer et arrêter',
            blocks: [
                'Lancez une tâche avec son bouton. Son avancement s’affiche. L’arrêt demande une confirmation et peut prendre un moment\u00a0: la tâche s’arrête dès qu’elle le peut.',
                'Une tâche déjà en cours ne peut pas être lancée une seconde fois.'
            ]
        },
        {
            id: 'failed',
            title: 'Après un échec',
            blocks: [
                '**Dernières exécutions** donne la date, la durée, la dernière étape, l’avancement final et le bilan fourni par la tâche, quand il est renseigné. Une exécution en échec affiche aussi son erreur. Corrigez la cause, puis relancez la tâche. La page **État** signale aussi une tâche dont la dernière exécution a échoué.'
            ]
        }
    ]
} as const satisfies Chapter
