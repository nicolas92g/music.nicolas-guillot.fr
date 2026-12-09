# edition-visuelle Specification

## Purpose

Permet à l'administrateur de modifier une partition sans écrire de ChordPro : accords, paroles, sections, métadonnées et grilles se manipulent directement, et le texte brut reste accessible.

## Requirements

### Requirement: Deux modes d'édition
Les pages d'édition et de création SHALL afficher d'abord l'éditeur visuel, avec un onglet « Texte .cho » qui présente le texte brut. Passer d'un mode à l'autre MUST conserver toutes les modifications en cours. Sans JavaScript, seul le texte brut MUST être proposé.

#### Scenario: Ouverture
- **WHEN** l'administrateur ouvre `/moi/exemple/modifier`
- **THEN** l'éditeur visuel affiche les sections, paroles et accords de la chanson, et un onglet « Texte .cho » est disponible

#### Scenario: Aller-retour entre les modes
- **WHEN** l'administrateur ajoute un accord dans l'éditeur visuel, passe en mode texte, modifie une ligne puis revient en mode visuel
- **THEN** l'accord ajouté et la ligne modifiée sont tous deux présents

#### Scenario: Sans JavaScript
- **WHEN** la page d'édition est ouverte sans JavaScript
- **THEN** la zone de texte brut est affichée et l'enregistrement fonctionne comme avant

### Requirement: Ajouter et modifier un accord
L'administrateur SHALL pouvoir ajouter un accord sur n'importe quelle lettre des paroles, et modifier le nom d'un accord existant. La saisie MUST accepter la notation française (« Sol », « Rém ») et américaine (« G », « Dm »). L'accord est enregistré en notation américaine. Un accord invalide MUST être signalé avant l'enregistrement.

#### Scenario: Ajout en notation française
- **WHEN** l'administrateur touche la lettre « s » de « soleil » et saisit « Sol »
- **THEN** l'accord apparaît au-dessus de « s », et le texte enregistré contient `[G]soleil`

#### Scenario: Accord invalide
- **WHEN** l'administrateur saisit « Gx# »
- **THEN** l'accord est signalé comme invalide et l'enregistrement est refusé avec le même message qu'en mode texte

### Requirement: Supprimer et déplacer un accord
L'administrateur SHALL pouvoir supprimer un accord, et le déplacer d'une syllabe ou d'une lettre vers la gauche ou la droite dans sa ligne, au toucher comme au clavier. Le déplacement est aussi possible par glisser-déposer à la souris.

#### Scenario: Déplacement d'une syllabe
- **WHEN** l'accord G est sur « so » de « soleil » et l'administrateur le déplace d'une syllabe vers la droite
- **THEN** il se trouve sur « leil »

#### Scenario: Suppression
- **WHEN** l'administrateur supprime l'accord G de `[G]soleil`
- **THEN** la ligne devient `soleil`

### Requirement: Modifier les paroles
L'administrateur SHALL pouvoir modifier le texte d'une ligne, en ajouter une et en supprimer une. Les accords d'une ligne modifiée MUST rester sur les mêmes lettres quand celles-ci existent toujours. Un accord dont la lettre a été effacée MUST être reporté sur la lettre suivante, ou en fin de ligne.

#### Scenario: Mot inséré avant un accord
- **WHEN** la ligne `Quand le [G]soleil` devient « Quand le beau soleil »
- **THEN** l'accord G reste sur « soleil »

#### Scenario: Lettre de l'accord effacée
- **WHEN** l'administrateur efface le mot qui portait un accord
- **THEN** l'accord passe sur la lettre qui suit, et n'est pas perdu

### Requirement: Gérer les sections
L'administrateur SHALL pouvoir ajouter un couplet, un refrain ou un pont, supprimer une section, la déplacer vers le haut ou vers le bas, et modifier son libellé.

#### Scenario: Nouveau couplet
- **WHEN** l'administrateur ajoute un couplet après le couplet 2
- **THEN** une section vide de type couplet apparaît à cet endroit, et le fichier enregistré contient `{start_of_verse: …}` et `{end_of_verse}` à la même position

#### Scenario: Réordonner
- **WHEN** l'administrateur déplace le pont au-dessus du dernier refrain
- **THEN** l'ordre est le même dans l'aperçu et dans le fichier enregistré

