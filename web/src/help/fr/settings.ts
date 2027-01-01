import type { Chapter } from '../types'

export default {
    id: 'settings',
    title: 'Réglages',
    sections: [
        {
            id: 'overview',
            title: 'Régler l’instance',
            blocks: [
                'Les changements s’appliquent sans redémarrage. Le fond de carte change au prochain chargement de la page. La conservation des archives prend effet à la prochaine rotation.',
                'Les secrets et ce qui est nécessaire au démarrage, comme la connexion ou le stockage des archives, restent dans la configuration du serveur.'
            ]
        },
        {
            id: 'values',
            title: 'Les réglages',
            blocks: [
                {
                    list: [
                        '**Taille maximale d’un fichier**\u00a0: le plus gros fichier qu’on peut envoyer.',
                        '**Cadence des archives**\u00a0: le nombre de jours entre deux archives, et l’heure. L’heure est celle du serveur.',
                        '**Limiter les demandes générales**\u00a0: le nombre de demandes par minute permis à une même adresse. Au-delà, elle doit attendre.',
                        '**Limites par adresse** — tuiles, exports et connexions temps réel. Elles s’appliquent séparément de la limite générale.',
                        'Ajustez aussi la conservation des archives, des fichiers sans référence et de l’historique des tâches.',
                        'Depuis une carte, enregistrez une position de départ. Elle sert lorsque la carte ne cadre aucune donnée et que son adresse ne contient pas de position.',
                        '**Fond de carte**\u00a0: l’image affichée sous les géométries.'
                    ]
                }
            ]
        },
        {
            id: 'limit',
            title: 'Choisir la limite de demandes',
            blocks: [
                'La limite protège le serveur d’un usage excessif. Plusieurs personnes derrière une même connexion, dans un bureau par exemple, partagent la même adresse\u00a0: augmentez la limite si elles sont bloquées.'
            ]
        }
    ]
} as const satisfies Chapter
