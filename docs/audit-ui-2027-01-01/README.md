# Amer · Audit UI et UX du 1er janvier 2027

**Commencer par les en-têtes et les réglages.** À 640 px, on peut saisir des données sans pouvoir lire le nom de la table. À 360 px, une sauvegarde refusée peut laisser exactement la même vue à l’écran. Ces deux cas touchent directement la capacité à vérifier son travail.

Les identifiants sont conservés comme références historiques. Les recommandations mises en œuvre sont retirées du [registre de suivi](../../spec/findings.md). Les priorités proposées tiennent compte du risque d’erreur, du nombre de parcours concernés et de la possibilité de se rattraper. La fréquence réelle reste à mesurer.

## P1 · Savoir sur quoi on agit et si l’action a abouti

| Table à 640 px | Réglages après refus à 360 px | Accès refusé à 360 px |
| --- | --- | --- |
| ![Le nom disparaît devant le bouton de création](640long.png) | ![Le bouton reste actif et l’erreur se trouve plus bas](invalid.png) | ![La seule issue est une icône de sortie](denied.png) |

### TODO-A7 · Réserver la place du nom avant de disposer les actions

Ouvrir les données de `inventaire_des_collections_municipales_2026` avec le volet de navigation déployé. À 640 px, le volet occupe 224 px. Dans les 416 px restants, le nom dispose de **10 px dans le bandeau et de 0 px dans la fiche**. Le problème réapparaît quand la liste latérale des tables rejoint la mise en page.

| Largeur de fenêtre en px | 360 | 640 | 768 | 1 024 |
| --- | ---: | ---: | ---: | ---: |
| Largeur du nom dans le bandeau | 168 | 10 | 121 | 329 |
| Largeur du nom dans la fiche | 158 | 0 | 53 | 25 |

Dans [AppHeader](../../web/src/components/shell/AppHeader.vue), réduire la recherche à la loupe dès que le titre manque de place. Dans [TableHead](../../web/src/components/TableHead.vue), placer les actions sur une seconde ligne en fonction de la largeur du panneau. Pour les noms longs, garder le début et la fin ou permettre de déplier le nom au toucher.

**Recette.** Alterner entre deux tables suffixées 2025 et 2026 à 639, 640, 768, 1 023 et 1 024 px. Identifier la bonne année avant de créer une ligne, avec le volet ouvert puis réduit. Vérifier également l’aide ouverte et le défilement interne de la grille.

### IMP-A4 et IMP-A5 · Rendre les réglages prévisibles

- **Erreur hors écran.** Dans Réglages à 360 × 640, saisir « abc » dans le nombre de demandes, remonter puis enregistrer. Le focus reste sur le bouton. Le champ invalide commence à 971 px du haut. Dans [SettingsView](../../web/src/views/settings/SettingsView.vue), après validation, rendre visible le premier champ invalide, lui donner le focus et associer son message. Garder les autres saisies. Vérifier au clavier puis au toucher que le champ et le motif sont lisibles ensemble.
- **Valeur remplacée.** Partir de 120 demandes par minute. Désactiver puis réactiver « Limiter les demandes » dans le même brouillon donne 300. La fonction `limit` réapplique la valeur par défaut. Conserver la dernière valeur saisie pendant l’édition et proposer 300 lors d’une première activation sans valeur. Vérifier que l’aller-retour depuis 120 rétablit 120 et que l’enregistrement en position désactivée envoie toujours zéro.

### TODO-A8 · Nommer les actions principales au toucher

Sur téléphone, le même « + » crée une table dans Schéma et un enregistrement dans Données. Les libellés accessibles existent, mais le texte est masqué. Afficher « Créer une table » et « Ajouter une ligne » dans les vues compactes, en harmonisant le vocabulaire avec le formulaire et l’aide. Utiliser la place dégagée par TODO-A7. Dans l’écran d’accès refusé, afficher « Se déconnecter » sous le message.

**Recette.** À 360 px, vérifier la liste, la carte, le schéma et le refus d’accès sans survol. Chaque action doit annoncer son résultat avant le premier appui. Conserver le nom accessible et le bouton compact du menu de compte.

## P2 · Vérifier les conséquences d’une action

| Données | Export | Archives |
| --- | --- | --- |
| ![Deux colonnes visibles, la date est hors cadre](360records-livres.png) | ![Le pied fixe contient uniquement les actions](export.png) | ![L’action locale côtoie le risque de perte du serveur](360archives.png) |

