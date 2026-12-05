## ADDED Requirements

### Requirement: Menu compact sur petit écran
Sur un écran de 40rem de large ou moins, les liens de l'en-tête SHALL être regroupés dans un menu ouvert et fermé par un bouton « Menu », le nom du site restant visible, de sorte que l'en-tête tienne sur une seule ligne. Le bouton MUST indiquer son état (`aria-expanded`) et la touche Échap MUST refermer le menu. Sur un écran plus large, les liens SHALL rester affichés directement dans l'en-tête. Sans JavaScript, tous les liens MUST rester accessibles.

#### Scenario: Smartphone
- **WHEN** l'utilisateur ouvre le site sur un écran de 375 px de large
- **THEN** l'en-tête tient sur une ligne (nom du site et bouton Menu) et les liens apparaissent par-dessus la page, sous l'en-tête, quand il touche le bouton, sans que le contenu ne bouge

#### Scenario: Ordinateur
- **WHEN** l'utilisateur ouvre le site sur un écran large
- **THEN** les liens sont affichés dans l'en-tête et aucun bouton Menu n'apparaît

### Requirement: Menu par-dessus la page
Le menu ouvert sur petit écran SHALL s'afficher par-dessus la page, juste sous l'en-tête et sur toute la largeur, sans déplacer le contenu de la page.

#### Scenario: Ouverture du menu
- **WHEN** l'utilisateur ouvre le menu sur un smartphone
- **THEN** les liens recouvrent le haut de la page sous l'en-tête et le contenu reste à sa place

### Requirement: Titre et artiste dans les listes
Dans les listes de chansons, l'artiste SHALL être affiché sur la même ligne que le titre seulement si les deux tiennent entièrement sur cette ligne ; sinon l'artiste MUST passer sur la ligne suivante, sous le titre.

#### Scenario: Titre long sur smartphone
- **WHEN** une chanson au titre long est listée sur un écran étroit
- **THEN** le titre occupe sa ligne et l'artiste est affiché en dessous

#### Scenario: Titre court
- **WHEN** le titre et l'artiste tiennent ensemble sur la ligne
- **THEN** ils sont affichés côte à côte