### Requirement: Formulaire des métadonnées
L'éditeur visuel SHALL présenter le titre, l'artiste, les styles, le capo et la tonalité dans des champs de formulaire. Le titre MUST être obligatoire. Plusieurs styles MUST pouvoir être saisis : chaque style choisi est une étiquette qu'on peut retirer, et une liste déroulante SHALL proposer les styles déjà utilisés sur le site (sauf ceux déjà choisis), ainsi qu'un choix « Nouveau style… » pour en saisir un autre. Un même style MUST NOT être ajouté deux fois (casse ignorée).

#### Scenario: Nouveau style
- **WHEN** l'administrateur ajoute le style « folk » à une chanson qui a déjà « rock »
- **THEN** le fichier enregistré contient `{meta: style rock}` et `{meta: style folk}`

#### Scenario: Style existant proposé
- **WHEN** des chansons du site ont les styles « folk » et « rock », et que l'administrateur ouvre une chanson qui a déjà « rock »
- **THEN** la liste déroulante des styles propose « folk » et « Nouveau style… », mais pas « rock »

### Requirement: Éditer les grilles
L'éditeur visuel SHALL permettre de modifier une grille d'accords : ajouter ou supprimer une ligne ou une mesure, modifier les temps d'une mesure (accords et prolongations « . ») et l'annotation d'une ligne (par exemple « x2 »).

#### Scenario: Mesure ajoutée
- **WHEN** l'administrateur ajoute une mesure « D . . . » à la fin d'une ligne de grille `| G . . . | C . . . |`
- **THEN** la ligne enregistrée est `| G . . . | C . . . | D . . . |`

### Requirement: Contenu non représenté conservé
Les lignes que l'éditeur visuel ne représente pas SHALL être conservées dans le fichier enregistré, à leur place. Il s'agit des commentaires `#`, des directives inconnues, et des métadonnées autres que style, favori et synchronisation. Une chanson ouverte puis enregistrée sans modification MUST produire un texte dont l'affichage est identique.

#### Scenario: Commentaire personnel
- **WHEN** une chanson contient `# accordage en ré` et l'administrateur modifie un accord dans l'éditeur visuel
- **THEN** le fichier enregistré contient toujours `# accordage en ré`

#### Scenario: Aucune modification
- **WHEN** l'administrateur ouvre une chanson dans l'éditeur visuel et l'enregistre sans rien changer
- **THEN** la page de la chanson est identique avant et après

### Requirement: Modifications non enregistrées
L'éditeur SHALL demander une confirmation avant de quitter la page lorsque des modifications n'ont pas été enregistrées.

#### Scenario: Départ accidentel
- **WHEN** l'administrateur a déplacé un accord et clique sur « Annuler » ou ferme l'onglet
- **THEN** le navigateur demande une confirmation avant de quitter

### Requirement: Utilisable sur téléphone
Toutes les opérations de l'éditeur visuel SHALL être réalisables au toucher sur un écran de 375 px de large, sans défilement horizontal de la page.

#### Scenario: Ajout d'un accord sur téléphone
- **WHEN** l'administrateur, sur un téléphone, touche une lettre puis choisit un accord
- **THEN** l'accord est ajouté sans recours au glisser-déposer ni au clavier physique

### Requirement: Numéros de ligne
L'éditeur SHALL montrer, pour chaque ligne de la partition, son numéro dans le texte ChordPro, discrètement et dans la marge. C'est le numéro du texte qui serait enregistré, recalculé après chaque modification. Dans l'onglet visuel, chaque ligne de paroles, de commentaire ou de grille porte son numéro. L'onglet texte MUST indiquer la ligne du curseur, par exemple « Ligne 12 ».

#### Scenario: Numéro d'une ligne de paroles
- **WHEN** la 12e ligne du fichier est la première ligne de paroles du refrain
- **THEN** l'éditeur visuel affiche « 12 » dans la marge de cette ligne

#### Scenario: Après insertion
- **WHEN** l'administrateur ajoute une ligne de paroles avant la ligne 12
- **THEN** l'ancienne ligne 12 est désormais numérotée 13

#### Scenario: Curseur dans le texte
- **WHEN** le curseur est placé sur la 7e ligne de l'onglet « Texte .cho »
- **THEN** l'indication « Ligne 7 » s'affiche sous la zone de texte
