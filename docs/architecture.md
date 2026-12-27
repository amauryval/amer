# Vue d'ensemble

Un seul programme, un seul port, une seule base. Une requête passe d'abord les gardes, puis atteint une
route de l'API ou un fichier de l'administration.

Chaque route de l'API est publique, réservée à l'administrateur ou ouverte selon les règles de la table, et
un seul endroit l'applique avant son traitement (`internal/api/access.go`). Une fonction du projet que le
schéma ouvre au public répond à tous.
Le visiteur est refusé avec `unauthenticated`, le compte connecté sans le rôle avec `forbidden`.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  U(["Navigateur ou programme"])
  subgraph Instance["Binaire Go"]
    G{"Hôte et origine admis ?<br/>internal/api/guard.go"}:::module
    AC{"Accès à la route ?<br/>internal/api/access.go"}:::module
    SI["Connexion /api/auth<br/>internal/api/signin.go · internal/auth"]:::module
    AD["Administration /_/<br/>internal/api/admin.go · web"]:::module
    R["Version, état<br/>internal/api/status.go"]:::module
    F["Fonctions du projet<br/>internal/api/function.go"]:::module
    RE["Enregistrements /api/t<br/>internal/api/records.go"]:::module
    RU["Règles en SQL<br/>internal/rules"]:::module
    SCH["Schéma /api/schema<br/>internal/api/schema.go · schemachange.go"]:::module
    W["Écrivain unique<br/>internal/store/writer.go"]:::module
    Q["Lectures<br/>internal/store/query.go"]:::module
  end
  DB[("amer.db")]:::storage
  U --> G
  G -- non --> E1["403"]
  G -- oui --> AD
  G -- oui --> AC
  AC -- non --> E2["401, 403 ou 503"]
  AC -- oui --> R --> Q
  AC -- oui --> F
  AC -- oui --> RE --> Q
  Q --> RU
  AC -- oui --> SI
  AC -- oui --> SCH
  SCH --> W
  SCH --> Q
  SI --> OP(["Fournisseur OIDC"])
  F --> W --> DB
  F --> Q --> DB
```

# Modèle de données

Amer ne connaît aucune table d'application : chaque projet crée les siennes par ses migrations. Il ne
possède que `_meta`, `_migrations` et une table de liaison par liste de relations.

```mermaid
classDiagram
  class _meta {
    epoch
    schema_version
    schema_fingerprint
    dropped_tables
  }
  class _migrations {
    component
    number
    title
    fingerprint
    applied_at
  }
  class _rel_table_champ {
    record
    position
    target
  }
```

Une liste de relations d'un champ est gardée dans `_rel_<table>_<champ>`, que le moteur crée, renomme avec sa
table et supprime pendant les migrations (`internal/store/lists.go`). `dropped_tables` retient les tables que
chaque migration a supprimées, car leurs règles tombent avec elles.

Les types des champs, leurs contraintes et ce qui est ouvert sont écrits dans le bloc JSON des migrations.
`internal/schema` le lit et le confronte aux colonnes ; le stockage en garde une valeur immuable
(`internal/store/catalog.go`), remplacée d'un bloc quand le schéma change.

# Couches

Le paquet racine `amer` est la seule porte d'entrée : la commande `cmd/amer`, un projet et un composant
métier passent tous par lui. Il assemble l'API et le stockage, qui ne le connaissent pas.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  CMD["cmd/amer<br/>options, signaux"]:::bin
  P["Projet en Go<br/>et ses composants"]:::bin
  A["Paquet racine amer<br/>run.go · register.go · storage.go"]:::root
  API["internal/api<br/>routes, erreurs, gardes"]:::module
  ST["internal/store<br/>migrations, écritures, lectures"]:::module
  RU["internal/rules<br/>ce que chacun lit, en SQL"]:::module
  SC["internal/schema<br/>champs, règles, contrôle des valeurs"]:::module
  WEB["web<br/>administration embarquée"]:::bin
  AU["internal/auth<br/>qui demande, connexion"]:::module
  CMD --> A
  P --> A
  A --> API --> ST
  A --> ST
  ST --> SC
  ST --> RU --> SC
  API --> RU
  A --> SC
  A --> GEN["internal/gen<br/>OpenAPI et client TypeScript"]:::module
  API --> GEN
  GEN --> RU
  GEN --> SC
  A --> WEB
  A --> AU
  API --> AU
```

