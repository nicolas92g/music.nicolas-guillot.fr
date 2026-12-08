## ADDED Requirements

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
