# Réglages de l’instance · Inventaire du 1er janvier 2027

Les cinq réglages initiaux de la [spécification](../spec/engine.md) figurent dans le [modèle Go](../internal/settings/settings.go), l’[API](../internal/api/settings.go) et le [formulaire](../web/src/views/settings/SettingsView.vue). Cet inventaire explique les choix de configuration et les valeurs fixes qui ont servi de point de départ.

Les quatre limites spécialisées sont accessibles sous « Limites par adresse ». La vue Archives indique la politique de conservation en vigueur. Lorsque les quotas diminuent, Réglages affiche un aperçu des suppressions possibles avant confirmation.

## Réglages initiaux

| Rubrique | Clé | Défaut | Choix et portée |
| --- | --- | --- | --- |
| Fichiers | `max_file_mb` | 50 Mio | 1 à 10 240 Mio par fichier envoyé. |
| Archives | `archive_every` | 1 jour | 1 à 30 jours depuis la dernière réussite, y compris une archive demandée. |
| Archives | `archive_at` | 03:00 | Heure du serveur, de 00:00 à 23:59. Enregistrer ne lance aucune archive. |
| Cartes | `map_style` | OpenFreeMap Liberty | Préréglage, adresse HTTPS validée de 2 000 caractères au plus ou aucun fond. Effet au prochain chargement de la page. |
| Demandes | `rate_limit` | 300/min par adresse | 60 à 100 000 ou 0 pour désactiver la limite générale. Elle compte notamment l’ouverture de /ws. |

## Demandes

Une équipe derrière une même adresse partage les quotas. Si ses cartes cessent de charger, augmenter la limite générale ne relève pas celle des tuiles. Renommer le bouton « Limiter les demandes générales » et afficher les limites indépendantes même quand il est désactivé.

| Champ | Défaut par adresse | Plage proposée | Effet |
| --- | --- | --- | --- |
| Tuiles et descriptions par minute | 1 200 | 1 200 à 6 000 | Dès la demande suivante. Les administrateurs sont exemptés. |
| Exports par minute | 10 | 1 à 60 | Dès la demande suivante. Une vérification HEAD consulte le quota sans consommer d’export et compte dans la limite générale. Les administrateurs sont exemptés du quota d’export. |
| Exports simultanés | 5 | 1 à 10 | À la prochaine ouverture. Conserver le plafond global de 20 pour les visiteurs et la place réservée à l’administrateur. |
| Connexions temps réel simultanées | 100 | 100 à 500 | À la prochaine ouverture. Les connexions déjà ouvertes se terminent normalement. |

Placer les quatre champs sous « Limites par adresse », dans une section repliable. Les bornes proposées pour les tuiles et le temps réel permettent de relever les plafonds pour une équipe derrière une même adresse. Garder les valeurs actuelles comme minimum pour ces deux champs tant que les usages sur une adresse partagée ne sont pas mesurés. Une adresse peut occuper au plus la moitié des places d’export des visiteurs. Seule la limite générale accepte une désactivation.

Sources · [Limites](../internal/limits/guard.go), [routage et exemptions](../internal/api/limit.go), [exports](../internal/api/export.go), [temps réel](../internal/api/realtime.go).

## Conservation

| Champ | Défaut | Plage proposée | Effet |
| --- | --- | --- | --- |
| [Archives automatiques quotidiennes](../internal/archives/retention.go) | 7 jours avec une archive | 1 à 30 jours avec une archive | Garder la dernière de chacun de ces jours. |
| Archives automatiques hebdomadaires | 4 semaines avec une archive | 1 à 52 semaines avec une archive | Garder la dernière de chacune de ces semaines ISO. Une archive peut satisfaire les deux critères. |
| Autres archives | 5 | 1 à 30 | Garder les plus récentes. Les demandes manuelles, les copies avant restauration et avant changement partagent ce quota. |
| [Fichiers sans référence](../sweep.go) | 1 jour | 1 à 30 jours | Appliquer au prochain balayage, à partir de la première détection du fichier sans référence. Le rattachement à un enregistrement réinitialise ce délai. |
| [Historique des tâches](../internal/store/jobs.go) | 20 exécutions par tâche | 20 à 100 | Appliquer à la prochaine fin d’exécution pour la tâche concernée et lors du traitement des exécutions interrompues. À une exécution par minute, 20 exécutions représentent environ 20 minutes d’historique. |

