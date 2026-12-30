import type { Chapter } from '../types'

export default {
    id: 'functions',
    title: 'Fonctions',
    sections: [
        {
            id: 'overview',
            title: 'À quoi sert une fonction',
            blocks: [
                'Une fonction est une adresse propre à votre projet, écrite en Go par un développeur. Elle fait ce que les tables ne font pas seules\u00a0: recevoir un formulaire de contact, calculer un total, réserver un enregistrement à son auteur.',
                'Cette page ne crée pas de fonction. Elle décide qui peut appeler celles du projet. Elle est vide si le projet n’en déclare aucune.'
            ]
        },
        {
            id: 'access',
            title: 'Choisir qui peut l’appeler',
            blocks: [
                {
                    list: [
                        '**L’administrateur seul**\u00a0: le réglage de départ.',
                        '**Des rôles**\u00a0: les personnes qui ont l’un des rôles choisis.',
                        '**Toute personne connectée**, avec ou sans rôle.',
                        '**Tout le monde**, sans connexion.'
                    ]
                },
                {
                    note: 'Les droits des tables ne s’appliquent pas à une fonction\u00a0: elle donne ce que son code décide. Vérifiez ce qu’elle renvoie avant de l’ouvrir.'
                }
            ]
        },
        {
            id: 'missing',
            title: 'Fonction absente',
            blocks: [
                '**Absente de ce programme** signale une fonction réglée ici mais que le programme en cours ne contient plus. Vous pouvez seulement la réserver à l’administrateur.'
            ]
        }
    ]
} as const satisfies Chapter
