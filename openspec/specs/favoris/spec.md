# favoris Specification

## Purpose

Permet à l'administrateur de marquer des chansons comme favorites d'un clic sur une étoile, pour qu'elles apparaissent en tête des listes pour tous les visiteurs, ou à l'inverse de les mettre en retrait, pour qu'elles ne soient jamais mises en avant.

## Requirements

### Requirement: Marque favori dans le fichier
Une chanson SHALL être favorite si son fichier contient la directive `{meta: favori}`. Le système MUST lire cette directive comme les autres métadonnées ; elle n'est pas affichée en tant que style ou texte.

#### Scenario: Favori posé à la main
- **WHEN** un fichier contient `{meta: favori}`
- **THEN** la chanson est considérée comme favorite

#### Scenario: Fichier renommé
- **WHEN** le fichier d'une chanson favorite est renommé
- **THEN** la chanson reste favorite

### Requirement: Étoile pour l'administrateur
Pour l'administrateur connecté, chaque chanson SHALL avoir un bouton étoile à sa droite dans les listes (accueil, page d'un artiste, page d'un style) et à droite de son titre sur sa page. L'étoile MUST être jaune pour une favorite et transparente (contour seul) sinon. Un clic MUST ajouter la chanson aux favoris ou l'en retirer, en écrivant ou supprimant la directive dans le fichier de façon atomique.

#### Scenario: Ajout aux favoris depuis la liste
- **WHEN** l'administrateur clique sur l'étoile transparente à droite de « Exemple » dans la liste des chansons
- **THEN** le fichier `exemple.cho` contient `{meta: favori}`, l'étoile devient jaune, et « Exemple » est en tête de la liste au prochain affichage

#### Scenario: Retrait depuis la page de la chanson
- **WHEN** l'administrateur clique sur l'étoile jaune à droite du titre d'une chanson favorite
- **THEN** la directive `{meta: favori}` est retirée du fichier, le reste du fichier est inchangé, et l'étoile devient transparente

#### Scenario: Requête sans session ou sans jeton
- **WHEN** une requête de changement de favori arrive sans session valide ou sans jeton anti-falsification
- **THEN** le serveur répond 403 et le fichier n'est pas modifié

### Requirement: Bascule sans rechargement
Le clic sur l'étoile SHALL mettre l'étoile à jour sans recharger la page ; la chanson garde sa place dans la liste affichée. Sans JavaScript, le clic MUST fonctionner par un envoi de formulaire classique qui ramène à la page d'origine.

#### Scenario: Clic avec JavaScript
- **WHEN** l'administrateur clique sur une étoile dans la liste des chansons
- **THEN** la page n'est pas rechargée, ne défile pas, et seule l'étoile change d'état

#### Scenario: Navigateur sans JavaScript
- **WHEN** l'administrateur clique sur une étoile alors que JavaScript est désactivé
- **THEN** le favori est enregistré et la page d'origine se réaffiche avec l'étoile à jour

### Requirement: Étoile pour les visiteurs
Pour un visiteur non connecté, les chansons favorites SHALL avoir une étoile jaune non cliquable à leur droite dans les listes et à droite de leur titre sur leur page. Aucune étoile MUST NOT être affichée pour les autres chansons.

#### Scenario: Visiteur
- **WHEN** un visiteur ouvre la liste des chansons, qui contient une favorite
- **THEN** une étoile jaune est affichée à droite de la favorite, aucun bouton n'est affiché et les autres chansons n'ont pas d'étoile

### Requirement: Mise en retrait
Une chanson SHALL être en retrait si son fichier contient la directive `{meta: retrait}` : c'est l'inverse d'un favori. Les deux marques s'excluent :
- poser l'une MUST retirer l'autre du fichier ;
- un fichier qui porte les deux est lu comme favori.

L'administrateur connecté MUST disposer d'un bouton flèche « ↓ » à gauche de l'étoile, dans les listes et à côté du titre de la chanson : discret hors retrait, accentué en retrait. Il bascule sans rechargement, comme l'étoile, et fonctionne sans JavaScript par un envoi de formulaire. L'éditeur visuel MUST proposer une case « En retrait », exclusive avec « Favori ». Les visiteurs ne voient pas ce bouton.

#### Scenario: Mise en retrait d'une favorite
- **WHEN** l'administrateur clique sur la flèche d'une chanson favorite
- **THEN** le fichier contient `{meta: retrait}` et plus `{meta: favori}`, la flèche est accentuée et l'étoile devient transparente, sans rechargement

#### Scenario: Retour en favori
- **WHEN** l'administrateur clique sur l'étoile d'une chanson en retrait
- **THEN** la chanson devient favorite et n'est plus en retrait

### Requirement: Chansons en retrait jamais mises en avant
Une chanson en retrait MUST NOT être proposée :
- dans la sélection « Au hasard » de l'accueil ;
- parmi les chansons citées sous un artiste sur l'accueil (un artiste dont toutes les chansons sont en retrait n'y figure pas) ;
- par « Une chanson au hasard » (`/hasard`).

Dans les listes (accueil, page d'un artiste, page d'un style), les chansons en retrait SHALL venir en dernier, repliées sous « En retrait (N) » et estompées, triées par titre. Leur page reste accessible, et elles restent comptées dans les nombres de chansons.

#### Scenario: Liste d'un artiste
- **WHEN** un artiste a les chansons « A » (favorite), « B » et « C » (en retrait)
- **THEN** sa page liste « A » puis « B », et « C » sous « En retrait (1) », replié

#### Scenario: Hasard
- **WHEN** toutes les chansons sauf « B » sont en retrait et qu'un visiteur ouvre `/hasard`
- **THEN** la page de « B » s'ouvre
