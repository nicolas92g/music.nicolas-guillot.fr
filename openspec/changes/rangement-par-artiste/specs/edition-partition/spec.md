## MODIFIED Requirements

### Requirement: Éditeur texte ChordPro
La page d'édition d'une chanson SHALL présenter le contenu exact de son fichier `.cho` dans une zone de texte modifiable, avec un bouton d'enregistrement et un lien d'annulation qui revient à la page de la chanson sans rien modifier.

#### Scenario: Ouverture de l'éditeur
- **WHEN** l'administrateur ouvre `/moi/exemple/modifier`
- **THEN** la zone de texte contient le fichier `moi/exemple.cho` tel qu'il est sur le disque, lignes `#` comprises

### Requirement: Création d'une chanson
L'administrateur SHALL pouvoir créer une chanson à partir d'un éditeur pré-rempli avec un modèle minimal (titre, artiste, style, un couplet). Le fichier MUST être créé dans le dossier de l'artiste (voir `format-partition`), sous un nom dérivé du titre (minuscules, sans accents, mots séparés par des tirets). Si ce nom est déjà pris dans ce dossier, un suffixe numérique `-2`, `-3`… est ajouté.

#### Scenario: Nouvelle chanson
- **WHEN** l'administrateur crée une chanson de titre « Été indien » et d'artiste « Joe Dassin »
- **THEN** le fichier `joe-dassin/ete-indien.cho` est créé et la chanson est accessible à `/joe-dassin/ete-indien`

#### Scenario: Titre déjà utilisé
- **WHEN** une chanson `joe-dassin/ete-indien` existe et l'administrateur crée une autre chanson de titre « Été indien » et d'artiste « Joe Dassin »
- **THEN** la nouvelle chanson reçoit l'identifiant `joe-dassin/ete-indien-2` et la première n'est pas modifiée

#### Scenario: Même titre, autre artiste
- **WHEN** une chanson `joe-dassin/ete-indien` existe et l'administrateur crée une chanson de titre « Été indien » et d'artiste « Moi »
- **THEN** la nouvelle chanson reçoit l'identifiant `moi/ete-indien`

### Requirement: Identifiant stable
Modifier le titre d'une chanson existante MUST NOT changer son nom de fichier ni son URL.

#### Scenario: Titre corrigé
- **WHEN** l'administrateur remplace le titre de `joe-dassin/ete-indien` par « L'été indien » et enregistre
- **THEN** la chanson reste accessible à `/joe-dassin/ete-indien` et affiche le nouveau titre

### Requirement: Suppression dans une corbeille
L'administrateur SHALL pouvoir supprimer une chanson après une page de confirmation. La suppression MUST déplacer le fichier dans le sous-dossier `.corbeille/<artiste>/` du dossier des partitions, sous un nom horodaté, plutôt que l'effacer. La chanson disparaît alors du site.

#### Scenario: Suppression confirmée
- **WHEN** l'administrateur confirme la suppression de `moi/exemple`
- **THEN** `/moi/exemple` répond 404, la chanson n'apparaît plus dans la navigation, et le fichier se trouve dans `.corbeille/moi/` sous un nom contenant `exemple` et la date

#### Scenario: Restauration manuelle
- **WHEN** l'administrateur replace à la main un fichier de `.corbeille/` dans le dossier des partitions et redémarre le serveur
- **THEN** la chanson réapparaît sur le site

## ADDED Requirements

### Requirement: Changement d'artiste
Enregistrer une chanson dont l'artiste a changé SHALL déplacer son fichier dans le dossier du nouvel artiste, en gardant son nom (suffixe `-2`, `-3`… si ce nom y est déjà pris). L'administrateur MUST être redirigé vers la nouvelle adresse, et l'ancienne répond 404.

#### Scenario: Nouvel artiste
- **WHEN** l'administrateur remplace `{artist: Moi}` par `{artist: Lui}` dans `moi/exemple` et enregistre
- **THEN** le fichier devient `lui/exemple.cho`, l'administrateur arrive sur `/lui/exemple`, et `/moi/exemple` répond 404

#### Scenario: Artiste inchangé
- **WHEN** l'administrateur modifie les paroles de `moi/exemple` sans toucher à l'artiste
- **THEN** le fichier reste `moi/exemple.cho`
