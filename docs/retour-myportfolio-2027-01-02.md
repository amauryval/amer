# Retour d’intégration de MyPortfolio dans Amer

2 janvier 2027 · Application examinée au commit `8c468fdc`, avec le module Amer v0.1.5. Propositions pour le moteur et son administration, à arbitrer. Les besoins métier initiaux figurent dans [la spécification du pilote](../spec/portfolio.md).

## 1. Expliquer quelle API appeler au moment du choix

L’écran présente « API principale » en premier. Un intégrateur peut en déduire que son front doit passer par elle. Dans le pilote, l’import lit la colonne technique `legacy_id` par l’API principale, tandis que les deux éditeurs utilisent des contrats nommés sur les mêmes données. L’aide explique déjà le mécanisme et l’interface sait copier les adresses. L’amélioration porte sur le choix dans la liste.

**Proposition prioritaire.** Sous le nom de l’API principale, afficher « Suit les tables dont l’API est activée ». Pour une API nommée, afficher le nom du contrat, sa version et le lien vers les champs et opérations servis. Dans le premier exemple de démarrage, créer une ligne, puis la lire par deux adresses avec le préfixe réel de l’instance. Expliquer où se règlent les droits du lecteur et où se règlent les opérations du contrat.

**Critère de livraison.** À partir de la liste, un intégrateur peut trouver l’adresse qui suit le schéma et copier celle d’un client versionné. L’exemple montre qu’une écriture via un contrat est visible via l’autre avec les droits appropriés.

## 2. Rendre lisible l’inventaire des fonctions

Le binaire complet du pilote déclare 27 adresses comme fonctions. Six servent les fichiers et leurs tuiles avec deux règles d’accès. Trois servent des variantes de la même page privée. Le nombre de lignes donne une mauvaise idée du nombre de décisions métier. Les méthodes, adresses, droits et descriptions existent déjà. Le projet peut dès maintenant renseigner les descriptions avec `DescribeFunction`.

**Proposition prioritaire.** Dans l’administration, distinguer visuellement un appel RPC d’une route HTTP personnalisée et permettre de regrouper les variantes d’un même usage. Commencer par exploiter les adresses déjà déclarées. Évaluer un attribut de groupe facultatif seulement si le regroupement par chemin est insuffisant. Garder les droits visibles par adresse.

**Critère de livraison.** Une application sans extension peut utiliser toutes les opérations de table sans configurer de fonction. Dans une application avec plusieurs variantes, un lecteur peut retrouver le GET public, le POST réservé et la règle effective de chacun, y compris si deux variantes ont des permissions différentes.

## 3. Permettre à une page applicative d’indiquer sa politique de diffusion

`Page` sait produire titre, description, image et page introuvable. Pour servir trois pages accessibles par lien privé, le pilote relit lui-même `index.html`, échappe le texte, injecte les balises Open Graph et écrit les en-têtes de cache et d’indexation. La duplication vient de la politique HTTP manquante sur une page.

**Proposition.** Étendre la réponse de page avec une politique privée permettant `Cache-Control: private, no-store` et `X-Robots-Tag`. Réutiliser le rendu du head existant. L’application continue à valider le lien et à déterminer le texte publicable.

**Critère de livraison.** Un exemple sert une page privée valide, une page privée introuvable et une page publique avec le même moteur de rendu. Vérifier le statut, l’échappement, les en-têtes sur les réponses privées et l’indépendance de la page publique.

## 4. Rendre les changements de contrat vérifiables en CI

Dans le pilote, le renommage d’un champ de compétence republie la définition de onze tables sous la même version. Le générateur existant sait produire le client d’une version. Un changement de nom casse pourtant un client déjà distribué si l’auteur réutilise la version.

**Proposition.** Documenter un contrôle hors production qui applique les migrations à une base jetable, compare le contrat avant/après et distingue retrait, renommage, opération retirée et ajout. Donner un exemple d’ancienne version conservant son nom de champ servi pendant que la nouvelle utilise le nouveau nom. D’abord livrer la recette autour des outils existants, puis juger du besoin d’une commande dédiée.

**Critère de livraison.** Une CI d’exemple signale qu’un ancien client perd un champ. Elle passe lorsque ce client et le nouveau réussissent chacun une lecture au moyen de leur version déclarée.

## 5. Simplifier la reprise locale de fichiers

Le pilote possède déjà les octets et les métadonnées. Son import réserve puis libère un port, lance le serveur, attend sa disponibilité, obtient un cookie de démonstration et transfère ses fichiers en HTTP. Les lignes ordinaires empruntent déjà le paquet Go. La reprise en mode production reste difficile à répéter.

**Proposition à instruire.** Offrir au programme hôte un chemin d’import local documenté qui réutilise le stockage, les validations, les limites et l’archivage des fichiers. Comparer d’abord une session d’import et une petite opération du paquet Go sur le même exemple. Préciser le comportement si l’écriture du fichier réussit et si son rattachement échoue.

**Critère de livraison.** Importer un fichier local et un lien distant dans un répertoire temporaire, interrompre puis reprendre, comparer contenu, confidentialité et nombre de fichiers, archiver et restaurer. Le parcours de référence fonctionne avec le binaire de production, sans session de démonstration.

## Périmètre du moteur

Conserver dans l’application la définition d’un CV public, le choix des champs d’une lettre, la validité d’un lien métier et la notification d’ouverture. Les contraintes de champ, les relations ordonnées, le batch et le service des fichiers existent déjà. Avant d’ajouter un langage de projection ou un système générique de partages, vérifier le besoin sur une deuxième application. Les deux premiers changements ci-dessus peuvent déjà améliorer l’expérience en intervenant uniquement sur l’aide contextuelle et l’administration.
