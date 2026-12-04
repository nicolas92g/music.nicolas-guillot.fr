# Design

## Context

Les listes de chansons viennent toutes de `catalog` : la liste triée `sorted`, dont dérivent les regroupements par artiste et par style (qui conservent son ordre). L'administrateur connecté dispose d'une session et d'un jeton anti-falsification ; `store` écrit les fichiers de façon atomique ; la surveillance du dossier (`rechargement-auto`) relit tout fichier modifié.

## Goals / Non-Goals

**Goals:**
- Marquer une chanson d'un clic, sans JavaScript, en gardant le fichier `.cho` comme unique source de vérité.
- Favorites en tête de toutes les listes de chansons, pour tous les visiteurs.

**Non-Goals:**
- Favoris personnels à chaque visiteur ou à chaque navigateur.
- Ordre manuel des favorites (elles restent triées par titre).
- Réordonner la liste affichée au moment du clic.

## Decisions

### D1. Stockage dans le fichier : `{meta: favori}`
La marque est une directive du fichier, placée juste après la ligne de titre lors d'un ajout. Elle suit les renommages, se voit dans l'éditeur, se pose à la main et ne demande aucun nouveau fichier ni aucune nouvelle logique de rechargement.
- *Alternative* : un fichier `songs/.favoris` listant les identifiants, rejetée : la marque serait perdue au renommage, un second fichier serait à surveiller et à sauvegarder.
- Conséquence : basculer le favori modifie le fichier, donc sa version. Un éditeur ouvert sur la même chanson signalera un conflit à l'enregistrement ; c'est rare et le conflit est déjà géré.

### D2. Ajout et retrait du texte dans `chordpro`
`chordpro.SetFavorite(text, fav)` retire toutes les lignes `{meta: favori…}` (insensible à la casse et aux espaces), puis, si `fav`, insère `{meta: favori}` après la première ligne de titre (`{title:` ou `{t:`), ou en tête à défaut. Toutes les autres lignes, commentaires `#` compris, sont conservées à l'identique.

### D3. Requête explicite et idempotente
`POST /chanson/{id}/favori` avec `favori=1` ou `favori=0` (état voulu, et non « basculer ») : un double clic ou un formulaire renvoyé ne produit pas l'effet inverse. Le champ `retour` (chemin de la page d'origine, validé comme les redirections de connexion) permet de revenir à la même page, avec une ancre sur la chanson dans les listes. Routes protégées comme les autres modifications (session + jeton, 404 si l'édition est désactivée).

`store.SetFavorite` lit le fichier sous verrou, applique D2, n'écrit rien si le texte est inchangé, sinon écrit de façon atomique. Le handler analyse le nouveau texte et met le catalogue à jour (`Put`) ; la surveillance relira ensuite le même contenu, sans effet.

### D4. Tri
Le comparateur du catalogue devient : favorite avant non favorite, puis l'ordre actuel (titre normalisé, puis identifiant). Les regroupements héritent de cet ordre sans autre changement.

### D5. Affichage
Un même gabarit d'étoile sert aux listes et à la page chanson ; il est placé à droite (fin de ligne dans les listes, après le titre sur la page chanson). Administrateur : `<button>` dans un petit formulaire, `aria-pressed` et libellé « Ajouter aux favoris » / « Retirer des favoris ». Visiteur : `<span>` décoratif, seulement pour les favorites. Étoile jaune pleine ; étoile « transparente » rendue par le même caractère avec un remplissage transparent et un contour gris (`-webkit-text-stroke`, repli sur ☆ si non pris en charge). Les étoiles ne sont pas imprimées.

### D6. Envoi en arrière-plan, formulaire en repli
Le formulaire de l'étoile reste la base (fonctionne sans JavaScript, redirection vers `retour`). Pour l'administrateur, `favorite.js` intercepte l'envoi, poste le même formulaire avec `fetch` et l'en-tête `Accept: application/json` ; le serveur répond alors `{"favori": true|false}` au lieu de rediriger. Le script met à jour l'étoile (classe, `aria-pressed`, libellé, valeur du champ caché) sans recharger. En cas d'échec, l'étoile garde son état et son infobulle signale l'erreur. La liste n'est pas réordonnée sur place (une ligne qui saute sous le doigt désoriente) : l'ordre est appliqué au prochain affichage. Le script n'est chargé que pour l'administrateur.
- *Alternative* : réordonner la liste immédiatement, rejetée pour la raison ci-dessus.

## Risks / Trade-offs

- [Liste non réordonnée tout de suite] → assumé (D6) ; l'ordre est juste au prochain affichage.
- [Directive inconnue des autres logiciels ChordPro] → `{meta: …}` est prévu pour des métadonnées libres ; les autres logiciels l'ignorent.

## Migration Plan

Aucune : sans directive, aucune chanson n'est favorite.

## Open Questions

Aucune.
