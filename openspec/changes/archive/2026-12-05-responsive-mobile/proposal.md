# Proposal

## Why

Sur un smartphone, les liens de l'en-tête (Artistes, Styles, Connexion ou Nouvelle chanson et Déconnexion) ne tiennent pas sur une ligne et passent à la ligne, ce qui encombre le haut de chaque page. Dans les listes, le titre et l'artiste sont collés sur la même ligne et se mélangent quand la place manque.

## What Changes

- Sur petit écran, les liens de l'en-tête sont regroupés dans un menu « burger » ouvert par un bouton ; le nom du site reste visible. Sur grand écran, rien ne change.
- Sans JavaScript, le menu reste affiché en entier (comme aujourd'hui).
- Dans les listes de chansons, l'artiste passe sous le titre dès que les deux ne tiennent pas ensemble sur une ligne.

## Capabilities

### New Capabilities

Aucune.

### Modified Capabilities
- `navigation` : en-tête compact sur petit écran, disposition titre/artiste des listes.

## Impact

- `internal/web/templates/base.html`, `internal/web/static/style.css`, nouveau `internal/web/static/menu.js`.
- Aucune dépendance nouvelle ; la politique de sécurité (CSP) reste inchangée (script servi par le site).
