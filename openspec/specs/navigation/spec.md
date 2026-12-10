# navigation Specification

## Purpose

Permet de retrouver une chanson parmi toutes celles du site : par la liste complète, par artiste ou par style. Ces pages sont publiques et reflètent le contenu du dossier des partitions.

## Requirements

### Requirement: Page d'accueil
La page d'accueil (`/`) SHALL donner accès à la liste de toutes les chansons, à la liste des artistes et à la liste des styles. Quand le site a des chansons, elle MUST d'abord présenter, dans cet ordre :
- le nombre de chansons, d'artistes et de styles, avec un bouton « Une chanson au hasard » ;
- « Au hasard » : 8 chansons tirées au hasard, en grille symétrique (2 colonnes sur téléphone, 4 sur grand écran) à chaque visite, avec titre, artiste, styles et tonalité, et un lien « Autres suggestions » qui recharge la page ;
- « Artistes » : 6 artistes au plus tirés au hasard, affichés du plus fourni au moins fourni, chacun avec son nombre de chansons et 3 de ses chansons tirées au hasard ;
- « Styles » : les 12 styles les plus fournis, avec leur nombre de chansons.

La liste complète des chansons suit, sous « Toutes les chansons ». « Artiste inconnu » et « Sans style » ne sont ni comptés ni proposés. La page MUST NOT être gardée en cache, pour que la sélection change à chaque visite.

#### Scenario: Accès aux regroupements
- **WHEN** un visiteur ouvre `/`
- **THEN** il voit la sélection au hasard, la liste des chansons et des liens vers les listes des artistes et des styles

#### Scenario: Nouvelle sélection
- **WHEN** le site contient 10 chansons et que le visiteur clique « Autres suggestions »
- **THEN** la page affiche 8 chansons tirées de nouveau au hasard

### Requirement: Chanson au hasard
L'adresse `/hasard` SHALL rediriger vers une chanson tirée au hasard, sans mise en cache. Sans aucune chanson, elle MUST rediriger vers l'accueil.

#### Scenario: Bouton de l'accueil
- **WHEN** un visiteur clique « Une chanson au hasard »
- **THEN** la page d'une chanson du site s'ouvre

### Requirement: Liste de toutes les chansons
Le système SHALL lister toutes les chansons chargées : d'abord les chansons favorites, puis les autres, chaque groupe trié par titre dans l'ordre alphabétique sans tenir compte de la casse ni des accents. Chaque entrée MUST afficher le titre, l'artiste s'il existe, et mener à la page de la chanson.

#### Scenario: Tri alphabétique
- **WHEN** le site contient « Été indien », « Avril » et « ballade », dont aucune n'est favorite
- **THEN** elles sont listées dans l'ordre « Avril », « ballade », « Été indien »

#### Scenario: Favorites en tête
- **WHEN** le site contient « Avril », « ballade » et « Été indien », et seule « Été indien » est favorite
- **THEN** elles sont listées dans l'ordre « Été indien », « Avril », « ballade »

### Requirement: Navigation par artiste
Le système SHALL proposer une page listant tous les artistes, du plus grand nombre de chansons au plus petit (à égalité, par ordre alphabétique), avec pour chacun le nombre de chansons. « Artiste inconnu » MUST rester en dernier. Chaque artiste MUST mener à une page listant ses chansons, les favorites en tête, chaque groupe trié par titre.

#### Scenario: Artistes les plus fournis en tête
- **WHEN** « Zoé » a 2 chansons, « Bob » et « Ana » 1 chacun, et 3 chansons n'ont pas d'artiste
- **THEN** la liste des artistes est « Zoé », « Ana », « Bob », « Artiste inconnu »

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

### Requirement: Chansons sans artiste ou sans style
Les chansons sans artiste SHALL être regroupées sous « Artiste inconnu » dans la navigation par artiste. Les chansons sans style SHALL être regroupées sous « Sans style » dans la navigation par style.

#### Scenario: Chanson sans style
- **WHEN** une chanson ne déclare aucun style
- **THEN** elle apparaît dans le groupe « Sans style »

### Requirement: Regroupement insensible à la casse
Deux valeurs d'artiste ou de style qui ne diffèrent que par la casse ou les espaces en début et en fin SHALL être considérées comme identiques.

#### Scenario: Casse différente
- **WHEN** une chanson déclare `{artist: moi}` et une autre `{artist: Moi }`
- **THEN** la liste des artistes ne contient qu'un seul artiste regroupant les deux chansons

### Requirement: Prise en compte des fichiers ajoutés
Les pages de navigation et les pages chanson SHALL refléter le contenu du dossier des partitions sans redémarrage du serveur : un fichier `.cho` ajouté, modifié, renommé, déplacé ou supprimé MUST être pris en compte en quelques secondes au plus, y compris dans un sous-dossier d'artiste créé pendant que le serveur tourne. Un fichier mal placé est d'abord rangé (voir `format-partition`). Les sous-dossiers cachés (dont `.corbeille`) et les autres fichiers sont ignorés.

#### Scenario: Ajout d'un fichier à la main
- **WHEN** un fichier `.cho` est copié à la racine du dossier des partitions pendant que le serveur tourne
- **THEN** il est rangé dans le dossier de son artiste, et la nouvelle chanson apparaît dans la liste et dans les regroupements correspondants, sans redémarrage

#### Scenario: Nouveau dossier d'artiste
- **WHEN** un dossier `lui/` contenant `chanson.cho`, d'artiste « Lui », est copié dans le dossier des partitions pendant que le serveur tourne
- **THEN** la chanson est accessible à `/lui/chanson`, sans redémarrage

#### Scenario: Modification à la main
- **WHEN** l'artiste d'un fichier `.cho` est modifié dans un éditeur de texte puis enregistré
- **THEN** le fichier est déplacé dans le dossier du nouvel artiste, et la page de la chanson (à sa nouvelle adresse) et la navigation par artiste affichent le nouvel artiste, sans redémarrage

#### Scenario: Suppression à la main
- **WHEN** un fichier `.cho` est supprimé du dossier
- **THEN** sa page répond 404 et la chanson disparaît de la navigation

#### Scenario: Renommage
- **WHEN** le fichier `moi/exemple.cho` est renommé en `moi/autre.cho`
- **THEN** la chanson est accessible à `/moi/autre` et `/moi/exemple` répond 404

#### Scenario: Restauration depuis la corbeille
- **WHEN** un fichier de `.corbeille/` est replacé dans le dossier des partitions
- **THEN** il est rangé dans le dossier de son artiste et la chanson réapparaît sur le site, sans redémarrage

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
