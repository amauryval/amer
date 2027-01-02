# Vue d'ensemble

Un seul programme, un seul port, une seule base. Une requête passe d'abord les gardes, puis atteint une
route de l'API, un fichier de l'administration ou le front du projet.

Ce qui peut coûter (l'API, les fonctions à leur adresse, les pages dont le projet dit la tête, l'ouverture de `/ws`) est compté par adresse de visiteur
avant que la connexion soit interrogée (`internal/api/limit.go`, `internal/limits`) ; les fichiers et les contenus ne
le sont pas. Les tuiles et leur description ont leur limite à part, comptée une fois l'administrateur reconnu, dont les
demandes ne comptent pas. L'adresse est celle de la connexion, ou celle que dit un proxy déclaré.

Chaque route de l'API est publique, réservée à l'administrateur ou ouverte selon ce que dit le schéma.
Une route publique ou réservée est gardée avant son traitement (`internal/api/access.go`), et n'interroge pas
le fournisseur quand elle est publique. Une fonction du projet répond à l'administrateur et à qui le schéma
l'ouvre : à tous, à qui est connecté ou aux rôles listés (`internal/api/function.go`). Ouverte à tous, elle
n'interroge pas le fournisseur.
Une fonction répond à `POST /api/rpc/{name}`, ou à la place à sa propre adresse, une méthode et un chemin
(`internal/api/address.go`), hors de `/api/`, `/admin/` et `/ws` : les routes d'Amer passent toujours avant.

Un préfixe, donné au démarrage (ADR-0035), porte toutes les adresses d'Amer. Il est retiré à l'entrée
(`internal/api/prefix.go`) : les routes sont écrites sans lui, et les gardes s'appliquent des deux côtés. Sous le préfixe,
seules les routes d'Amer répondent ; hors de lui, seuls les fonctions à adresse propre et le front, `/api/` compris.
Seul ce qui sort le remet : l'index de l'administration, la connexion et ses adresses chez le fournisseur, OpenAPI et le
client de `amer gen` (`internal/gen/addresses.go`).
Le visiteur est refusé avec `unauthenticated`, qui est connecté sans le rôle ou sans le droit avec `forbidden`.
Une écriture d'enregistrements demande une session (`internal/api/caller.go`), les droits de la table décidant du
reste dans la transaction d'écriture (`internal/store/writes.go`).

Qui appelle accompagne le contexte de la requête (`internal/api/caller.go`, `internal/rules/caller.go`) : la
connexion n'est interrogée qu'au besoin, une seule fois, et plus après la fin de la requête. Une fonction le
demande par `amer.CallerOf` (`caller.go`), avant de commencer sa réponse, qui porte la session renouvelée.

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
    AD["Administration /admin/<br/>internal/api/admin.go · web"]:::module
    LI{"Sous la limite ?<br/>internal/api/limit.go"}:::module
    FR["Front du projet<br/>internal/api/front.go · pages.go"]:::module
    ST["Réglages /api/settings<br/>internal/api/settings.go · internal/settings"]:::module
    DG["Place des cartes /api/diagram<br/>internal/api/diagram.go"]:::module
    R["Version, état<br/>internal/api/status.go"]:::module
    F["Fonctions du projet<br/>internal/api/function.go"]:::module
    RE["Enregistrements /api/table<br/>internal/api/records.go"]:::module
    VN["Noms et droits d'une API<br/>internal/api/named.go · versioned.go<br/>internal/versions"]:::module
    RU["Règles en SQL<br/>internal/rules"]:::module
    SCH["Schéma /api/schema<br/>internal/api/schema.go · schemachange.go"]:::module
    J["Tâches /api/jobs<br/>internal/api/jobs.go"]:::module
    AR["Archives /api/archives<br/>internal/api/archives.go · internal/archives"]:::module
    PL["Planification<br/>internal/jobs"]:::module
    W["Écrivain unique<br/>internal/store/writer.go"]:::module
    Q["Lectures<br/>internal/store/query.go"]:::module
    TU["Tuiles /api/table/…/tiles et mesures<br/>internal/api/tiles.go · measure.go · internal/tiles"]:::module
  end
  DB[("amer.db")]:::storage
  U --> G
  G -- non --> E1["403"]
  G -- oui --> LI
  LI -- non --> E3["429"]
  LI -- oui --> AD
  LI -- oui --> FR
  LI -- oui --> AC
  AC -- oui --> ST --> W
  AC -- oui --> DG --> W
  AC -- non --> E2["401, 403 ou 503"]
  AC -- oui --> R --> Q
  AC -- oui --> F
  AC -- oui --> RE --> Q
  AC -- oui --> VN --> RE
  Q --> RU
  AC -- oui --> TU --> Q
  W -. après validation .-> TU
  AC -- oui --> SI
  AC -- oui --> WS["Temps réel /ws<br/>internal/api/realtime.go · internal/realtime"]:::module
  W -. après validation .-> WS
  AC -- oui --> SCH
  SCH --> W
  SCH --> Q
  SI --> OP(["Fournisseur OIDC"])
  AC -- oui --> J --> PL --> W
  AC -- oui --> AR --> PL
  AR --> S3(["Stockage S3"])
  F --> W --> DB
  F --> Q --> DB
```

# Modèle de données

Amer ne connaît aucune table d'application : chaque projet crée les siennes dans l'administration. Il ne
possède que `_meta`, `_migrations`, `_files`, `_jobs`, `_settings`, `_diagram`,
`_changes_applied`, `_api_versions`, `_api_uses`, une table de liaison par liste de relations ou de fichiers et un
index des rectangles par champ géométrie. Il ne garde aucun compte :
les personnes et leurs rôles sont chez le fournisseur.

```mermaid
classDiagram
  class _meta {
    epoch
    schema_version
    schema_fingerprint
    component_rules
    project_rules
    api_last_version[:nom]
    copied_table
  }
  class _migrations {
    component
    number
    title
    fingerprint
    applied_at
  }
  class _changes_applied {
    name
    digest
    script
    applied_at
    origin
    opened
  }
  class _files {
    id
    name
    type
    url
    size
    digest
    private
    width
    height
    content
    sender
  }
  class _jobs {
    id
    job
    started_at
    finished_at
    started_by
    state
    step
    done
    total
    error
    summary
  }
  class _settings {
    key
    value
  }
  class _diagram {
    name
    x
    y
  }
  class _api_versions {
    api
    number
    content
  }
  class _api_uses {
    api
    number
    used_at
  }
  class _rel_table_champ {
    record
    position
    target
  }
  class _box_table_champ {
    id
    xmin
    xmax
    ymin
    ymax
  }
