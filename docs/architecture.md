# Vue d'ensemble

Le parcours d'un appel, du client jusqu'à la base. Le module `amer` n'a encore ni route ni document,
et l'application n'a pas encore de front : le binaire sert ce qui est construit dans `web/dist`, vide
pour l'instant.

Le binaire relaie `/api/` vers l'API en boucle locale. La plateforme y applique les middlewares et la
garde d'accès, puis confie l'appel au module.

```mermaid
flowchart TB
  classDef platform fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  U(["Client"])
  subgraph Serveur["Binaire Go"]
    PX["Relais /api/<br/>go-pkg/reverseproxy"]:::bin
    G{"Accès autorisé ?<br/>go-pkg/starter · go-pkg/auth"}:::platform
    R["Module<br/>internal/amer"]:::module
    EV["Socket d'événements<br/>go-pkg/events · go-pkg/ws"]:::platform
  end
  DB[("amer.db")]:::storage
  U --> PX --> G
  G -- non --> E1["401 / 403"]
  G -- oui --> R --> DB
  R --> EV -. événements .-> U
```

# Modèle de données

Le module ne range encore aucun document.

# Couches

Un binaire Go héberge une plateforme réutilisable et un module métier, `amer`, avec son fichier
SQLite.

La plateforme est une bibliothèque privée de `MyAppLibs`, le module Go `github.com/MyAppLibs/go-pkg`.
Elle ne connaît aucune application. Le module ne passe que par ses contrats (`starter.Module`,
`starter.Host`).

```mermaid
flowchart TB
  classDef platform fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  CMD["cmd/<br/>amer · amer-api"]:::bin
  A["internal/amer"]:::module
  subgraph Plateforme
    PK["github.com/MyAppLibs/go-pkg<br/>starter, database, backup,<br/>events, auth…"]:::platform
  end
  CMD --> A
  CMD --> PK
  A --> PK
  PK --> DB[("data/amer.db")]:::storage
```

Les deux binaires partagent `cmd/internal/boot` (logger, configuration, connexion) et
`cmd/internal/modules` (la liste des modules, une seule fois). `cmd/amer` sert le contenu de
`web/dist` (`web/embed.go`) et relaie `/api/` vers l'API ; `cmd/amer-api` sert l'API seule, en
développement. Sans connexion configurée, tous deux refusent de démarrer hors de la machine locale,
sauf accord explicite (`-open-admin`).

# Module amer

`internal/amer/app.go` implémente `starter.Module` : ni table, ni route. `internal/amer/flags.go` le
construit, sans option.

# Stockage

SQLite en Go pur (`go-pkg/database`), en mode WAL. `amer.db` ne porte aucune table du module et se
sauvegarde en archive zip avec son manifeste (`go-pkg/backup`).

# Démarrage

Pour chaque module, le starter ouvre sa base, la migre (après une sauvegarde si le fichier existait),
puis lui passe un `Host` ; il monte ensuite les routes et démarre le serveur et le planificateur de
sauvegardes.

```mermaid
flowchart TB
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  classDef platform fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  M["main.go<br/>flags, boot.Modules"]:::bin
  S["go-pkg/starter<br/>Setup"]:::platform
  O["go-pkg/database<br/>ouverture, migration"]:::platform
  H["internal/amer/app.go<br/>Open(Host)"]:::module
  R["go-pkg/starter<br/>routes, puis Start"]:::platform
  M --> S --> O --> H --> R
```
