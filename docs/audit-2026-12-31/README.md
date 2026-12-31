# Amer · Audit produit et technique du 31 décembre 2026

**Décision proposée.** Continuer les essais sur une instance isolée. Avant de confier à Amer des données irremplaçables, traiter les deux défauts de migration et de restauration, puis répéter une reprise complète sur un répertoire vierge. Le moteur dépasse localement son objectif de débit à 16 clients. La capacité de bout en bout reste à mesurer.

La revue porte sur le répertoire de travail basé sur `bb90091`, corrections du premier audit incluses. Les observations sont datées. Le [registre de suivi](../../spec/findings.md) centralise les actions. Aucun scénario de cette revue n’a utilisé les données métier de l’instance.

## 1. Intégrité et reprise

| Priorité | Preuve obtenue en environnement temporaire | Test à faire passer avant livraison |
| --- | --- | --- |
| Bloquant · BLK-2 | Une modification locale apportée à un fichier SQL déjà appliqué disparaît lors du regroupement de trois migrations. Le fichier produit reprend les textes enregistrés en base. [Regroupement](../../internal/store/gather.go) et [remplacement](../../internal/disk/dir.go). | Modifier un des trois fichiers après démarrage. Refuser avant toute suppression, conserver les trois fichiers octet pour octet et le journal en base. Vérifier aussi un regroupement sans modification. |
| Bloquant · BLK-3 | Annuler le contexte dans le rappel de progression de l’étape `replace` laisse le répertoire `restored` validé et retourne un succès. Le démarrage suivant applique le remplacement. La fenêtre est courte. Le test a exercé directement [Restore](../../internal/archives/restore.go), sans passer par le bouton. | Avant le point d’engagement, une annulation acceptée doit laisser la base et les fichiers en place. Après ce point, le planificateur doit refuser l’annulation. Vérifier aussi le chemin en ligne de commande. |
| Dette · TODO-3 | Vingt exécutions terminées plus une interrompue en laissent 21 dans le [stockage](../../internal/store/jobs.go). | Après plusieurs interruptions, conserver au plus vingt entrées par tâche et ne pas modifier les autres tâches. |

**En attendant**, conserver les migrations sous gestion de versions, vérifier le répertoire avant tout regroupement et effectuer les restaurations sur une copie isolée. Une fois le remplacement lancé, ne pas compter sur le bouton d’annulation. Vérifier le résultat avant de rouvrir les écritures.

Les archives contiennent la base et les fichiers référencés. La rotation maintient les dernières archives de sept jours et de quatre semaines disposant d’une sauvegarde nocturne, plus cinq autres archives. Les épingles sont exclues de ce décompte. Sans stockage distant, une perte du disque emporte aussi les archives. Le réglage initial est quotidien à 03 h, heure locale. Il ne garantit pas la fraîcheur de la dernière copie distante.

## 2. Architecture et maintenance

Le binaire Go embarque l’administration Vue. Une application peut aussi importer le paquet racine. [Le graphe des imports](../packages.md) et ses [tests](../packages_test.go) rendent les responsabilités vérifiables.

| Partie | Ce qui fonctionne | Conséquence pour le dimensionnement |
| --- | --- | --- |
| SQLite | [Un écrivain](../../internal/store/writer.go), groupes de 100 demandes au plus, point de sauvegarde par demande, vérification des références avant validation. | Les écritures partagent une file de 100 places. Le temps d’attente et les hooks s’ajoutent au temps de commit. Un traitement long sur l’écrivain retarde les suivants. |
| Lecture | Sur les quatre processeurs visibles, le [pool](../../internal/store/open.go) autorise 25 connexions ouvertes, dont 21 de capacité additionnelle pour les exports. | Les exports gardent une vue cohérente. Un long téléchargement peut prolonger la croissance du journal WAL. Mesurer le pic de disque avec écritures concurrentes. |
| Géographie et analyse | Les tuiles, les fichiers, les analyses et Parquet disposent de moteurs DuckDB distincts. Les tuiles lentes sont mises en cache, avec jusqu’à cinq secondes de décalage après écriture. | Les budgets se cumulent. L’extension spatiale doit être disponible pour le premier usage sur un serveur hors ligne. |
| Temps réel | Les signaux de changement sont regroupés par table et incitent à relire les données. Le client se réabonne à la reconnexion. | Les messages applicatifs ne constituent pas un journal rejouable. Prévoir une relecture après coupure quand une perte est inacceptable. |
| Déploiement | Une instance sert l’API, les fichiers, les traitements et l’administration. | Même domaine de panne. Pour une exigence de continuité, préciser la durée d’arrêt admissible et répéter la reprise avant de choisir une autre architecture. |

