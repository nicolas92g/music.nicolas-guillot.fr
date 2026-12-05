## MODIFIED Requirements

### Requirement: Éditeur texte ChordPro
La page d'édition d'une chanson SHALL présenter, dans son mode « Texte .cho », le contenu exact de son fichier `.cho` dans une zone de texte modifiable. Le mode visuel est décrit dans la spec `edition-visuelle`. La page MUST avoir un bouton d'enregistrement et un lien d'annulation qui revient à la page de la chanson sans rien modifier.

#### Scenario: Ouverture de l'éditeur
- **WHEN** l'administrateur ouvre `/moi/exemple/modifier` et choisit le mode « Texte .cho »
- **THEN** la zone de texte contient le fichier `moi/exemple.cho` tel qu'il est sur le disque, lignes `#` comprises