| Parcours | Constat et proposition | Critère de réussite |
| --- | --- | --- |
| IMP-A6 · Structure, diffusion et API | Les formulaires masquent le badge de modification sur mobile. Le statut de diffusion suit déjà le brouillon. Garder « Non enregistré » près du statut, y compris dans le panneau du schéma et les versions d’API. | Activer la lecture publique à 360 px. Distinguer ce qui est préparé de ce qui est en vigueur, puis voir le repère disparaître après annulation ou succès. |
| IMP-A7 · État et archives | La veille distingue deux risques. Dans Archives, le seul bouton proposé crée une copie locale. Ajouter à l’alerte « Aucun stockage n’est réglé » un lien vers le [paragraphe existant](../../web/src/help/fr/archives.ts) sur la configuration du serveur. | Après la première archive locale, comprendre pourquoi l’alerte persiste et atteindre les instructions en un geste. |
| IMP-A8 · Grilles de données et de fichiers | Sur téléphone, les deux premières colonnes remplissent exactement la zone visible. « Créé le » se découvre en faisant défiler. Dans [DataTable](../../web/src/components/table/DataTable.vue), montrer une ombre à droite tant que des colonnes restent à lire. | Vérifier le début, le milieu et la fin du défilement, puis masquer des colonnes. L’indice disparaît quand tout tient. |
| IMP-A9 · Export | Dans la fenêtre mobile, les options CSV repoussent la liste des champs sous le pied fixe. Y reprendre une synthèse courte, par exemple « 12 lignes filtrées · 4 champs ». | Changer le filtre appliqué et les champs. Le résumé suit le choix, signale le calcul en cours et évite un total trompeur si le comptage échoue. |
| IMP-A10 · Import et conversion | [CopyReportPanel](../../web/src/views/table-copy/CopyReportPanel.vue) regroupe les refus avec des exemples. Quand une cause désigne une colonne, proposer « Corriger cette colonne » puis un retour au bilan. | Dans un fichier de 40 colonnes, atteindre la colonne fautive sans la rechercher, corriger son type et retrouver les nouveaux totaux. |
| IMP-A11 · Édition cartographique | [EditToolbar](../../web/src/views/records/map/edit/EditToolbar.vue) marque l’outil sélectionné. [EditMap](../../web/src/views/records/map/edit/EditMap.vue) donne la même consigne de dessin pour plusieurs outils. Y intégrer le nom actif, par exemple « Tracer un trou ». | Sur un polygone, distinguer ajout de contour et découpe avant de poser un sommet, y compris en plein écran. |

## P3 · Accélérer la navigation

- **IMP-A12 · Recherche.** Ctrl+K puis « livres » ouvre les données. Ajouter au résultat deux destinations secondaires, Structure et Diffusion. Garder Entrée pour les données et rendre les autres choix accessibles au clavier et au toucher. Vérifier que le retour conserve le contexte et que les brouillons restent protégés. [Construction des résultats](../../web/src/components/shell/searchResults.ts)
- **IMP-A13 · Navigation par titres.** Axe relève un passage de h1 à h3 dans les états vides de Fonctions, Tâches et Migrations et sur la première carte du Schéma aux trois largeurs. Adapter le niveau au parent dans [EmptyState](../../web/src/components/EmptyState.vue) et [TableCard](../../web/src/views/diagram/TableCard.vue). Vérifier aussi un état vide sous un h2, comme Archives, pour préserver sa hiérarchie. Dans les états vides, conserver les explications sur les opérations à faire dans le projet.
- **IMP-A14 · Documentation et historique.** À 360 px, le sommaire occupe le premier écran. Le choix de « Prise en main » amène bien au chapitre. Ajouter un retour « Sommaire » qui conserve la recherche. Dans le changelog, proposer « Jump to installed version » quand la version installée figure dans la liste. Vérifier le retour au clavier et l’absence du raccourci sur une version de développement.

## Portée et limites

Build de production Vue de `f9294af` chargé dans Chromium avec des réponses API simulées, deux tables, deux enregistrements dans la liste testée et une API principale. Les captures sont réduites à 72 % de la taille CSS. Les mesures proviennent du navigateur.

- **42 contrôles de rendu avec axe-core** sur 14 vues à 360, 768 et 1 440 px de large, hauteur 800 px. Thème clair aux deux extrêmes, sombre à 768 px. État, données, création d’enregistrement, structure, diffusion, API, fonctions, tâches, archives, réglages, migrations, documentation, changelog et schéma. La largeur du document reste égale à la fenêtre dans ces cas. Le seul signal automatique relevé concerne les niveaux de titres.
- **Essais complémentaires** sur les noms longs, la recherche clavier, l’ouverture et la fermeture de l’export par Échap, la documentation, les réglages, la connexion, l’accès refusé et le serveur indisponible. Préserver la veille avec liens, la distinction des droits par forme et texte, le pied fixe de l’export et le retour du focus après fermeture.
- **Revue de code** pour le dessin, les fichiers, la conversion, les versions figées et les états de modification. Les propositions associées restent à éprouver sur données réelles. Les tâches et migrations ont été affichées à vide. Aucune restauration, publication ou authentification externe exécutée. Les tailles simulées restent à compléter par des essais sur appareils tactiles, avec lecteur d’écran et avec des utilisateurs.