**Choix recommandé.** Garder la séparation SQLite et DuckDB tant que la charge réelle reste compatible. Les mesures ci-dessous ne justifient pas à elles seules une migration de base. Le point à suivre en priorité est l’attente de l’écrivain pendant une importation ou une évolution de schéma.

## 3. Sécurité défensive et confidentialité

Revue des contrôles déclarés, du code de configuration et des tests existants. Aucun test d’intrusion, aucune recherche de vulnérabilités et aucune inspection d’une production réelle. La présence des contrôles ne certifie pas leur efficacité dans un déploiement donné.

| Domaine | Éléments observés | Preuve à réunir pour l’instance cible |
| --- | --- | --- |
| Identité et droits | OIDC en production, connexion simulée conditionnée à la compilation. Le [contrat des routes fixes](../swagger.json) déclare 61 opérations sur 49 chemins, dont 39 administrateur, 15 régies par les règles et 7 publiques. | Consigner le fournisseur, les rôles et les décisions attendues par profil. Comparer les règles métier attendues à l’aperçu visiteur pour chaque table publiée. Le comptage Swagger ne vérifie pas les droits effectifs. |
| Navigateur et réseau | [Politique de contenu de l’admin](../../internal/api/admin.go), contrôle de l’origine et configuration des proxys de confiance. Quota initial de 300 requêtes par minute par adresse pour les requêtes comptées. | Valider le HTTPS, le préfixe, les URL de retour et l’attribution des quotas dans l’environnement final. Les essais UI ont utilisé des réponses simulées. |
| Cartographie | [Le fond par défaut](../../internal/settings/mapstyle.go) utilise OpenFreeMap. Le choix du fournisseur engage les données de localisation visibles par celui-ci. | Pour les cartes confidentielles, sélectionner un fond maîtrisé ou désactiver le fond. Documenter les flux sortants, extension spatiale comprise. |
| Sauvegardes | Le stockage distant reçoit une copie chiffrée. Les archives locales, la base et les contenus restent à protéger sur l’hôte. | Vérifier les droits du volume, la conservation séparée de la clé et la restauration depuis le seul stockage distant. |
| Livraison | La [CI](../../.github/workflows/tests.yml) prévoit lint, contrôle des dépendances et tests. La publication du module est un [workflow manuel](../../.github/workflows/publish_module.yml). | Rattacher le résultat des contrôles au commit effectivement publié. La passe locale n’a pas réévalué les dépendances. |

## 4. Capacités disponibles et limites

| Besoin | Disponible dans le code examiné | Frontière |
| --- | --- | --- |
| Application métier | Tables et relations dynamiques, règles, hooks Go, versions, REST, OpenAPI et client TypeScript | 200 lignes par page ordinaire, 2 000 par rectangle. Lot atomique de 100 écritures au plus. Le projet fournit son interface métier. |
| Fichiers et SIG | Lecture CSV et Parquet, import géographique, édition, reprojection, tuiles et exports CSV, GeoJSON, Parquet | Fichier de 50 Mio par défaut. Les données d’un fichier restent en lecture seule jusqu’à conversion. FlatGeobuf exclu. OGC API Features reste sur la feuille de route. |
| Analyses | Requêtes depuis le projet Go, avec sources et espace temporaire propres | Huit analyses simultanées, deux par appelant, 256 MB et 4 GB de fichiers temporaires configurés par analyse. Huit analyses peuvent donc représenter 32 GB de plafonds temporaires cumulés. |
| Cartes et exports | Quatre rendus simultanés pour les tuiles de tables, 1 GB de mémoire DuckDB et 64 Mio de cache. Jusqu’à vingt exports ordinaires avec une place admin distincte. | Deux préparations Parquet simultanées. Les quotas de mémoire sont locaux à chaque moteur. Ils ne bornent pas la mémoire totale du processus. |
| Exploitation | Tâches, historique, tableau d’état, archives, restauration et migrations | La haute disponibilité multi-instance, PostgreSQL/PostGIS et la synchronisation hors ligne ne sont pas des capacités validées de cette version. |