```

Une liste de relations d'un champ est gardée dans `_rel_<table>_<champ>`, que le moteur crée, renomme avec sa
table et supprime quand le schéma change (`internal/store/lists.go`). `_migrations` ne connaît que les fichiers
SQL des composants.

Les rectangles englobants d'un champ géométrie sont gardés dans la table virtuelle R*Tree `_box_<table>.<champ>.`,
dont `id` est le `_rowid` de l'enregistrement, tenue par trois déclencheurs de la table, donc quelle que soit
l'écriture. Après un changement du schéma, un index dont les déclencheurs sont restés est gardé, renommé au besoin ;
les autres sont reconstruits (`internal/store/boxindex.go`).

`_changes_applied` garde les migrations du projet appliquées, avec leur texte, leur origine (un fichier ou
l'administration) et ce qu'elles ont ouvert au public (`internal/store/changes.go`). Rien n'y est écrit quand le projet
ne donne aucune migration.

Les réglages de l'administration (`internal/settings`) ont chacun une valeur par défaut. `_settings` ne garde que ce
qui en diffère (`internal/store/settings.go`) ; ils sont lus à l'ouverture puis tenus en mémoire, et un changement
est lu lors de la prochaine opération concernée. Les limites s’appliquent aux nouvelles demandes
(`internal/limits`), la conservation des archives à la prochaine rotation (`internal/archives/sync.go`), celle des
fichiers au prochain nettoyage (`sweep.go`), et celle des tâches à la fin de leur exécution (`internal/store/jobs.go`).
L’administration lit le fond et la vue de départ à l’ouverture des cartes.

`_diagram` garde la place des cartes du schéma qu'on a déplacées (`internal/store/diagram.go`,
`internal/api/diagram.go`). Elle suit le renommage de sa table, sans changer la version du schéma ; celle d'une table
qui n'existe plus est ignorée.

Une instance sert l'API principale, `main`, sous `/api`, et autant d'API nommées qu'on en crée, `shop` sous
`/shop/api`. Les versions de chacune sont numérotées à part, et un seul mécanisme les tient (`internal/schema/apis.go`) :
`Schema.Named` dit seul ce qu'un nom désigne. La courante de `main`, `v<n+1>` après la dernière figée, suit les tables
et n'est enregistrée nulle part ; celle d'une API nommée est enregistrée comme une figée, sous le plus grand numéro, et
la figer la recopie sous le suivant. `_api_versions` garde ces contenus, par API et numéro : les tables et les champs
servis, sous quels noms et pour quelles opérations (`allows` : lire, créer, modifier, supprimer). Ils sont lus avec le
schéma et changés comme lui, par `/api/apis` (`internal/api/apis.go`, `versions.go`). `POST
/api/apis/{api}/versions/retire` (`internal/api/retire.go`, `internal/schema/retire.go`) déprécie ou supprime d'un seul
changement les figées qui précèdent celle gardée. Une version dépréciée garde l'heure où elle l'est devenue ; chacune de
ses réponses la dit par l'en-tête `Deprecation` (`internal/api/deprecation.go`), posé avant les gardes, comme son OpenAPI
et son client. `_meta` garde le dernier numéro de chaque API, supprimée comprise, qui ne sert pas deux fois. `_api_uses`
garde la dernière utilisation de chaque version, la courante comprise, tenue en mémoire et écrite au plus une fois par
minute, puis à la fermeture, sans changer la version du schéma (`internal/store/uses.go`). Une base dont ces deux tables
n'ont que le numéro est reprise à l'ouverture, au compte de `main` (`internal/store/apimeta.go`).

Ce que `main` permet sur une table (`allows`) est gardé avec ses droits, dans les règles de `_meta`, et changé par `PUT
/api/apis/main`. Une API nommée se renomme (`PUT /api/apis/{api}/name`) en une transaction : ses versions, leurs
dernières utilisations et son dernier numéro passent au nouveau nom, que l'étape de migration dit avec l'ancien
(`rename_api`).

`/shop/api` et `/shop/ws` sont reconnus à chaque requête sur le schéma en place, sous le préfixe s'il y en a un, avant
les gardes (`internal/api/named.go`) : les enregistrements, le lot, la description et le temps réel y répondent ;
fichiers, fonctions, connexion et administration restent sous `/api`. Sans préfixe, un nom pris par l'adresse d'une
fonction ou d'une page est refusé à la création, et au démarrage (`run.go`).

La courante de `main` répond sous `/api/v<n>` et `/ws?version=v<n>` comme `/api` et `/ws`, sans traduction tant qu'elle
permet tout ; dès qu'une table en est restreinte, elle passe par le même mécanisme que les contenus enregistrés, sous
les noms des tables, sauf pour l'administrateur qui le demande à `/api` sans numéro (`as=admin`). Une requête pendant
laquelle elle est figée est reprise sous les noms qu'elle a alors.

Un contenu enregistré sert les enregistrements avec les gestionnaires et les gardes de `/api`
(`internal/api/versioned.go`). Les noms sont traduits au bord (`internal/versions`) : les paramètres et les valeurs à
l'entrée, les enregistrements et les refus à la sortie ; un nom que la version ne donne pas est inconnu, comme une table
qu'on ne peut pas lire. Une écriture non permise est refusée (405). La traduction et la lecture ou l'écriture se font
sur le même état du schéma : le stockage refuse ce qui est lié à un état remplacé (`internal/store/moved.go`), et la
requête est traduite de nouveau. Le temps réel suit les tables sous les noms du contenu
(`internal/realtime/versions.go`) ; son changement signale ce qui est suivi, et une version éteinte ou supprimée, ou une
API supprimée, ferme ses connexions. Au démarrage, des fichiers de composant qui laisseraient une version servir ce qui
n'est plus sont refusés (`internal/store/migrate.go`).

Sans migrations données, la base est la seule trace des tables d'un projet. Les types des champs, leurs contraintes et ce qui est ouvert sont
en JSON dans `_meta` : ce que disent les composants, puis ce qu'a réglé l'administrateur, qui l'emporte.
`internal/schema` lit ces règles et les confronte aux colonnes ; le stockage en garde une valeur immuable
(`internal/store/catalog.go`), remplacée d'un bloc quand le schéma change.

Un fichier est un enregistrement de `_files`, que les champs `file` et `files` visent comme une relation et une liste.
La table est créée à l'ouverture (`internal/store/meta.go`) et n'appartient à aucun schéma : les routes des tables,
les descriptions et un changement du schéma l'ignorent. Elle est lue et écrite par les opérations des fichiers
(`internal/store/files.go`), avec les versions et le signal du temps réel des autres écritures. Un fichier s'ouvre
par les enregistrements qui le tiennent, en une requête (`internal/rules/files.go`) ; le moteur indexe pour cela
chaque colonne de fichier (`internal/store/fileindex.go`). `content`, `sender` et `columns`, les types corrigés des
colonnes d'un CSV (`internal/store/filecolumns.go`), ne sont jamais servis ; un autre contenu les oublie.

Un CSV, un Parquet ou un GeoParquet se lit aussi comme une table, là où est son contenu, sans rien copier dans
SQLite (`internal/datafile`, `internal/api/datafiles.go`). DuckDB n'ouvre que les contenus, désignés par leur seul
identifiant ; deux lectures à la fois par appelant, 20 s chacune, sans attendre celles des autres (`internal/turns`). Un CSV qui n'est pas en UTF-8 est lu comme du Windows-1252 :
il est écrit une fois en UTF-8 dans `cache/` (`internal/files/utf8.go`), dans la place demandée au disque, et refait
quand il n'y est plus. Le séparateur, l'en-tête et les types d'un CSV sont trouvés une
fois sur tout le fichier et gardés en mémoire avec le nombre de lignes (`internal/datafile/profile.go`).

L'administrateur fait d'un fichier de données une table (`internal/tablecopy`, `internal/api/tablecopy.go`). La
vérification et la copie lisent les mêmes lignes, d'une seule question sur tout le fichier, typées comme un
enregistrement les prend (`internal/datafile/stream.go`) : sa réponse est d'abord gardée dans une table temporaire de
DuckDB, bornée en mémoire et déversée dans `duckdb/`, dans le temps d'une lecture, puis les lignes en sont prises par
tranches au pas de l'appelant, sans occuper la place d'une lecture. Chaque
ligne est vérifiée par le code d'une création, sans rien écrire (`internal/store/draft.go`) ; la copie écrit par
requêtes de 1 000 lignes.

La copie est tout ou rien. `_meta` nomme la table en cours de copie, dans la transaction qui la crée
(`internal/store/copying.go`) : sa structure ne change pas tant qu'il la nomme, un échec la supprime, et une table
encore nommée à l'ouverture de la base est supprimée avant que rien ne soit servi. La création et la suppression sont
des changements du schéma comme les autres, écrits tous deux dans les migrations.

Une table se fait aussi d'un GeoJSON, d'un GeoPackage, d'un KML ou d'un Shapefile zippé
(`internal/geofile`), qui lit aussi les fichiers de données pour la copie et dit les couches d'un fichier. Le format
vient du contenu seul (`internal/geofile/format.go`). Le KML est lu
en Go. Le GeoJSON, le GeoPackage et le Shapefile sont lus par DuckDB, chacun avec son seul pilote
(`internal/geofile/spatial.go`) : le premier est d'abord parcouru par Amer, qui refuse une projection donnée par une
adresse ; les couches du deuxième sont nommées par SQLite en lecture seule ; du troisième, Amer ouvre l'archive (`internal/geofile/archive.go`), une couche à la fois, sous ses propres noms dans
`cache/import`, vidé au démarrage. Ces lectures prennent les places de la lecture d'un fichier entier.

Qui lit une table en a tous les enregistrements dans un fichier, CSV, GeoJSON ou Parquet (`internal/api/export.go`,
`internal/export`), par les règles de sa liste (`internal/rules/export.go`), aussi sous une version et une API nommée
(`internal/versions/export.go`). Une seule transaction de lecture donne tout le fichier (`internal/store/export.go`),
quinze minutes au plus, sans retenir l'écrivain ; le journal WAL grandit tant qu'elle dure. Le CSV et le GeoJSON partent au
fil de la lecture, les géométries converties par lots ; une réponse que personne ne reçoit pendant une minute est
abandonnée (`internal/api/download.go`), et un échec ou l'arrêt de l'instance coupent la connexion. Le Parquet est fait
par un DuckDB à lui, dans `duckdb/export`, vidé au démarrage, puis envoyé la transaction finie. Une adresse
reçoit cinq exports à la fois, vingt en tout, pour qu'une connexion lente ne retienne personne ; deux Parquet sont faits
à la fois, les suivants attendant leur tour.
Pour annoncer le nombre de lignes d’un export filtré, l’administration envoie une requête `HEAD` avec
`Prefer: count=exact`. La réponse donne le nombre dans `X-Total-Count`. Une écriture entre cet aperçu et le
téléchargement peut modifier le résultat.

Les tuiles et les fichiers de données ont chacun leurs instances de DuckDB, en mémoire et fermées à l'extérieur
(`internal/duck`). Un GeoParquet prend celle qui charge l'extension spatiale, un CSV et un Parquet celle qui n'en
charge aucune.

Le code d'un projet pose aussi une question à DuckDB (`App.Analyze`, `analysis.go`, `internal/analysis`), sur des
enregistrements choisis par une question à SQLite et sur des fichiers de données, deux à la fois par visiteur, sans attendre celles des autres. Chaque question a
son DuckDB, jeté ensuite : les fichiers nommés y sont chargés dans des tables, comme un fichier se lit
(`internal/datafile/stream.go`), et les enregistrements ligne à ligne, chaque colonne typée selon les valeurs lues
(`internal/analysis/records.go`). L'extérieur est ensuite fermé, puis la question posée : elle n'atteint aucun
fichier ni aucune adresse. Sa mémoire est bornée à 256 Mo et ce qu'elle déverse à 4 Go, sous `duckdb/analysis`.

Un fichier est un contenu ou un lien, l'adresse d'une page ou d'une vidéo ailleurs (`internal/store/filesource.go`).
Le type d'un lien se lit dans son adresse, qui n'est jamais appelée (`internal/files/link.go`) ; il est envoyé par
`POST /api/files/links`.

Les contenus sont sur le disque (`internal/files`), sous un identifiant à eux : chacun est écrit en entier et
synchronisé avant que la base le nomme ; son type, sa taille, son empreinte et les dimensions d'une image sont
lus de lui ; quand il ne dit qu'une famille, l'extension du nom la précise (`internal/files/family.go`).
`internal/api/files.go` les reçoit et `internal/api/content.go` les sert, avec leurs en-têtes.
Une image JPEG, PNG ou WebP se sert réduite avec `width=` : faite à la première demande, deux à la fois par visiteur,
redressée selon son EXIF et sans ses données, puis gardée dans `cache/` (`internal/files/reduce.go`,
`internal/files/cache.go`).
Au démarrage puis toutes les heures, ce que rien ne tient depuis un jour est retiré (`sweep.go`).

Une fonction du projet peut confier le rendu d’un fichier autorisé pour un partage à
`App.ServeSharedFile`. Amer utilise les lecteurs de contenu et de tuiles de ses routes,
refuse les fichiers privés et désactive la mise en cache HTTP de ces réponses.
Le projet contrôle la validité du partage et son lien avec le fichier à chaque requête.

# Couches

Le paquet racine `amer` est la seule porte d'entrée : la commande `cmd/amer`, un projet et un composant
métier passent tous par lui. Il assemble l'API et le stockage, qui ne le connaissent pas. Les variables d'environnement d'une instance sont lues par
`internal/env`, pour le binaire comme pour un projet (`amer.OptionsFromEnv`, `env.go`).

`example/` est un tel projet, un module Go à part ; son utilisateur le lance par `cd example && AUTH_DEMO=true go run -tags authdemo .`

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  CMD["cmd/amer<br/>options, signaux"]:::bin
  P["Projet en Go<br/>et ses composants"]:::bin
  A["Paquet racine amer<br/>run.go · register.go · storage.go"]:::root
  J["internal/jobs<br/>tâches et leur planification"]:::module
  API["internal/api<br/>routes, erreurs, gardes"]:::module
  SET["internal/settings<br/>réglages de l'administration"]:::module
  LIM["internal/limits<br/>adresses et limites"]:::module
  DI["internal/disk<br/>place libre"]:::module
  ST["internal/store<br/>schéma, écritures, lectures"]:::module
  RU["internal/rules<br/>ce que chacun lit, en SQL"]:::module
  SC["internal/schema<br/>champs, règles, contrôle des valeurs"]:::module
  WEB["web<br/>administration embarquée"]:::bin
  AU["internal/auth<br/>qui demande, connexion"]:::module
  DM["internal/demo<br/>la démonstration"]:::module
  ENV["internal/env<br/>variables d'environnement"]:::module
  CMD --> A
  CMD --> ENV
  A --> ENV
  P --> A
  A --> DM --> ST
  DM --> SC
  DM --> RU
  DM --> FI
  DM --> DUCK
  A --> API --> ST
  A --> J --> ST
  A --> ARC["internal/archives<br/>archives et restauration"]:::module
  API --> ARC
  ARC --> ST
  ARC --> FI
  ARC --> S3["internal/s3<br/>stockage distant"]:::module
  ARC --> SE["internal/sealed<br/>chiffrement des copies"]:::module
  A --> S3
  A --> SE
  API --> J
  A --> OUT["internal/outgoing<br/>appels à d'autres serveurs"]:::module
  A --> ST
  A --> FI["internal/files<br/>contenus sur le disque"]:::module
  API --> FI
  FI --> ST
  A --> TIL["internal/tiles<br/>tuiles vectorielles, DuckDB"]:::module
  API --> TIL
  TIL --> SC
  A --> DF["internal/datafile<br/>fichiers de données, DuckDB"]:::module
  API --> DF
  DF --> RU
  DF --> FI
  DUCK["internal/duck<br/>instances de DuckDB"]:::module
  A --> AN["internal/analysis<br/>questions du projet, DuckDB"]:::module
  AN --> DF
  AN --> DUCK
  AN --> ST
  AN --> RU
  A --> EX["internal/export<br/>table donnée en un fichier"]:::module
  API --> EX
  EX --> RU
  EX --> DUCK
  A --> TC["internal/tablecopy<br/>table faite d'un fichier"]:::module
  API --> TC
  A --> GF["internal/geofile<br/>fichiers géographiques à importer"]:::module
  API --> GF
  GF --> DF
  GF --> DUCK
  TC --> DF
  TC --> J
  TC --> ST
  TIL --> DUCK
  DF --> DUCK
  ST --> SC
  ST --> RU --> SC
  API --> RU
  A --> SC
  A --> GEN["internal/gen<br/>OpenAPI et client TypeScript"]:::module
  API --> GEN
  GEN --> RU
  GEN --> SC
  A --> WEB
  A --> SET --> ST
  API --> SET
  SET --> SC
  A --> LIM
  API --> LIM
  A --> DI
  API --> DI
  ARC --> DI
  A --> AU
  API --> AU
```

