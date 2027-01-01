import type { Chapter } from '../types'

export default {
    id: 'start',
    title: 'Prise en main',
    sections: [
        {
            id: 'overview',
            title: 'À quoi sert Amer',
            blocks: [
                'Amer est un serveur de données. Vous y créez des tables, vous choisissez qui peut les lire ou les modifier, et une API donne ces données à vos sites et applications.',
                'Une API est un ensemble d’adresses qu’un programme appelle pour lire ou écrire des données. Celle d’Amer suit vos tables\u00a0: il n’y a pas de code à écrire pour l’obtenir.',
                'L’administration sert à définir les tables, à gérer leurs données et à surveiller l’instance. Une instance est un serveur Amer avec ses propres données.'
            ]
        },
        {
            id: 'first-table',
            title: 'Créer et servir une première table',
            blocks: [
                {
                    steps: [
                        'Ouvrez **Tables**, puis **Créer une table**.',
                        'Donnez un nom à la table, ajoutez ses champs et enregistrez.',
                        'Dans l’onglet **Données**, créez un enregistrement.',
                        'Dans l’onglet **Diffusion**, activez **Servir cette table par l’API**, choisissez qui peut la lire et enregistrez.',
                        'Ouvrez **API** pour copier les adresses à utiliser dans votre application.'
                    ]
                },
                {
                    note: 'Une nouvelle table n’est lue que par l’administrateur, tant que l’API n’est pas activée pour elle.'
                }
            ]
        },
        {
            id: 'navigation',
            title: 'Se déplacer',
            blocks: [
                {
                    list: [
                        'Le panneau de gauche mène aux pages. Le bouton en haut à gauche le réduit à ses icônes.',
                        '**Rechercher**, ou `Ctrl K`, trouve une table, une fonction ou une page par une partie de son nom. Pour une table, choisissez ses données, sa structure ou sa diffusion.',
                        'Le bouton **Aide** ouvre la documentation de la page affichée.',
                        'La version, en bas du panneau, ouvre le **Changelog**, en anglais\u00a0: ce que chaque version d’Amer apporte.'
                    ]
                },
                'L’administration s’utilise aussi sur tablette et sur téléphone.'
            ]
        },
        {
            id: 'state',
            title: 'Lire la page État',
            blocks: [
                '**La veille** indique si tout va bien, ou ce qui demande votre attention, avec un lien vers la page concernée\u00a0: une tâche échouée, une archive manquante, une migration à rapporter.',
                '**Ce qui est ouvert** donne le nombre de tables servies et celles que le public peut lire.',
                '**Stockage** et **Temps réel** donnent la taille de la base, le rythme des écritures et le nombre de connexions ouvertes.'
            ]
        },
        {
            id: 'access',
            title: 'Les marques d’accès',
            blocks: [
                'Chaque table et chaque fonction porte une marque qui dit qui y a accès.',
                {
                    list: [
                        '**Fermée**\u00a0: l’administrateur seul.',
                        '**Réservée**\u00a0: certains rôles, ou les personnes connectées.',
                        '**Publique**\u00a0: tout le monde, sans connexion.'
                    ]
                }
            ]
        }
    ]
} as const satisfies Chapter