Références techniques dans [les listes](../../internal/rules/request.go), [les réglages](../../internal/settings/settings.go), [les analyses](../../internal/analysis/analysis.go), [les exports](../../internal/api/export.go), [les tuiles](../../internal/tiles/duck.go) et [la feuille de route](../../spec/ROADMAP.md).

## 5. Performances mesurées

Linux ARM64, quatre processeurs visibles, répertoires temporaires sur le volume du projet. Deux passages des [benchmarks du dépôt](../../internal/store/bench_test.go), 700 ms demandées par cas. Les intervalles indiquent les deux résultats observés. Ces appels Go excluent HTTP, OIDC, le navigateur et les traitements propres à un projet.

| Mesure | Résultats | Lecture |
| --- | --- | --- |
| Créations, 1 client | 820 à 964/s | Un commit par groupe d’une demande. |
| Créations, 16 clients | 6 653 à 6 814/s | Groupes de huit en moyenne. L’objectif local de 2 000/s est dépassé sur cette machine. |
| Créations, 100 clients | 22 154 à 22 596/s | Groupes proches de 50. Débit global, sans mesure du délai individuel. |
| Liste de 100 000 lignes, première page | 69 à 71 µs | Paramètres par défaut. |
| Page triée de 200 lignes vers le 90e percentile | 232 à 248 µs | Colonne indexée et curseur déjà obtenu. |
| Recherche sans résultat sur 10 000 lignes | 63,4 à 64,2 ms | Chaque corps contient 2 000 caractères. Une recherche infructueuse est coûteuse même sur ce jeu modeste. |
| Lecture par identifiant, p99 | 8,17 et 8,33 µs | Sonde Go ponctuelle. 1 000 lectures de chauffe puis 20 000 lectures séquentielles par passage, 10 000 clés parcourues dans un ordre permuté, une colonne lue et vérifiée. |

Pour rejouer les mesures standard depuis la racine, le répertoire de travail temporaire doit être sur le volume à mesurer.

```sh
AMER_BENCH_DIR="$PWD" go test ./internal/store -run '^$' \
  -bench '^Benchmark_Store_(Write|Read|List|Search)$' -benchtime=700ms -count=2
```

Le [tableau d’état](../../internal/store/status.go) conserve les durées des 1 000 derniers groupes validés avec écritures. Un bon p99 de commit peut coexister avec une file d’attente longue. Pour un dimensionnement réel, relever séparément attente, temps HTTP p50/p95/p99, erreurs, RAM, disque temporaire et WAL. Rejouer lecture et écriture mêlées, puis ajouter simultanément une recherche, une carte et un export. Les objectifs de 10 000 sockets inactives, 100 ms au p99 entre écriture et signal et démarrage sous une seconde restent à démontrer.

## 6. Interface, expérience et accessibilité

**Protocole.** Chromium sans interface graphique via Playwright, build de production, réponses JSON fictives interceptées, deux tables de deux lignes, mouvements réduits. État, données, structure, diffusion, création d’une fiche, diagramme, archives, tâches, migrations, réglages, aide et nouveautés. Chaque écran a été rendu en clair et en sombre, à 360 × 800, 768 × 900 et 1 440 × 900. Soit 72 configurations analysées par axe-core sur les règles A et AA de WCAG 2.0 et 2.1. L’export a été ouvert séparément. Trois états supplémentaires ont été observés sur mobile, connexion requise, compte non administrateur et serveur indisponible.

**Points à conserver.** Aucune des 72 configurations ne présente de débordement horizontal du conteneur principal. Le passage entre Données, Structure et Diffusion conserve la table choisie. Le statut de diffusion combine texte, forme et couleur. L’export conserve ses actions en bas quand le formulaire défile. En cas d’indisponibilité, la page propose de réessayer.

