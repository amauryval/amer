import type { Chapter } from '../types'

export default {
    id: 'diagram',
    title: 'Schéma',
    sections: [
        {
            id: 'overview',
            title: 'Voir les tables et leurs liens',
            blocks: [
                'Le schéma montre une carte par table et une ligne par clé étrangère, avec `1` ou `N` à chaque bout.',
                'Le nom d’une carte ouvre la table.'
            ]
        },
        {
            id: 'move',
            title: 'Déplacer et zoomer',
            blocks: [
                {
                    list: [
                        'Déplacez une carte par son en-tête, ou avec les flèches du clavier.',
                        'Zoomez avec les boutons, ou avec `Ctrl` et la molette. **Tout voir** cadre l’ensemble.',
                        '**Ranger** replace toutes les cartes automatiquement.'
                    ]
                },
                'La place des cartes est gardée dans l’instance\u00a0: elle est la même sur tous les appareils.',
                { note: '**Ranger** remplace la disposition actuelle.' }
            ]
        },
        {
            id: 'edit',
            title: 'Créer une table ou une clé',
            blocks: [
                'Une table se crée et se modifie dans un panneau à côté du schéma, avec le même formulaire que dans **Tables**.',
                'Pour créer une clé étrangère, tirez la poignée d’une carte jusqu’à la table à référencer, puis enregistrez ses réglages. Un simple clic sur la poignée ouvre les mêmes réglages.'
            ]
        }
    ]
} as const satisfies Chapter
