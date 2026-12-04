# sauvegarde Specification

## Purpose

Protège les partitions contre la perte du Raspberry Pi ou de sa carte SD : chaque nuit, un zip du dossier des partitions est envoyé sur Google Drive, et seuls les 7 plus récents sont conservés.

## Requirements

### Requirement: Archive du dossier des partitions
Le programme SHALL proposer une commande qui crée un fichier zip contenant tous les fichiers du dossier des partitions, sous-dossier `.corbeille` compris, avec leurs chemins relatifs au dossier. Les fichiers temporaires d'écriture (`.*.tmp`) MUST être exclus. Le zip MUST être écrit de façon atomique : un zip incomplet n'apparaît jamais sous son nom final.

#### Scenario: Contenu du zip
- **WHEN** le dossier contient `a.cho`, `.corbeille/b-20261204-120000.cho` et un temporaire `.a-123.tmp`
- **THEN** le zip contient `a.cho` et `.corbeille/b-20261204-120000.cho`, avec leur contenu exact, et pas le temporaire

#### Scenario: Dossier introuvable
- **WHEN** le dossier des partitions n'existe pas
- **THEN** la commande échoue avec un message d'erreur et aucun zip n'est créé

### Requirement: Sauvegarde quotidienne sur Google Drive
Une sauvegarde SHALL être lancée automatiquement chaque nuit. Elle MUST créer le zip du jour, nommé `partitions-AAAA-MM-JJ.zip`, le garder sur le Pi et l'envoyer dans un dossier Google Drive configuré. Une sauvegarde manquée (Pi éteint) MUST être rattrapée au démarrage suivant. Plusieurs sauvegardes le même jour remplacent le zip du jour.

#### Scenario: Sauvegarde de la nuit
- **WHEN** le minuteur se déclenche le 4 décembre 2026
- **THEN** `partitions-2026-12-04.zip` est présent sur le Pi et dans le dossier Google Drive

#### Scenario: Envoi impossible
- **WHEN** Google Drive est injoignable au moment de la sauvegarde
- **THEN** la sauvegarde se termine en erreur, l'erreur est visible dans le journal du service, et le zip du jour reste disponible sur le Pi

### Requirement: Conservation de 7 sauvegardes
Après un envoi réussi, le système SHALL supprimer les zips `partitions-*.zip` les plus anciens pour n'en garder que les 7 plus récents, sur le Pi comme sur Google Drive. Aucun autre fichier du dossier de destination MUST NOT être supprimé.

#### Scenario: Huitième sauvegarde
- **WHEN** 7 zips existent et la sauvegarde d'un nouveau jour réussit
- **THEN** le plus ancien est supprimé, il en reste 7, et les autres fichiers du dossier sont intacts