| Priorité | Observation | Correction et critère de validation |
| --- | --- | --- |
| Haute · TODO-A2 | Depuis Exporter, Entrée ouvre bien le dialogue et la flèche bas choisit Parquet. Après Échap, le focus revient à `BODY` aux trois largeurs. [Gestion du focus](../../web/src/components/composables/useDialogFocus.ts). | Restituer le focus au déclencheur encore présent lors du démontage. Vérifier Échap, Annuler et fermeture par la croix, puis Tab. |
| Haute · TODO-A3 | Nouveautés est signalé aux trois largeurs. À 360 px, Page suivante a laissé le défilement à zéro pour un contenu de 2 087 px dans 744 px visibles. | Rendre la région de lecture accessible par Tab, puis vérifier Page suivante, Fin et retour à la navigation. |
| Moyenne · TODO-A4 | Diffusion, API désactivée. Le texte sur les rôles atteint 2,83 pour 1 en clair et 4,05 pour 1 en sombre. Le groupe est atténué alors que les contrôles restent modifiables. | Garder les explications lisibles et distinguer un réglage préparé d’un contrôle indisponible. Retester à 4,5 pour 1 au moins pour le texte courant. |
| Moyenne · TODO-A5 | Sur Structure et Diffusion, l’aide contextuelle référence le panneau absent quand il est fermé, dans 12 configurations. | Émettre la référence uniquement si la cible existe. Vérifier ouverture, fermeture et aide latérale. |
| Moyenne · TODO-A6 | Le bouton de recherche affiche « Chercher… » et déclare « Rechercher ». Signalement sur les 48 configurations tablette et bureau. | Employer un libellé de base commun pour la commande visible et son nom accessible. Vérifier aussi la version mobile sans texte. |
| Confort · IMP-A2 | À 360 px, le champ de recherche de l’export ne montre que le début de son indication. La sélection globale occupe le reste de la ligne. | Placer l’action globale sur une ligne distincte ou rendre le libellé de recherche permanent. Tester aussi les libellés longs. |

Captures de la version examinée avec données fictives · [Diffusion sur ordinateur](diffusion-bureau.png) · [Diffusion sur mobile en sombre](diffusion-mobile.png) · [Export à 360 px](export-mobile.png).

Les résultats automatiques constituent des pistes vérifiées dans le DOM. Une évaluation avec lecteur d’écran, clavier mobile, zoom et d’autres navigateurs reste nécessaire. Les jeux de données étaient courts. La carte interactive, les données volumineuses et les échanges réels avec le fournisseur d’identité n’ont pas été exercés dans le navigateur.

## 7. Fiabilité des livraisons et ordre des travaux

La passe de correction précédant cet audit a validé les suites Go, 2 639 tests Vue dans 175 fichiers, le lint, les types, la génération Swagger et la compilation. Le détecteur de courses Go n’a rien signalé dans les scénarios exécutés sur le stockage, les archives, le temps réel et les tâches. Les sondes de migration, restauration et rétention ont été réalisées à part. Il faut les transformer en tests permanents avec les corrections.

1. **Avant toute opération irréversible**, traiter BLK-2 et BLK-3. Répéter une restauration sur une instance vide avec vérification des lignes, des fichiers, de la nouvelle époque et du redémarrage. Mesurer le temps de reprise et l’âge du dernier point récupérable.
2. **Avant généralisation de l’admin**, traiter les cinq défauts clavier et accessibilité. Ajouter à la CI au moins un parcours navigateur qui ouvre l’export, change le format, ferme, vérifie le focus et consulte les nouveautés. Le build a signalé deux fichiers JavaScript de plus de 500 ko après minification. Mesurer le premier écran et la première carte séparément avant d’optimiser.
3. **Avant de promettre une capacité**, mesurer une charge HTTP représentative sur le matériel cible, avec des objectifs explicites par parcours. Intégrer le délai de file, les requêtes longues et la pression disque à la supervision. Comparer les recherches fréquentes et celles qui ne trouvent rien.
4. **Avant publication**, vérifier les contrôles de livraison sur le commit retenu, les paramètres d’exploitation, la fraîcheur de la copie distante et la procédure de retour à la version précédente. Distinguer une mise à jour du binaire d’un retour arrière impliquant une migration de données.