Aucun contenu et aucune archive ne sont écrits s'ils laissaient moins de 1 Gio libre sur le disque du répertoire de
travail (`internal/disk`).

`internal/version` porte l'identité de la construction, fixée par `scripts/ldflags.sh`.

# Tuiles

`GET /api/table/{table}/tiles/{field}/{z}/{x}/{y}` donne à qui lit la table et le champ une tuile MVT d'un champ
géométrie, avec les filtres et la recherche de la liste et les champs demandés par `fields` (ADR-0039), aussi sous une
version et une API nommée, par leurs noms (`internal/versions`). Le stockage vérifie la demande puis lit les objets
dans une seule transaction, par l'index des rectangles (`internal/store/tiles.go`, `internal/rules/tile.go`) : ceux
plus petits qu'un pixel sont fusionnés par case dans SQLite, à partir des seuls rectangles. La lecture est liée au
schéma sous lequel elle a été vérifiée, et reprise s'il a changé (`internal/api/tiles.go`). Le navigateur garde la
tuile pour lui seul et redemande si elle a changé, par son `ETag`.

`GET /api/table/{table}/tiles/{field}` la décrit en TileJSON, sous les mêmes filtres (`internal/api/tilejson.go`) :
l'adresse entière des tuiles, les champs, le nombre d'enregistrements ayant une géométrie et le rectangle qui les tient
tous. SQLite lit celui-ci, dans l'index seul sans filtre, et DuckDB le convertit en degrés WGS 84, bornés à ce que la
carte montre (`internal/tiles/bounds.go`).

