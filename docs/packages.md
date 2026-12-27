
# Paquets Go : binaires

Les binaires de `cmd/` et le paquet `docs`, et ce qu'ils importent. Vue générée depuis les imports du code.

```mermaid
flowchart TB
  classDef platform fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  n_cmd_amer["cmd/amer"]:::bin
  n_cmd_amer_api["cmd/amer-api"]:::bin
  n_cmd_internal_boot["cmd/internal/boot"]:::bin
  n_cmd_internal_modules["cmd/internal/modules"]:::bin
  n_docs["docs"]:::bin
  n_go_pkg_auth["go-pkg/auth"]:::platform
  n_go_pkg_config["go-pkg/config"]:::platform
  n_go_pkg_logger["go-pkg/logger"]:::platform
  n_go_pkg_starter["go-pkg/starter"]:::platform
  n_internal_amer["internal/amer"]:::module
  n_web["web"]:::bin
  n_cmd_amer --> n_cmd_internal_boot
  n_cmd_amer --> n_cmd_internal_modules
  n_cmd_amer --> n_docs
  n_cmd_amer --> n_go_pkg_config
  n_cmd_amer --> n_go_pkg_starter
  n_cmd_amer --> n_web
  n_cmd_amer_api --> n_cmd_internal_boot
  n_cmd_amer_api --> n_cmd_internal_modules
  n_cmd_amer_api --> n_docs
  n_cmd_amer_api --> n_go_pkg_config
  n_cmd_amer_api --> n_go_pkg_starter
  n_cmd_internal_boot --> n_go_pkg_auth
  n_cmd_internal_boot --> n_go_pkg_config
  n_cmd_internal_boot --> n_go_pkg_logger
  n_cmd_internal_boot --> n_go_pkg_starter
  n_cmd_internal_modules --> n_go_pkg_starter
  n_cmd_internal_modules --> n_internal_amer
  n_docs --> n_go_pkg_starter
```

# Paquets Go : module amer

Les paquets de `internal/amer` et ce qu'ils importent, de leur module ou de la plateforme (`go-pkg`) ; jamais d'un autre module. Vue générée depuis les imports du code.

```mermaid
flowchart TB
  classDef platform fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  n_go_pkg_database["go-pkg/database"]:::platform
  n_go_pkg_starter["go-pkg/starter"]:::platform
  n_internal_amer["internal/amer"]:::module
  n_internal_amer --> n_go_pkg_database
  n_internal_amer --> n_go_pkg_starter
```

# Paquets Go : module store

Les paquets de `internal/store` et ce qu'ils importent, de leur module ou de la plateforme (`go-pkg`) ; jamais d'un autre module. Vue générée depuis les imports du code.

```mermaid
flowchart TB
  classDef platform fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  n_internal_store["internal/store"]:::module
```
