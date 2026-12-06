# affichage-partition Specification

## Purpose

Définit comment une chanson est présentée au lecteur : les accords au-dessus des paroles, les sections, les grilles d'accords, les métadonnées et l'indication du capo. L'affichage doit rester lisible sur ordinateur comme sur téléphone.

## Requirements

### Requirement: Page chanson
Le système SHALL servir une page HTML par chanson, accessible sans authentification. La page MUST afficher le titre, l'artiste s'il existe, le ou les styles s'ils existent, et le contenu de la chanson dans l'ordre du fichier.

#### Scenario: Consultation d'une chanson
- **WHEN** un visiteur ouvre `/moi/exemple`
- **THEN** la page affiche le titre, l'artiste et le contenu de la chanson `moi/exemple.cho`

#### Scenario: Chanson inexistante
- **WHEN** un visiteur ouvre `/moi/inconnue` et aucune chanson ne porte cet identifiant
- **THEN** le serveur répond avec le statut HTTP 404 et une page indiquant que la chanson est introuvable

### Requirement: Accords au-dessus des paroles
Le système SHALL afficher chaque accord au-dessus de la lettre sur laquelle il est ancré, quelle que soit la police utilisée. Lorsque deux accords sont trop proches pour être lisibles, le texte entre eux MUST être espacé pour éviter qu'ils se chevauchent.

#### Scenario: Alignement d'un accord
- **WHEN** la ligne `Quand le so[Em]leil` est affichée
- **THEN** « Em » apparaît au-dessus du « l » de « soleil »

#### Scenario: Accords rapprochés
- **WHEN** la ligne `[G]Oh [D]oui` est affichée
- **THEN** les accords G et D sont tous deux lisibles et ne se chevauchent pas

### Requirement: Retour à la ligne sur petit écran
Le système SHALL faire passer à la ligne les lignes trop longues pour l'écran sans séparer un accord de la lettre sur laquelle il est ancré.

#### Scenario: Lecture sur téléphone
- **WHEN** une ligne longue est affichée sur un écran de 360 pixels de large
- **THEN** elle passe à la ligne et chaque accord reste au-dessus de sa lettre, sans défilement horizontal

### Requirement: Sections identifiables
Le système SHALL afficher le libellé de chaque section qui en possède un, et distinguer visuellement les refrains des couplets.

#### Scenario: Refrain mis en valeur
- **WHEN** une chanson contient un couplet et un refrain
- **THEN** le refrain est visuellement distinct du couplet et chaque section affiche son libellé

### Requirement: Affichage des grilles
Le système SHALL afficher les grilles d'accords seuls sous forme de mesures alignées, sans ligne de paroles.

#### Scenario: Grille d'introduction
- **WHEN** une chanson contient la grille `| G . . . | Em . . . |`
- **THEN** la page affiche deux mesures contenant respectivement G et Em, sans ligne de paroles vide

### Requirement: Affichage des commentaires
Le système SHALL afficher les commentaires de la chanson comme des indications, visuellement distinctes des paroles.

#### Scenario: Indication de jeu
- **WHEN** une chanson contient `{comment: Arpèges}`
- **THEN** « Arpèges » est affiché à son emplacement, dans un style différent des paroles

### Requirement: Indication du capo
Lorsqu'une chanson déclare un capo, le système SHALL afficher « Capo N » en tête de la page. Les accords affichés MUST être ceux du fichier, dans la notation choisie par le lecteur et au décalage de transposition courant : le capo n'entraîne aucun calcul ni aucune modification des accords.

#### Scenario: Chanson avec capo
- **WHEN** une chanson déclare `{capo: 2}` et contient l'accord `[G]`, et le lecteur a choisi la notation américaine sans transposer
- **THEN** la page affiche « Capo 2 » et l'accord G

#### Scenario: Capo et notation française
- **WHEN** une chanson déclare `{capo: 2}` et contient l'accord `[G]`, et le lecteur a choisi la notation française
- **THEN** la page affiche « Capo 2 » et l'accord Sol

#### Scenario: Chanson sans capo
- **WHEN** une chanson ne déclare aucun capo
- **THEN** aucune indication de capo n'est affichée

### Requirement: Affichage de la tonalité
Lorsqu'une chanson déclare une tonalité, le système SHALL l'afficher en tête de la page, dans la notation choisie par le lecteur.

#### Scenario: Tonalité déclarée
- **WHEN** une chanson déclare `{key: A}` et le lecteur a choisi la notation américaine
- **THEN** la page affiche la tonalité A

#### Scenario: Tonalité en notation française
- **WHEN** une chanson déclare `{key: A}` et le lecteur a choisi la notation française
- **THEN** la page affiche la tonalité La

### Requirement: Taille de la partition
Sur téléphone, la partition SHALL s'afficher avec une police plus petite que sur grand écran, pour limiter le défilement. Le lecteur SHALL pouvoir réduire ou agrandir la partition (paroles, accords, grilles) par paliers de 10 %, de 60 % à 160 %, et revenir à 100 %. Le choix MUST être mémorisé dans le navigateur et appliqué à toutes les chansons dès l'affichage.

#### Scenario: Taille réduite mémorisée
- **WHEN** le lecteur réduit la partition à 80 % puis ouvre une autre chanson
- **THEN** cette chanson s'affiche aussi à 80 %

#### Scenario: Limites
- **WHEN** la partition est à 160 %
- **THEN** le bouton d'agrandissement est inactif

### Requirement: Anciennes adresses
Une ancienne adresse `/chanson/<titre>` SHALL rediriger de façon permanente (301) vers `/<artiste>/<titre>` lorsqu'une seule chanson porte ce nom de fichier. Si aucune chanson ne le porte, ou si plusieurs le portent, le serveur MUST répondre 404.

#### Scenario: Lien enregistré
- **WHEN** un visiteur ouvre `/chanson/exemple` et que seule `moi/exemple.cho` porte ce nom
- **THEN** il est redirigé (301) vers `/moi/exemple`

#### Scenario: Nom ambigu
- **WHEN** `moi/exemple.cho` et `lui/exemple.cho` existent et qu'un visiteur ouvre `/chanson/exemple`
- **THEN** le serveur répond 404