`srid=`, sur la liste et la lecture d'un enregistrement, donne les géométries d'une réponse dans une autre projection,
les enregistrements inclus compris. Le stockage lit les enregistrements et note les géométries à convertir
(`internal/schema/projection.go`) ; la transaction finie, `internal/tiles/project.go` passe leurs seules positions x et y
à DuckDB, en une question par projection d'origine, les altitudes restant telles quelles (`internal/api/project.go`).
Deux réponses sont converties à la fois par appelant, à part des tuiles, sans attendre celles des autres.

Les tuiles d'une colonne géométrie d'un fichier de données (`internal/api/filetiles.go`) sont faites par le même rendu,
sans qu'aucune ligne passe par Go : `internal/datafile/tiled.go` écrit la question qui choisit les lignes de la fenêtre
et fusionne les plus petites qu'un pixel, à partir des rectangles du fichier quand un GeoParquet les donne
(`internal/datafile/covering.go`), et `internal/tiles` la fait répondre sur une connexion que le lecteur prête, avec ses
bornes. Elles se font une à la fois par appelant, à part des listes et sans attendre celles des autres, et sont
gardées avec les autres sans jamais périmer, un contenu ne changeant pas.

`internal/tiles` les passe à DuckDB, en mémoire et sans fichier à lui, qui les convertit dans la projection de la carte,
termine la fusion et fait la tuile (`internal/tiles/render.go`). DuckDB est ouvert à la première tuile ; son extension
spatiale est alors téléchargée dans `duckdb/extensions` du répertoire de travail si elle n'y est pas, puis DuckDB n'a
plus accès à rien d'autre, avec une mémoire et des fils bornés (`internal/tiles/duck.go`). Sans extension, les tuiles
répondent `unavailable`.