Cette revue porte sur Amer et son administration. Elle ne vaut pas validation d’une application cliente particulière, d’un déploiement, d’un niveau de service ou d’une conformité réglementaire.

## Mesure complémentaire sous charge HTTP mixte

Le scénario [Test_App_MixedLoad](../../tests/mixed_load_test.go) a été rejoué trois fois sur Linux ARM64 avec quatre processeurs visibles. Chaque passage démarre deux instances temporaires distinctes avec les données de démonstration et chauffe une tuile mondiale. Les clients lisent entièrement chaque réponse. Le quota général est désactivé sur ces instances. Les sessions utilisent le mode démo.

```sh
AMER_MIXED_LOAD=1 go test -tags authdemo ./tests -run '^Test_App_MixedLoad$' -count=3 -v
```

Le rendu exige l’extension spatiale DuckDB. Le scénario utilise `AMER_DUCKDB_DIR` si renseigné pour retrouver une extension locale. Le profil de référence lance 16 clients pour 640 créations. Le profil mixte démarre les mêmes écritures en parallèle de 320 recherches sans résultat, 120 exports CSV et 120 demandes de la même tuile. Les clients enchaînent leurs requêtes après chaque réponse. Les différentes activités peuvent finir à des moments différents.

| Mesure | p50 sur les trois passages | p95 | p99 |
| --- | ---: | ---: | ---: |
| Écriture HTTP seule | 0,91–0,99 ms | 1,47–1,52 ms | 1,59–1,86 ms |
| Écriture HTTP en charge mixte | 2,89–3,53 ms | 7,61–9,87 ms | 8,65–12,65 ms |
| Recherche en charge mixte | 0,26–0,64 ms | 2,28–5,47 ms | 5,84–12,01 ms |
| Export CSV en charge mixte | 1,83–2,09 ms | 4,63–5,62 ms | 5,72–10,55 ms |
| Tuile en charge mixte | 7,89–8,75 ms | 15,20–20,80 ms | 18,21–24,75 ms |

Dans `/api/status`, le p99 de l’attente de l’écrivain passe de **1,08–1,12 ms** à **5,51–7,40 ms**. Le p99 du commit passe de **0,23–0,25 ms** à **0,26–0,39 ms**. Les deux séries utilisent des populations distinctes. L’attente couvre les dernières demandes réussies, dont celles du démarrage. Le commit couvre les derniers groupes validés. L’attente et le commit ne s’additionnent pas au p99. La durée totale du scénario va de 42 à 44 ms en écriture seule et de 288 à 319 ms en charge mixte.

Cette mesure porte sur des rafales courtes et un petit jeu de données. Le réseau distant, OIDC en production, les tuiles à froid et les gros exports restent à mesurer sur le matériel cible.

## Chargement du JavaScript de l’administration

Comparaison des builds de production avant et après le chargement à la demande des pages secondaires. Chromium ARM64, API fictive, contexte neuf par build. Pour chaque phase, les fichiers JavaScript demandés jusqu’à stabilisation du réseau sont comptés une fois. Le poids gzip est calculé fichier par fichier sur les artefacts. Les chiffres excluent le CSS et les réponses de l’API.

| Phase | Avant, brut / gzip | Après, brut / gzip |
| --- | ---: | ---: |
| État, premier écran | 632 / 203 ko | 302 / 108 ko |
| Accès direct à une liste d’enregistrements | 632 / 203 ko | 464 / 171 ko |
| Ouverture de la carte depuis cette liste, surcoût | 1 605 / 444 ko | 1 606 / 444 ko |

L’écran État charge environ 47 % de JavaScript compressé en moins. La liste en charge environ 15 % de moins, répartis sur 34 fichiers contre un auparavant. Cette comparaison mesure le poids des ressources et le nombre de requêtes. Elle ne mesure pas un gain de temps sur réseau lent. La surcharge de la carte reste dominée par MapLibre et son worker. Le navigateur a exercé l’ouverture de la carte jusqu’aux demandes de tuiles avec une réponse de démonstration, sans mesurer le rendu de tuiles réelles.
