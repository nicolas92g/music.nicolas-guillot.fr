## MODIFIED Requirements

### Requirement: Liste de toutes les chansons
Le système SHALL lister toutes les chansons chargées : d'abord les chansons favorites, puis les autres, chaque groupe trié par titre dans l'ordre alphabétique sans tenir compte de la casse ni des accents. Chaque entrée MUST afficher le titre, l'artiste s'il existe, et mener à la page de la chanson.

#### Scenario: Tri alphabétique
- **WHEN** le site contient « Été indien », « Avril » et « ballade », dont aucune n'est favorite
- **THEN** elles sont listées dans l'ordre « Avril », « ballade », « Été indien »

#### Scenario: Favorites en tête
- **WHEN** le site contient « Avril », « ballade » et « Été indien », et seule « Été indien » est favorite
- **THEN** elles sont listées dans l'ordre « Été indien », « Avril », « ballade »

### Requirement: Navigation par artiste
Le système SHALL proposer une page listant tous les artistes, triés alphabétiquement, avec pour chacun le nombre de chansons. Chaque artiste MUST mener à une page listant ses chansons, les favorites en tête, chaque groupe trié par titre.

#### Scenario: Chansons d'un artiste
- **WHEN** deux chansons déclarent `{artist: Moi}`
- **THEN** la liste des artistes affiche « Moi (2) », et la page de cet artiste liste ces deux chansons

#### Scenario: Favorite d'un artiste
- **WHEN** un artiste a les chansons « A » et « B », et seule « B » est favorite
- **THEN** la page de cet artiste liste « B » puis « A »

### Requirement: Navigation par style
Le système SHALL proposer une page listant tous les styles, triés alphabétiquement, avec pour chacun le nombre de chansons. Chaque style MUST mener à une page listant ses chansons, les favorites en tête, chaque groupe trié par titre. Une chanson ayant plusieurs styles MUST apparaître dans chacun d'eux.

#### Scenario: Chanson à plusieurs styles
- **WHEN** une chanson déclare les styles « folk » et « rock »
- **THEN** elle apparaît dans la page du style « folk » et dans celle du style « rock »