Une tuile est faite une seule fois pour qui la demande en même temps avec les mêmes droits, filtres et champs, et une
tuile que personne n'attend est abandonnée. Les appelants se partagent quatre places de rendu pour les tables.
Chaque place libérée revient en priorité à l’appelant qui en occupe le moins (`internal/turns/turns.go`). Celles qui ont pris plus de 100 ms sont gardées en mémoire, 64 Mio en tout
(`internal/tiles/cache.go`) ; le stockage dit au paquet les tables écrites et changées, comme au temps réel, et une
tuile périmée par une écriture est encore donnée cinq secondes au plus, le temps de la refaire.

`POST /api/geometry/measure` dit à l'administrateur ce que mesure une géométrie, enregistrée ou non : longueur, surface,
périmètre et position d'un point seul. `internal/schema` la valide et lui retire ses altitudes, puis DuckDB la convertit en
WGS 84 et mesure sur l'ellipsoïde (`internal/api/measure.go`, `internal/tiles/measure.go`). Rien n'est lu ni écrit en base.

# Connexion

On se connecte chez un fournisseur OIDC. `internal/auth/provider.go` assemble les parties publiques de `goauth`,
le vérificateur et l'échange du navigateur, pour lire les rôles sous les noms du fournisseur. Le serveur mène
tout l'échange : le navigateur ne garde qu'un cookie scellé, seule façon d'entrer. L'administrateur est qui porte
son rôle. Qui demande est lu de ce cookie (`internal/auth/caller.go`), la réponse du fournisseur gardée quinze
secondes, les rôles trente.

Seuls des réglages incorrects arrêtent le démarrage. Un fournisseur qui ne répond pas est redemandé en tâche de
fond, de plus en plus rarement, une minute au plus ; en attendant, les visiteurs sont servis et ce qui demande une
session répond `unavailable`.

Une connexion et une déconnexion reviennent au chemin donné par `return_to`, gardé le temps de l'échange dans un
cookie (`internal/auth/return.go`). Le fournisseur renvoie d'une déconnexion à `/api/auth/signed-out`.

En développement, la connexion est simulée (`internal/auth/demo.go`) : une page offre l'administrateur, une
personne par rôle que les tables, les fonctions et les canaux nomment et une sans rôle. Il faut un binaire construit avec le tag `authdemo`,
`AUTH_DEMO` et un hôte en boucle locale. La garde d'hôte ne vaut que dans ce cas.

`internal/auth/authtest` est un faux fournisseur, pour les tests seuls.

# Temps réel

`/ws` (`internal/api/realtime.go`) ouvre un WebSocket, dont l'origine est contrôlée comme celle d'une écriture et
la session demandée une fois, avant l'ouverture. Une connexion dit ce qu'elle suit, apprend qu'une table a
changé, jamais quoi, et reçoit les messages du projet sur les canaux suivis (`internal/realtime`).

Après la validation, le stockage dit les tables écrites et, pour chacune, si un visiteur y voit un changement
(`internal/store/tx.go`, `internal/rules/signal.go`), ou les tables qu'un changement du schéma touche. Cela part
de la goroutine qui a demandé l'écriture, qui ne fait que marquer les connexions : chacune a sa goroutine
d'écriture, et les signaux d'une table qui attendent n'en font qu'un. Les droits sont relus à chaque signal, et
la session toutes les quinze secondes, sans la renouveler.

