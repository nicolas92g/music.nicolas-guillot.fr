## MODIFIED Requirements

### Requirement: Page chanson
Le système SHALL servir une page HTML par chanson, accessible sans authentification. La page MUST afficher le titre, l'artiste s'il existe, le ou les styles s'ils existent, et le contenu de la chanson dans l'ordre du fichier.

#### Scenario: Consultation d'une chanson
- **WHEN** un visiteur ouvre `/moi/exemple`
- **THEN** la page affiche le titre, l'artiste et le contenu de la chanson `moi/exemple.cho`

#### Scenario: Chanson inexistante
- **WHEN** un visiteur ouvre `/moi/inconnue` et aucune chanson ne porte cet identifiant
- **THEN** le serveur répond avec le statut HTTP 404 et une page indiquant que la chanson est introuvable

## ADDED Requirements

### Requirement: Anciennes adresses
Une ancienne adresse `/chanson/<titre>` SHALL rediriger de façon permanente (301) vers `/<artiste>/<titre>` lorsqu'une seule chanson porte ce nom de fichier. Si aucune chanson ne le porte, ou si plusieurs le portent, le serveur MUST répondre 404.

#### Scenario: Lien enregistré
- **WHEN** un visiteur ouvre `/chanson/exemple` et que seule `moi/exemple.cho` porte ce nom
- **THEN** il est redirigé (301) vers `/moi/exemple`

#### Scenario: Nom ambigu
- **WHEN** `moi/exemple.cho` et `lui/exemple.cho` existent et qu'un visiteur ouvre `/chanson/exemple`
- **THEN** le serveur répond 404