`internal/version` porte l'identité de la construction, fixée par `scripts/ldflags.sh`.

# Connexion

L'administrateur se connecte chez un fournisseur OIDC, avec `goauth` (`internal/auth/auth.go`). Le serveur
mène tout l'échange : le navigateur ne garde qu'un cookie scellé. Le fournisseur est interrogé au démarrage,
avant l'ouverture du stockage, puis sur chaque session, sa réponse gardée quinze secondes.

En développement, la connexion est simulée (`internal/auth/demo.go`) : il faut un binaire construit avec le
tag `authdemo`, `AUTH_DEMO` et un hôte en boucle locale. La garde d'hôte ne vaut que dans ce cas.

`internal/auth/authtest` est un faux fournisseur, pour les tests seuls.

# Lecture des enregistrements

L'administrateur lit tout. Un visiteur, comme le compte connecté sans le rôle, lit une table servie dont la
règle `public` existe : ses champs listés et les enregistrements qui remplissent ses conditions. Toute autre
table répond comme une table inconnue. `as=visitor` donne à l'administrateur la réponse d'un visiteur.

`internal/rules` ne touche pas la base : il dit ce que l'appelant voit d'une table et traduit la requête en SQL
paramétré, filtres, tri, curseur et relations à joindre. `internal/store/records.go` l'exécute dans une
transaction, avec le catalogue du schéma qu'elle voit. Les listes de relations sont lues par la même requête, et
les enregistrements joints par une requête par table visée.

Les pages sont découpées par les valeurs de tri du dernier enregistrement, jamais par un décalage.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  Q["Qui demande<br/>internal/api/records.go"]:::module
  V["Table et champs visibles<br/>internal/rules/visibility.go"]:::module
  S["Requête en SQL<br/>internal/rules/select.go · filter.go · sort.go"]:::module
  E["Exécution<br/>internal/store/records.go"]:::module
  DB[("amer.db")]:::storage
  Q --> V --> S --> E --> DB
```

# Contrat des tables

`internal/gen` écrit, depuis le schéma seul, la description OpenAPI des tables servies, donnée par
`/api/openapi.json` (`internal/api/openapi.go`), et le client TypeScript de ce qu'un visiteur lit, dont la
partie fixe est `internal/gen/client.ts`. `amer gen` (`generate.go`) applique les migrations à une base
temporaire, supprimée ensuite : ni le répertoire de travail ni le projet n'est écrit.

# Écriture

Une seule goroutine écrit. Elle prend tout ce qui attend, jusqu'à cent demandes, et les valide ensemble :
une seule synchronisation du disque pour tout le groupe.

Les contraintes sont vérifiées après les crochets, et tous les problèmes d'une écriture sont rendus ensemble.
Une suppression suit les relations qui visent l'enregistrement : refus, suppression en cascade ou retrait.

Chaque demande a son point de reprise : celle qui échoue n'annule pas les autres. La réponse ne part
qu'après la validation.

L'administrateur écrit par HTTP, une écriture seule ou un lot, qui ne fait qu'une demande : tout passe ou
rien (`internal/api/writes.go`, `internal/store/writes.go`). `internal/api` dit ce qui manque au corps ; le
stockage n'y accepte et n'en rend que les champs servis, ce que les crochets et le code Go du projet ne
subissent pas.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  H["Écriture ou lot en HTTP<br/>internal/api/writes.go · batch.go"]:::module
  D["Demandes en attente<br/>internal/store/writer.go"]:::module
  B["Avant : crochets du projet<br/>internal/store/hooks.go"]:::module
  V["Contrôle par le schéma<br/>internal/schema · internal/store/checks.go"]:::module
  E["Écriture de l'enregistrement<br/>internal/store/tx.go · delete.go"]:::module
  C["Validation du groupe<br/>internal/store/guard.go"]:::module
  DB[("amer.db")]:::storage
  AP["Après : crochets, puis réponse"]:::module
  H --> D --> B --> V --> E --> C --> DB
  C --> AP
```