Les canaux sont déclarés avant le démarrage (`App.Channel`, `channel.go`), ouverts à tous ou aux rôles listés,
l'administrateur toujours compris : qui peut en suivre un est jugé à l'abonnement. `App.Send` encode le message une
fois et le met dans la file de chaque connexion qui suit le canal, avec les réponses. Rien n'est conservé ; un
client qui laisse plus de 64 éléments en attente est déconnecté.

# Tâches

Un projet déclare ses tâches avant le démarrage (`App.Job`, `jobs.go`). `internal/jobs` calcule l'heure due de
chacune depuis son dernier départ (`internal/jobs/schedule.go`) et la lance, sans jamais la faire tourner deux fois à la fois
(`internal/jobs/scheduler.go`, `internal/jobs/run.go`). L'archive suit les réglages `archive_every` et `archive_at`,
ses jours comptés depuis la dernière réussie. L'exécution en cours, son étape et son avancement restent
en mémoire.

`_jobs` garde les vingt dernières exécutions de chaque tâche (`internal/store/jobs.go`), écrites par l'écrivain
unique : une ligne au départ, close à la fin avec la dernière progression et le bilan facultatif fourni par `JobRun.Summarize`. Celles qu'un arrêt brutal laisse en cours sont dites interrompues au
démarrage suivant. `App.StartJob` n'écrit rien lui-même, un crochet peut l'appeler.

L'administrateur les liste, les lance et les arrête par `/api/jobs` (`internal/api/jobs.go`).

Amer a trois tâches à lui, à côté de celles du projet : `_archive`, chaque nuit, `_restore` (`archiving.go`) et
`_table`, la copie d'un fichier de données dans une table (`jobs.go`), ces deux sans horaire. Elles ne se lancent que
par les routes de ce qu'elles font, et un projet ne peut pas prendre leur nom.

# Archives

Une archive est un fichier zip dans `archives/` : un manifeste, une copie de la base prise d'un bloc par `VACUUM
INTO` pendant que l'écrivain continue (`internal/store/snapshot.go`), puis les contenus que cette copie nomme
(`internal/archives/make.go`). Aucun contenu n'est retiré pendant qu'elle se fait (`internal/files/files.go`). Son nom
dit l'heure et la raison, et la conservation se décide sur les noms seuls (`internal/archives/retention.go`). Une
archive épinglée a son libellé dans `<nom>.pinned`, à côté d'elle, sur le disque comme sur le stockage.

Une seule opération à la fois touche les archives. La tâche de la nuit en fait une, élague le disque, envoie au
stockage ce qui lui manque, chiffré (`internal/sealed`, `internal/s3`), puis élague le stockage d'après sa propre
liste (`internal/archives/sync.go`). Rien n'y est retiré parce que le disque ne l'a pas.

La restauration déballe et contrôle l'archive dans `restoring/`, ouvre la base comme le ferait une instance, lui donne
une nouvelle époque et y note sa propre exécution (`internal/archives/restore.go`, `stage.go`). Ce qui est en place est
alors archivé, puis un seul renommage en `restored/` valide le remplacement. L'instance s'arrête, et le remplacement
s'applique avant l'ouverture de la suivante (`internal/archives/apply.go`) : une coupure à tout moment laisse les
anciennes données, ou les restaurées en entier.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  F["Disque ou stockage<br/>internal/archives/bring.go"]:::module
  U["Déballage contrôlé<br/>internal/archives/stage.go"]:::module
  O["Ouverture et vérification<br/>internal/archives/restore.go"]:::module
  A["Archive de ce qui est en place<br/>internal/archives/make.go"]:::module
  C["Validation par renommage"]:::module
  R["Redémarrage<br/>run.go"]:::root
  AP["Remplacement<br/>internal/archives/apply.go"]:::module
  DB[("amer.db et files/")]:::storage
  F --> U --> O --> A --> C --> R --> AP --> DB
```

# Appels à d'autres serveurs

`amer.NewClient` (`calls.go`) donne à un projet un client HTTP protégé. `internal/outgoing` vérifie chaque adresse au
moment de la connexion, une fois le nom résolu et à chaque redirection (`internal/outgoing/address.go`), et compte la
réponse une fois décompressée (`internal/outgoing/body.go`).

# Lecture des enregistrements

L'administrateur lit tout. Qui porte un rôle qu'une table servie nomme (`roles`) en lit tous les champs et tous les
enregistrements, et les écrit avec le droit `write`. Les autres, visiteurs compris, lisent une table servie dont la
règle `public` existe : ses champs listés et les enregistrements qui remplissent ses conditions. Toute autre table
répond comme une table inconnue (`internal/rules/who.go`). `as=visitor` donne à chacun la réponse d'un visiteur,
sans interroger le fournisseur.

`internal/rules` ne touche pas la base : il dit ce que l'appelant voit d'une table et traduit la requête en SQL
paramétré, filtres, tri, curseur et relations à joindre. `internal/store/records.go` l'exécute dans une
transaction, avec le catalogue du schéma qu'elle voit. Les listes de relations sont lues par la même requête, et
les enregistrements joints par une requête par table visée. Une recherche (`internal/rules/search.go`) est une
condition de plus, sur les seuls textes que l'appelant lit, que `amer_holds` (`internal/store/functions.go`) vérifie une
fois par enregistrement.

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
`/api/openapi.json` (`internal/api/openapi.go`), et un fichier TypeScript. `amer gen` (`generate.go`) lit
les migrations du projet quand il en est donné, appliquées à une base temporaire, sinon la base du répertoire de travail,
sans rien y écrire, que l'instance tourne ou non.

Ce fichier tient les types et deux clients : celui d'un visiteur et celui des utilisateurs, typé par ce que
lit, écrit, appelle et suit un utilisateur portant tous les rôles nommés (`internal/gen/typescript.go`). Sa
partie fixe est `internal/gen/client.ts` (lectures, client du visiteur), `internal/gen/user.ts` (écritures,
session) et `internal/gen/follow.ts` (abonnement à `/ws`, repris après une coupure).

