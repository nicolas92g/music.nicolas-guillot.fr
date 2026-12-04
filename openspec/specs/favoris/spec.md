# favoris Specification

## Purpose

Permet à l'administrateur de marquer des chansons comme favorites d'un clic sur une étoile, pour qu'elles apparaissent en tête des listes pour tous les visiteurs.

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
