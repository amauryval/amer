# Vue d'ensemble

Un seul programme, un seul port, une seule base. Une requête passe d'abord les gardes, puis atteint une
route de l'API ou un fichier de l'administration.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  U(["Navigateur ou programme"])
  subgraph Instance["Binaire Go"]
    G{"Hôte et origine admis ?<br/>internal/api/guard.go"}:::module
    AD["Administration /_/<br/>internal/api/admin.go · web"]:::module
    R["Version, état<br/>internal/api/status.go"]:::module
    F["Fonctions du projet<br/>internal/api/function.go"]:::module
    W["Écrivain unique<br/>internal/store/writer.go"]:::module
    Q["Lectures<br/>internal/store/query.go"]:::module
  end
  DB[("amer.db")]:::storage
  U --> G
  G -- non --> E1["403"]
  G -- oui --> AD
  G -- oui --> R --> Q
  G -- oui --> F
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
(`internal/store/catalog.go`).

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
  SC["internal/schema<br/>champs, règles, contrôle des valeurs"]:::module
  WEB["web<br/>administration embarquée"]:::bin
  CMD --> A
  P --> A
  A --> API --> ST
  A --> ST
  ST --> SC
  A --> SC
  A --> WEB
```

`internal/version` porte l'identité de la construction, fixée par `scripts/ldflags.sh`.

# Écriture

Une seule goroutine écrit. Elle prend tout ce qui attend, jusqu'à cent demandes, et les valide ensemble :
une seule synchronisation du disque pour tout le groupe.

Les contraintes sont vérifiées après les crochets, et tous les problèmes d'une écriture sont rendus ensemble.
Une suppression suit les relations qui visent l'enregistrement : refus, suppression en cascade ou retrait.

Chaque demande a son point de reprise : celle qui échoue n'annule pas les autres. La réponse ne part
qu'après la validation.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  D["Demandes en attente<br/>internal/store/writer.go"]:::module
  B["Avant : crochets du projet<br/>internal/store/hooks.go"]:::module
  V["Contrôle par le schéma<br/>internal/schema · internal/store/checks.go"]:::module
  E["Écriture de l'enregistrement<br/>internal/store/tx.go · delete.go"]:::module
  C["Validation du groupe<br/>internal/store/guard.go"]:::module
  DB[("amer.db")]:::storage
  AP["Après : crochets, puis réponse"]:::module
  D --> B --> V --> E --> C --> DB
  C --> AP
```

# Stockage

SQLite en Go pur, en mode WAL. Le répertoire de travail contient `amer.db`, le verrou `amer.lock`, qui
interdit une seconde instance (`internal/store/lock.go`), et `backups`, où la base est copiée avant une
migration.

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