La description et le client d'une version ou d'une API nommée (`/api/v1/openapi.json`, `/shop/api/openapi.json`,
`amer gen -api v1`, `-api shop`) sont faits des mêmes, depuis le schéma en place pour la courante de `main`, projeté sous
ses noms et ses opérations permises pour un contenu enregistré (`internal/schema/project.go`,
`internal/gen/version.go`) ; les fichiers,
les fonctions et la connexion y gardent leurs adresses.

# Écriture

Une seule goroutine écrit. Elle prend tout ce qui attend, jusqu'à cent demandes, et les valide ensemble :
une seule synchronisation du disque pour tout le groupe.

Les contraintes sont vérifiées après les crochets, et tous les problèmes d'une écriture sont rendus ensemble.
Une suppression suit les relations qui visent l'enregistrement : refus, suppression en cascade ou retrait.

Les crochets apprennent qui écrit, l'auteur de la requête, absent hors de toute requête. Il est demandé avant
la mise en attente, jamais par la goroutine d'écriture, et seulement si l'instance a des crochets
(`internal/store/author.go`). Si le fournisseur ne peut le dire, seule échoue l'écriture d'une table qui a un
crochet.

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

Une instance en marche change ses tables, leurs règles et l'ouverture des fonctions. Chaque changement
est appliqué par la goroutine d'écriture entre deux groupes, tables et règles dans une même transaction. Sans
migrations données, aucun fichier n'est écrit et aucun historique n'est gardé.

Quand le projet donne ses migrations (`internal/store/projectfile.go`), chaque changement est aussi enregistré, dans
la même transaction, avec le fichier qui le refait : ses instructions et un commentaire portant les règles, le
renommage et les requêtes comptant les valeurs perdues (`internal/store/keep.go`, `internal/store/title.go`). Là où les
migrations s'écrivent, le fichier est écrit avant la validation et retiré si elle échoue
(`internal/disk/dir.go`). Les derniers peuvent être réunis en un seul (`internal/store/gather.go`).
Les versions des API suivent un renommage dans le même changement, et la suppression ou le changement de type de ce
qu'elles servent est refusé (`internal/schema/served.go`). Une migration les écrit sous la clé `versions` (`v1`, ou
`shop/v1` pour une API nommée), et le
démarrage refuse une étape qui les casserait.

L'administrateur les liste, les télécharge et les réunit par HTTP (`internal/api/migrations.go`). Une base qui a
déjà des migrations enregistrées continue de l'être même quand un démarrage n'en donne aucune.

Ajouter, renommer ou retirer un champ et les index tient en une instruction chacun. Changer le type, l'obligation
ou la valeur par défaut d'un champ reconstruit la table, la conversion étant faite en SQL.

La table d'un composant ne change que par lui : d'ici, seul ce qui en est servi change. Une relation devenue liste garde sa
valeur dans une table temporaire le temps du script (`internal/store/moves.go`).

La description et l'essai à blanc ne passent pas par la goroutine d'écriture : ils lisent dans une transaction,
avec le catalogue du schéma qu'elle voit (`internal/store/read.go`).

L'administrateur décrit et change le schéma par HTTP (`internal/api/schema.go`, `internal/api/schemachange.go`). La description d’une fonction déclarée avec `App.DescribeFunction` apparaît dans cette réponse administrative.
L'aperçu d'un visiteur lit une table avec des règles non enregistrées, sur une copie du schéma
(`internal/store/preview.go`).

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  P["Définition voulue<br/>internal/store/change.go"]:::module
  G["SQL et règles du changement<br/>internal/schema/generate.go · statements.go"]:::module
  C["Valeurs perdues, contraintes rompues<br/>internal/store/counts.go"]:::module
  A["Application et nouveau catalogue<br/>internal/store/apply.go"]:::module
  P --> G --> C --> A
```

# Stockage

SQLite en Go pur, en mode WAL. Le répertoire de travail contient `amer.db`, le verrou `amer.lock`, qui
interdit une seconde instance (`internal/store/lock.go`), `archives`, les archives et leurs épingles
(`internal/archives`), `restoring` et `restored`, le temps d'une restauration, et `files`, les contenus des fichiers
(`internal/files/files.go`), jamais servi comme un répertoire. `cache`, les images réduites et les CSV réécrits en UTF-8, peut être supprimé
à tout moment ; la passe horaire en retire ce qui appartient à un contenu disparu. `cache/import` reçoit les fichiers
tirés d'une archive le temps de leur lecture. `duckdb` garde l'extension
spatiale de DuckDB et ce que ses instances débordent sur le disque, les questions d'un projet sous `analysis`, vidé
au démarrage.

# Démarrage

Avec l'option `Demo`, une instance sans aucune table charge la démonstration une fois le stockage ouvert
(`demo.go`, `internal/demo`) : ses tables une à une, ses couvertures, ses documents et ses fichiers
de données (les Parquet écrits par DuckDB dans un répertoire temporaire), ses enregistrements en une écriture et les
places du schéma. Un échec retire ce qui a été créé et arrête le démarrage. Elle est refusée avec des migrations.

Les réglages des archives, les proxies déclarés et le front sont contrôlés avant tout, puis la connexion est préparée : des réglages incorrects arrêtent
tout, un fournisseur muet non. Une restauration validée est appliquée sous le verrou, avant l'ouverture. Les fichiers SQL manquants des composants s'appliquent tous dans une transaction : la moindre erreur annule tout et
l'instance ne démarre pas.

Les migrations du projet viennent ensuite, dans la même transaction, par le même mécanisme
(`internal/store/projectplan.go`, `internal/store/projectapply.go`). Sont refusés avant d'y toucher : un fichier
appliqué puis modifié, et un fichier appliqué absent quand d'autres restent à appliquer. Une étape qui perdrait des
valeurs sans l'accepter annule tout, comme des enregistrements qui ne tiennent pas une contrainte resserrée
(`internal/schema/tighten.go`, `internal/store/explain.go`), ou une étape qui retire une table nommée par un crochet ou
touche à celle d'un composant (`internal/store/projectguard.go`). Une restauration fait ces contrôles sur la base
préparée, sans écrire de fichier. Sur une base qui a déjà des tables et aucune migration enregistrée, la structure
en place devient le premier fichier, ou le fichier `_start.sql` donné doit la refaire à l'identique, ce qui se vérifie
sur une base vide à côté (`internal/store/baseline.go`, `internal/store/structure.go`).

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef storage fill:#f4e6d6,stroke:#9a5f22,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  RS["Restauration à finir<br/>internal/archives/apply.go"]:::module
  L["Verrou et ouverture<br/>internal/store/open.go"]:::module
  PL["Fichiers manquants,<br/>composants puis projet<br/>internal/store/plan.go<br/>internal/store/projectplan.go"]:::module
  S["Archive avant les fichiers<br/>archiving.go · internal/archives"]:::module
  M["Application et contrôles<br/>internal/store/migrate.go · projectapply.go"]:::module
  F["Contenus et passe horaire<br/>sweep.go"]:::root
  D["Démonstration demandée<br/>demo.go · internal/demo"]:::root
  J["Tâches dues<br/>jobs.go · internal/jobs"]:::module
  R["Écoute du port<br/>run.go"]:::root
  RS --> L --> PL --> S --> M --> F --> D --> J --> R
```