Dans Réglages, placer les quotas d’archives sous la cadence et le délai des fichiers sous la taille maximale. Mettre l’historique sous « Tâches ». Afficher les règles de conservation et les copies présentes dans la vue Archives.

**Exemple** — avec une archive automatique chaque lundi, sept jours ayant une archive représentent sept lundis. Les quatre dernières semaines sont déjà couvertes. On conserve sept archives automatiques, sans compter les épingles.

Avant une baisse des quotas d’archives, afficher un aperçu sur la base de l’inventaire courant, séparément sur disque et sur le [stockage distant](../internal/archives/sync.go). Indiquer que la prochaine création d’archive peut changer la liste. Exclure les épingles. Appliquer la même politique à la rotation locale, à la sélection des archives à envoyer et à la rotation distante. Recalculer les suppressions après la prochaine création réussie, à partir des copies et des épingles alors présentes. Une restauration ramène aussi les réglages de l’archive choisie.

Pour le délai des fichiers, expliquer qu’une baisse peut rendre des fichiers déjà sans référence éligibles dès le prochain nettoyage. Afficher le délai réel dans l’[import](../web/src/i18n/frTableCopy.ts) et l’[aide](../web/src/help/fr/data.ts). Pour les tâches, signaler qu’une hausse prolonge la conservation des prochaines exécutions.

## Cartes et informations d’exploitation

- **Cartes** — ajouter un bouton « Utiliser cette vue par défaut » sur une carte, et un bouton « Revenir à la vue mondiale » dans Réglages. Stocker ensemble latitude, longitude et zoom. Garder le centre de secours actuel (20° N, 0°, zoom 1) comme valeur initiale. La vue choisie sert au prochain chargement, en l’absence de vue explicite ou de cadrage des données. Voir la [carte de base](../web/src/views/records/map/BaseMap.vue).
- **Disque** — afficher la réserve fixe de 1 Gio et l’espace disponible quand le moteur sait le mesurer. Réexaminer la configuration de la réserve si des besoins de déploiement justifient un seuil supérieur. Voir le [calcul de la réserve](../internal/disk/disk.go).
- **Archives** — afficher le fuseau du serveur à côté de l’heure de déclenchement. Utiliser ce même fuseau pour expliquer les jours et semaines de conservation.

## Ce qui reste ailleurs

- **Serveur** — secrets, connexion, mandataires de confiance, adresse, port, répertoires, migrations et destination des archives. Le démarrage et la reprise sur machine vierge en dépendent. Voir [options](../env.go) et [ADR-0031](../spec/adr/0031-the-harmless-settings-live-in-the-database.md).
- **Table, champ ou projet** — droits, diffusion, formats de fichier acceptés, contraintes de géométrie et horaires des tâches du projet. Les modifier au niveau où ils s’appliquent.
- **Préférences personnelles** — thème, disposition de la navigation et taille de page dans l’administration. Éviter qu’un choix individuel change la vue de toute l’équipe.
- **Contrats et protections du moteur** — conserver les limites documentées des [listes et lots](../internal/rules/request.go), des [corps de requête](../internal/api/api.go), des [images](../internal/files/reduce.go) et des [imports](../internal/tablecopy/tablecopy.go). Une hausse peut modifier les garanties des clients ou épuiser les ressources du serveur.

Pour chaque ajout retenu, suivre [§A8](../spec/admin.md) et l’ADR-0031. Stocker uniquement l’écart au défaut en base, valider la modification entière avant écriture, indiquer l’unité et le moment d’application, puis vérifier le retour au défaut et la restauration d’une archive antérieure à l’ajout.
