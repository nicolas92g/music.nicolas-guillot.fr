# Proposal

## Why

Les chansons jouées le plus souvent se perdent dans la liste alphabétique. L'administrateur veut pouvoir en marquer certaines comme favorites, d'un clic sur une étoile, pour qu'elles apparaissent en tête des listes, pour lui comme pour les visiteurs.

## What Changes

- Une chanson peut être marquée comme favorite. La marque est stockée dans son fichier, par la directive `{meta: favori}` : elle suit la chanson si le fichier est renommé et peut être posée ou retirée à la main.
- L'administrateur connecté voit un bouton étoile à droite de chaque chanson dans les listes (accueil, artiste, style) et à droite du titre sur la page de la chanson : jaune pour une favorite, transparente (simple contour) sinon. Un clic ajoute ou retire la chanson des favoris sans recharger la page : seule l'étoile change.
- Les visiteurs voient une étoile jaune, non cliquable, au même endroit pour les chansons favorites ; rien pour les autres.
- Dans toutes les listes de chansons (accueil, page d'un artiste, page d'un style), les favorites apparaissent en premier, triées par titre, suivies des autres, triées par titre.
- Le bouton est un formulaire protégé par le jeton anti-falsification. Avec JavaScript, il est envoyé en arrière-plan ; sans JavaScript, il fonctionne quand même, par un rechargement de la page.

## Capabilities

### New Capabilities
- `favoris` : marque favori d'une chanson, stockage dans le fichier, bouton étoile réservé à l'administrateur, affichage pour les visiteurs.

### Modified Capabilities
- `navigation` : l'ordre des listes de chansons (accueil, artiste, style) place les favorites en tête.

## Impact

- `internal/chordpro` : lecture de `{meta: favori}`, ajout ou retrait de la directive dans un texte.
- `internal/catalog` : tri des chansons favorites en tête.
- `internal/store` : écriture atomique de la marque.
- `internal/web` : route `POST /chanson/{id}/favori` (réponse JSON pour les requêtes en arrière-plan), étoiles dans les listes et sur la page chanson, styles, petit script `favorite.js` chargé pour l'administrateur seulement.
- Aucune dépendance nouvelle.
