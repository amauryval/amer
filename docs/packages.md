
# Paquets Go

Les paquets et ce qu'ils importent les uns des autres. Vue générée depuis les imports du code.

```mermaid
flowchart TB
  classDef root fill:#dfeaf6,stroke:#2f6fb3,color:#1b2130
  classDef module fill:#dcf0e7,stroke:#23805f,color:#1b2130
  classDef bin fill:#e9ecf1,stroke:#586174,color:#1b2130
  n_amer["amer"]:::root
  n_cmd_amer["cmd/amer"]:::bin
  n_internal_analysis["internal/analysis"]:::module
  n_internal_api["internal/api"]:::module
  n_internal_archives["internal/archives"]:::module
  n_internal_auth["internal/auth"]:::module
  n_internal_auth_authtest["internal/auth/authtest"]:::module
  n_internal_datafile["internal/datafile"]:::module
  n_internal_demo["internal/demo"]:::module
  n_internal_disk["internal/disk"]:::module
  n_internal_duck["internal/duck"]:::module
  n_internal_env["internal/env"]:::module
  n_internal_export["internal/export"]:::module
  n_internal_files["internal/files"]:::module
  n_internal_gen["internal/gen"]:::module
  n_internal_geofile["internal/geofile"]:::module
  n_internal_jobs["internal/jobs"]:::module
  n_internal_limits["internal/limits"]:::module
  n_internal_outgoing["internal/outgoing"]:::module
  n_internal_realtime["internal/realtime"]:::module
  n_internal_rules["internal/rules"]:::module
  n_internal_s3["internal/s3"]:::module
  n_internal_schema["internal/schema"]:::module
  n_internal_sealed["internal/sealed"]:::module
  n_internal_settings["internal/settings"]:::module
  n_internal_store["internal/store"]:::module
  n_internal_tablecopy["internal/tablecopy"]:::module
  n_internal_tiles["internal/tiles"]:::module
  n_internal_turns["internal/turns"]:::module
  n_internal_version["internal/version"]:::module
  n_internal_versions["internal/versions"]:::module
  n_web["web"]:::bin
  n_amer --> n_internal_analysis
  n_amer --> n_internal_api
  n_amer --> n_internal_archives
  n_amer --> n_internal_auth
  n_amer --> n_internal_datafile
  n_amer --> n_internal_demo
  n_amer --> n_internal_disk
  n_amer --> n_internal_env
  n_amer --> n_internal_export
  n_amer --> n_internal_files
  n_amer --> n_internal_gen
  n_amer --> n_internal_geofile
  n_amer --> n_internal_jobs
  n_amer --> n_internal_limits
  n_amer --> n_internal_outgoing
  n_amer --> n_internal_realtime
  n_amer --> n_internal_rules
  n_amer --> n_internal_s3
  n_amer --> n_internal_schema
  n_amer --> n_internal_sealed
  n_amer --> n_internal_settings
  n_amer --> n_internal_store
  n_amer --> n_internal_tablecopy
  n_amer --> n_internal_tiles
  n_amer --> n_web
  n_cmd_amer --> n_amer
  n_cmd_amer --> n_internal_env
  n_internal_analysis --> n_internal_datafile
  n_internal_analysis --> n_internal_duck
  n_internal_analysis --> n_internal_rules
  n_internal_analysis --> n_internal_store
  n_internal_analysis --> n_internal_turns
  n_internal_api --> n_internal_archives
  n_internal_api --> n_internal_auth
  n_internal_api --> n_internal_datafile
  n_internal_api --> n_internal_disk
  n_internal_api --> n_internal_export
  n_internal_api --> n_internal_files
  n_internal_api --> n_internal_gen
  n_internal_api --> n_internal_geofile
  n_internal_api --> n_internal_jobs
  n_internal_api --> n_internal_limits
  n_internal_api --> n_internal_realtime
  n_internal_api --> n_internal_rules
  n_internal_api --> n_internal_schema
  n_internal_api --> n_internal_settings
  n_internal_api --> n_internal_store
  n_internal_api --> n_internal_tablecopy
  n_internal_api --> n_internal_tiles
  n_internal_api --> n_internal_turns
  n_internal_api --> n_internal_version
  n_internal_api --> n_internal_versions
  n_internal_archives --> n_internal_disk
  n_internal_archives --> n_internal_files
  n_internal_archives --> n_internal_jobs
  n_internal_archives --> n_internal_s3
  n_internal_archives --> n_internal_sealed
  n_internal_archives --> n_internal_store
  n_internal_archives --> n_internal_version
  n_internal_datafile --> n_internal_duck
  n_internal_datafile --> n_internal_files
  n_internal_datafile --> n_internal_rules
  n_internal_datafile --> n_internal_schema
  n_internal_datafile --> n_internal_store
  n_internal_demo --> n_internal_duck
  n_internal_demo --> n_internal_files
  n_internal_demo --> n_internal_rules
  n_internal_demo --> n_internal_schema
  n_internal_demo --> n_internal_store
  n_internal_export --> n_internal_duck
  n_internal_export --> n_internal_rules
  n_internal_export --> n_internal_schema
  n_internal_files --> n_internal_rules
  n_internal_files --> n_internal_schema
  n_internal_files --> n_internal_store
  n_internal_files --> n_internal_turns
  n_internal_gen --> n_internal_export
  n_internal_gen --> n_internal_realtime
  n_internal_gen --> n_internal_rules
  n_internal_gen --> n_internal_schema
  n_internal_geofile --> n_internal_datafile
  n_internal_geofile --> n_internal_disk
  n_internal_geofile --> n_internal_duck
  n_internal_geofile --> n_internal_files
  n_internal_geofile --> n_internal_schema
  n_internal_geofile --> n_internal_store
  n_internal_jobs --> n_internal_store
  n_internal_realtime --> n_internal_rules
  n_internal_realtime --> n_internal_schema
  n_internal_rules --> n_internal_schema
  n_internal_settings --> n_internal_schema
  n_internal_settings --> n_internal_store
  n_internal_store --> n_internal_rules
  n_internal_store --> n_internal_schema
  n_internal_tablecopy --> n_internal_datafile
  n_internal_tablecopy --> n_internal_jobs
  n_internal_tablecopy --> n_internal_schema
  n_internal_tablecopy --> n_internal_store
  n_internal_tiles --> n_internal_duck
  n_internal_tiles --> n_internal_schema
  n_internal_tiles --> n_internal_turns
  n_internal_versions --> n_internal_rules
  n_internal_versions --> n_internal_schema
  n_internal_versions --> n_internal_store
```