# Changement du schéma

Une instance en marche change ses tables, leurs règles et les fonctions ouvertes aux visiteurs. Chaque changement
est écrit comme la migration suivante du projet, dans son répertoire, puis appliqué par la goroutine d'écriture
entre deux groupes, par le même code qu'au démarrage. Sans répertoire inscriptible, le schéma se lit seulement.

Ajouter, renommer ou retirer un champ et les index tient en une instruction chacun. Changer le type, l'obligation
ou la valeur par défaut d'un champ reconstruit la table, la conversion étant écrite dans le SQL du fichier. Une
table dont le SQL contient ce qui ne serait pas réécrit se change par une migration écrite à la main.

La table d'un composant ne change que par ses migrations : d'ici, seul ce qui en est servi change. Un répertoire
qui ne correspond plus aux migrations appliquées refuse tout changement. Une relation devenue liste garde sa
valeur dans une table temporaire le temps du script (`internal/store/moves.go`).

La description et l'essai à blanc ne passent pas par la goroutine d'écriture : ils lisent dans une transaction,
avec le catalogue du schéma qu'elle voit (`internal/store/read.go`).

L'administrateur décrit et change le schéma par HTTP (`internal/api/schema.go`, `internal/api/schemachange.go`).
L'aperçu d'un visiteur lit une table avec des règles non enregistrées, sur une copie du schéma
(`internal/store/preview.go`).

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  P["Définition voulue<br/>internal/store/change.go"]:::module
  G["Texte de la migration<br/>internal/schema/generate.go · statements.go"]:::module
  C["Valeurs perdues, contraintes rompues<br/>internal/store/counts.go"]:::module
  F[("Fichier de migration<br/>internal/store/directory.go")]:::storage
  A["Application et nouveau catalogue<br/>internal/store/apply.go"]:::module
  P --> G --> C --> F --> A
```

# Stockage

SQLite en Go pur, en mode WAL. Le répertoire de travail contient `amer.db`, le verrou `amer.lock`, qui
interdit une seconde instance (`internal/store/lock.go`), et `backups`, où la base est copiée avant une
migration du démarrage. Le répertoire des migrations est à part : c'est celui du projet, où l'instance écrit
ses changements.

# Démarrage

Les migrations manquantes s'appliquent toutes dans une transaction : la moindre erreur annule tout et
l'instance ne démarre pas.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  L["Verrou et ouverture<br/>internal/store/open.go"]:::module
  PL["Migrations manquantes<br/>internal/store/plan.go"]:::module
  S["Copie de la base<br/>internal/store/backup.go"]:::module
  M["Application et contrôles<br/>internal/store/migrate.go · check.go"]:::module
  R["Écoute du port<br/>run.go"]:::root
  L --> PL --> S --> M --> R
```

À l'arrêt, les requêtes en cours ont dix secondes pour finir, puis la base se ferme.

# Front

L'administration est une application Vue, dans `web/src`, servie sous `/_/`. `App.vue` porte la
navigation, le thème et la version ; chaque page a son répertoire dans `web/src/views`.

La page « État » (`web/src/views/state`) relit `/api/status` toutes les cinq secondes tant qu'elle est
visible. Seul `web/src/api` appelle le serveur, et tous les textes sont dans `web/src/i18n/fr.ts`.

La page « Tables » (`web/src/views/tables`) tient ce qui est tapé dans un brouillon (`draft.ts`), en tire la
définition envoyée (`tableDefinition.ts`) et place chaque refus à côté de sa cause (`placement.ts`). Un changement est
d'abord essayé par le serveur, puis fait ; une fenêtre ne demande confirmation que s'il retire quelque chose.

La page « Diffusion » (`web/src/views/channels`) règle ce qui est servi de chaque table et de chaque fonction. Elle
partage avec la page « Tables » le cadre (`components/SchemaFrame.vue`) et le déroulé d'un changement du schéma
(`components/composables/useSchemaChange.ts`).

La page « Données » (`web/src/views/records`) liste les enregistrements par page (`useRecordPages.ts`) et en modifie un.
Seuls les champs modifiés partent (`recordValues.ts`), et un conflit montre les deux versions (`ConflictDialog.vue`).
