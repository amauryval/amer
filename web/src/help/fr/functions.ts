import type { Chapter } from '../types'

export default {
    id: 'functions',
    title: 'Fonctions',
    sections: [
        {
            id: 'overview',
            title: 'À quoi sert une fonction',
            blocks: [
                'La description d’une fonction vient du projet. Vous pouvez chercher une fonction par son nom ou par sa description.',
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
            id: 'analysis',
            title: 'Calculer sur beaucoup de données',
            blocks: [
                'Une fonction peut confier un calcul à DuckDB, le moteur d’analyse d’Amer : des totaux, des moyennes ou des jointures sur de nombreux enregistrements, sur un fichier de données, ou sur les deux à la fois.',
                'Le développeur choisit les enregistrements et les fichiers, puis pose sa question en SQL avec `app.Analyze`. DuckDB répond et ne garde rien : les données restent dans SQLite et dans les fichiers.',
                {
                    note: 'Chaque visiteur a deux calculs à la fois, sans attendre ceux des autres, jusqu’à huit en tout. Chacun charge en entier les fichiers qu’il nomme. Le code n’y insère jamais un texte ni une projection venus d’un visiteur.'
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