À l'arrêt, les requêtes en cours ont dix secondes pour finir et les connexions de `/ws` pour se fermer. Les tâches, dont
le contexte est annulé dès la demande d'arrêt, sont ensuite attendues dix secondes au plus, puis la passe horaire, et la
base se ferme. Une restauration arrête l'instance de la même façon, puis `Run` en ouvre une autre sur le même port.

La commande `amer restore` (`restore.go`) fait le même travail, l'instance étant arrêtée ; `amer archives`
(`cmd/amer/archives.go`) les liste.

# Front du projet

Un projet peut servir son front à la racine : un répertoire (`FRONT_DIR`) pour le binaire, des fichiers donnés en Go
sinon. Le fichier du chemin est servi, avec son empreinte, sinon `index.html` pour un chemin sans extension
(`internal/api/front.go`) ; les fonctions à leur adresse passent avant. Rien qui commence par un point n'est servi. Un
front sans `index.html` arrête le démarrage ; avec la connexion simulée, l'instance tourne sans front (`page.go`).

Un projet en Go dit la tête d'une page (`App.Page`, `page.go`) : titre, description et image, placés dans
`index.html` comme du texte (`internal/api/pages.go`, `internal/api/head.go`).

# Front

L'administration est une application Vue, dans `web/src`, servie sous `/admin/`. `components/shell` porte le cadre :
navigation (déclarée dans `router.ts`), recherche (`SearchPalette.vue`), compte, thème et version ; chaque page a son
répertoire dans `web/src/views`. Seul `web/src/api` appelle le serveur, et tous les textes sont dans `web/src/i18n`.
Les deux thèmes et leurs couleurs sont dans `theme.css`, le reste de l'identité dans `style.css` (ADR-0032).

Amer transmet le chemin d’accueil du projet dans le document HTML de l’administration (`internal/api/admin.go`).
Le menu du compte le lit via `web/src/api/address.ts` pour afficher le lien « Ouvrir l’application ».

Chaque page de l'administration est servie avec une Content-Security-Policy (`internal/api/admin.go`) : elle ne charge
que ses propres fichiers, plus, pour les données et les images, l'origine du fond des cartes du réglage `map_style`.

La page « État » (`web/src/views/state`) relit `/api/status` toutes les cinq secondes tant qu'elle est visible. Sa
« veille » lit aussi les tâches, les archives et le schéma, plus lentement (`useWatch.ts`), et en tire ce qui demande
l'attention (`watchPoints.ts`).

Une table s'ouvre en trois onglets, trois adresses sous le même en-tête (`components/TableHead.vue`), dans le même cadre
(`components/SchemaFrame.vue`) :

- « Données » (`web/src/views/records`) liste les enregistrements par page (`useRecordPages.ts`) dans le tableau générique
  `components/table`, qui ne connaît aucun enregistrement et garde ses largeurs et ses colonnes sur l'appareil ; chaque valeur est montrée
  selon son type (`recordCells.ts`). La fiche n'envoie que les champs modifiés (`recordValues.ts`), et un conflit montre les
  deux versions (`ConflictDialog.vue`).
- « Structure » (`web/src/views/tables`) tient ce qui est tapé dans un brouillon (`draft.ts`, `keyDraft.ts` pour les clés
  étrangères), en tire la définition envoyée (`tableDefinition.ts`) et place chaque refus à côté de sa cause (`placement.ts`).
- « Diffusion » (`web/src/views/channels`, `ExposureView.vue`) règle ce qui est servi de la table.

La page « Fonctions » (`FunctionsView.vue`, même répertoire) règle qui appelle chaque fonction. Tout changement du schéma est
d'abord essayé par le serveur, puis fait (`components/composables/useSchemaChange.ts`) ; une fenêtre ne demande confirmation
que s'il retire quelque chose.

La page « Schéma » (`web/src/views/diagram`, adresse `/diagram`) dessine une carte par table et un trait par clé étrangère ; la
place des cartes est calculée (`layout.ts`) tant qu'aucune n'est déplacée, puis gardée dans `_diagram`
(`/api/diagram`). Une clé ajoutée depuis le schéma passe par le même formulaire
(`KeyForm.vue`), le même brouillon et le même enregistrement que dans l'onglet Structure (`useNewLink.ts`).

La carte (`web/src/views/records/map`) montre les tuiles des enregistrements avec MapLibre ; `map/edit` y dessine la géométrie
d'une fiche, dans le formulaire ou agrandie (`EditMap.vue`), et n'écrit que le texte du champ.

L'aide (`web/src/help`) est un seul texte, les chapitres de `help/fr`, chargé à la première ouverture. Il est montré par le
panneau de droite (`components/shell/HelpPanel.vue`), au chapitre que la page déclare dans `router.ts`, et par la page
« Documentation » (`web/src/views/help`).

La page « Changelog » (`web/src/views/changelog`, adresse `/changelog`), ouverte par la version au pied du panneau, montre en
anglais les versions de `web/src/changelog/releases.ts`, chargées elles aussi à la première ouverture.
