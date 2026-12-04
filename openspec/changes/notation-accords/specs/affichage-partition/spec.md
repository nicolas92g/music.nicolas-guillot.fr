# Spec Delta

## MODIFIED Requirements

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
