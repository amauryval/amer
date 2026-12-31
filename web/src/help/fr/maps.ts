import type { Chapter } from '../types'

export default {
    id: 'maps',
    title: 'Cartes',
    sections: [
        {
            id: 'overview',
            title: 'Voir les enregistrements sur une carte',
            blocks: [
                'Une table qui a un champ géométrie s’affiche en **Liste** ou en **Carte**. Les filtres sont les mêmes dans les deux. Si la table a plusieurs champs géométrie, choisissez celui à montrer.',
                'La carte montre tous les enregistrements qui ont une géométrie. De loin, un polygone reste une surface et une ligne reste une ligne. Les points qui se superposent sont réunis en un seul, qui porte leur nombre. Les surfaces et les lignes trop petites pour être distinguées sont réunies aussi, sans nombre affiché. Cliquez sur des objets réunis pour zoomer.',
                'Un clic sur un objet montre ses premiers champs. **Ouvrir la fiche** mène à son formulaire.'
            ]
        },
        {
            id: 'tiles',
            title: 'Utiliser les cartes ailleurs',
            blocks: [
                'Un champ géométrie se lit aussi en tuiles vectorielles. Les lit qui a le droit de lire la table et le champ : les règles sont celles de la liste, et un enregistrement absent de la liste l’est aussi des tuiles.',
                'La page **API** donne pour chaque champ géométrie une adresse **Tuiles (TileJSON)**, à donner telle quelle à une carte web ou à QGIS. Les filtres et la recherche de la liste peuvent être ajoutés à cette adresse.',
                'Les objets ne portent que leur identifiant. Ajoutez `fields=` suivi de noms de champs, séparés par des virgules, pour qu’ils en portent d’autres : textes, nombres, booléens, dates et relations simples. Des objets réunis en un seul ne portent que leur nombre.',
                'Une carte reçoit toujours les tuiles en projection Web Mercator, quelle que soit la projection du champ.'
            ]
        },
        {
            id: 'draw',
            title: 'Créer une géométrie',
            blocks: [
                {
                    steps: [
                        'Ouvrez un enregistrement, puis **Éditer sur la carte** sur le champ géométrie.',
                        'Choisissez un outil\u00a0: point, ligne, polygone ou trou.',
                        'Placez les points un à un, puis **Terminer**.',
                        'Enregistrez la fiche.'
                    ]
                },
                '**Agrandir la carte** la montre en plein écran, avec les outils, **Enregistrer** (`Ctrl+S` ou `⌘+S`) et **Annuler les modifications**. Après l’un ou l’autre, la carte reste agrandie, au même endroit. `Échap` ou **Réduire la carte** ramène au formulaire.',
                'Agrandir ou réduire la carte conserve le dessin et les étapes d’**Annuler** et **Rétablir**. Un tracé commencé se termine ou s’abandonne avant d’enregistrer.',
                'Les outils proposés dépendent de la forme du champ. Une forme dessinée à côté d’une autre s’y ajoute\u00a0: un point et un second point donnent un `MultiPoint`. Dans une collection, chaque forme devient un objet de plus.',
                { note: 'Rien n’est gardé avant l’enregistrement de la fiche.' }
            ]
        },
        {
            id: 'change',
            title: 'Modifier une géométrie',
            blocks: [
                {
                    list: [
                        'Déplacer un sommet\u00a0: glissez-le.',
                        'Ajouter un sommet\u00a0: glissez le milieu d’une arête.',
                        'Retirer un sommet\u00a0: choisissez-le, puis **Retirer le sommet choisi**. Un clic droit fait de même.',
                        'Retirer une partie ou un trou\u00a0: choisissez un de ses sommets, puis **Retirer la partie du sommet choisi**.',
                        '**Annuler** et **Rétablir** reprennent les changements un à un. **Effacer** vide la géométrie.'
                    ]
                },
                'Sur la carte, `Entrée` termine un tracé, `Échap` l’abandonne et `Retour arrière` retire le dernier point.'
            ]
        },
        {
            id: 'snap',
            title: 'Accrochage',
            blocks: [
                'Quand l’accrochage est actif, un point placé près d’un sommet ou d’une arête prend exactement sa position. Il s’applique aux autres enregistrements affichés et à la géométrie en cours.',
                'Au-delà de 2 000 enregistrements en vue, l’accrochage est suspendu\u00a0: zoomez pour le retrouver.'
            ]
        },
        {
            id: 'topology',
            title: 'Édition topologique',
            blocks: [
                'Des zones voisines partagent souvent une limite. Avec **Édition topologique**, un sommet partagé change dans tous les enregistrements qui l’ont\u00a0: la limite reste commune, sans vide ni recouvrement.',
                'Les sommets partagés sont marqués sur la carte et leur nombre est affiché. Deux sommets sont partagés s’ils ont exactement les mêmes coordonnées. Pour lier deux zones, accrochez un sommet de l’une à celui de l’autre.',
                'La fiche indique combien d’autres enregistrements seront modifiés, 99 au plus. Tous sont enregistrés ensemble, ou aucun si l’un d’eux a changé entre-temps.',
                {
                    note: 'L’option est coupée à l’ouverture de la carte. Sans elle, seul l’enregistrement ouvert est modifié.'
                }
            ]
        },
        {
            id: 'text',
            title: 'GeoJSON et WKT',
            blocks: [
                'Le texte sous la carte est la géométrie au format GeoJSON. Vous pouvez y coller du GeoJSON ou du WKT, qui est converti. **Copier la géométrie** la donne en GeoJSON ou en WKT.',
                'Les coordonnées s’écrivent dans la projection du champ, x avant y\u00a0: la longitude avant la latitude en WGS 84. Une altitude peut suivre. Elle est gardée, mais la carte ne la montre pas.',
                'Dans certaines projections, la carte ne permet pas de créer une nouvelle géométrie. Le texte reste modifiable.'
            ]
        },
        {
            id: 'measures',
            title: 'Mesures',
            blocks: [
                '**Informations sur la géométrie** affiche la position d’un point, la longueur d’une ligne, la surface et le périmètre d’un polygone, ainsi que le nombre de sommets.',
                'Les mesures sont calculées au sol, en tenant compte de la forme de la Terre. Elles peuvent différer un peu d’un calcul fait dans la projection. Elles ne sont pas enregistrées.'
            ]
        },
        {
            id: 'background',
            title: 'Fond de carte',
            blocks: [
                'Le fond se choisit dans **Réglages**, partie **Cartes**. Il vient d’un fournisseur extérieur, qui voit l’adresse de votre appareil et le lieu regardé. **Aucun** affiche les géométries sur un fond uni.'
            ]
        }
    ]
} as const satisfies Chapter
