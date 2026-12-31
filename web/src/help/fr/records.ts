import type { Chapter } from '../types'

export default {
    id: 'records',
    title: 'Données',
    sections: [
        {
            id: 'overview',
            title: 'Les enregistrements',
            blocks: [
                'L’onglet **Données** liste les enregistrements d’une table, le plus récent en premier. Il permet de les créer, de les modifier et de les supprimer.',
                'Dans l’administration, vous voyez tous les enregistrements et tous les champs, quels que soient les droits donnés aux autres.'
            ]
        },
        {
            id: 'edit',
            title: 'Créer, modifier, supprimer',
            blocks: [
                {
                    steps: [
                        'Choisissez **Créer un enregistrement**, ou ouvrez une ligne de la liste.',
                        'Remplissez les champs. Ceux qui sont obligatoires sont signalés.',
                        'Enregistrez.'
                    ]
                },
                'À la création, un champ laissé vide prend sa valeur par défaut. Un problème s’affiche sous le champ concerné.',
                'La suppression est refusée si un autre enregistrement pointe vers celui-ci avec la règle **Refuser (RESTRICT)**.'
            ]
        },
        {
            id: 'conflict',
            title: 'Modification au même moment',
            blocks: [
                'Si l’enregistrement a changé pendant votre saisie, rien n’est écrasé. Une fenêtre compare, champ par champ, la valeur en place et la vôtre.',
                {
                    list: [
                        '**Garder ma saisie**\u00a0: vos valeurs sont enregistrées par-dessus celles en place.',
                        '**Prendre l’enregistrement tel qu’il est**\u00a0: votre saisie est abandonnée.'
                    ]
                }
            ]
        },
        {
            id: 'filter',
            title: 'Trier et filtrer',
            blocks: [
                'Le titre d’une colonne trie la liste\u00a0: croissant, décroissant, puis l’ordre d’origine. Les clés étrangères, les fichiers et les données structurées ne se trient pas.',
                '**Filtrer** ajoute une condition\u00a0: un champ, un critère et une valeur. Plusieurs conditions s’appliquent ensemble.',
                'Le tri et les filtres sont dans l’adresse de la page. Copiez-la pour retrouver ou partager la même vue.'
            ]
        },
        {
            id: 'columns',
            title: 'Colonnes',
            blocks: [
                '**Choisir les colonnes** affiche ou masque des colonnes. Leur largeur se règle en glissant leur bord. Ces choix sont gardés sur votre appareil, pour chaque table.'
            ]
        },
        {
            id: 'export',
            title: 'Exporter',
            blocks: [
                '**Exporter**, sur la liste ou dans le menu de la table, donne ses enregistrements dans un fichier\u00a0: CSV pour un tableur, GeoJSON pour une carte (si la table a une géométrie), Parquet pour l’analyse.',
                'On y choisit les champs, la projection des géométries par son code EPSG, et si les filtres et le tri de la liste s’appliquent. Le navigateur télécharge le fichier\u00a0: un fichier interrompu y est signalé comme échoué.'
            ]
        },
        {
            id: 'files',
            title: 'Fichiers et liens',
            blocks: [
                'Un champ fichier accepte un fichier de votre appareil, un fichier déjà envoyé ou un lien, selon les réglages du champ. La fenêtre d’ajout indique les genres et la taille acceptés.',
                '**Privé** empêche les visiteurs d’ouvrir un fichier, même si l’enregistrement qui le contient est public.',
                'Un fichier CSV, Parquet ou GeoParquet a en plus **Voir les données**, qui l’ouvre comme un tableau.',
                { note: 'Attendez la fin d’un envoi avant d’enregistrer.' }
            ]
        }
    ]
} as const satisfies Chapter
