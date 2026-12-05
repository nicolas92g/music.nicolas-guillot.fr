# Design

## Context

En-tête : nom du site, `<nav>` (Artistes, Styles), puis bloc d'administration (Connexion, ou Nouvelle chanson et Déconnexion), en flexbox qui passe à la ligne. CSP : `default-src 'self'` (pas de script en ligne). Listes : `<a><span class="t">titre</span> <span class="a">artiste</span></a>`.

## Goals / Non-Goals

**Goals:** en-tête sur une ligne sur smartphone ; listes lisibles ; aucun changement sur ordinateur ; fonctionne sans JavaScript.

**Non-Goals:** refonte graphique ; autres pages (la partition passe déjà à la ligne mot par mot).

## Decisions

### D1. Bouton + petit script, menu visible sans JavaScript
Les liens sont enveloppés dans `<div class="menu" id="menu">` (en `display: contents` sur grand écran : disposition inchangée). Un bouton `.burger` (`aria-controls="menu"`, `aria-expanded`) est caché par défaut. `menu.js`, script classique chargé dans `<head>` (petit, mis en cache un an), ajoute la classe `js` à `<html>` avant l'affichage : la CSS ne cache le menu et ne montre le bouton que sous `html.js`, en dessous de 40rem. Sans JavaScript, le menu s'affiche donc comme aujourd'hui. Ouvert, le menu est en `position: absolute` sous l'en-tête (`position: relative`), sur toute la largeur, avec fond, bordure et ombre : il recouvre la page sans la déplacer. Échap et un clic hors du menu le referment.
- *Alternatives* : `<details>` (contenu impossible à forcer visible sur grand écran dans tous les navigateurs) ; case à cocher cachée (accessibilité médiocre).

### D2. Seuil 40rem
L'en-tête complet d'administration mesure environ 30rem ; 40rem couvre tous les smartphones, y compris en paysage pour la plupart, sans toucher aux tablettes et ordinateurs.

### D3. Titre/artiste en flex qui passe à la ligne
Le lien devient `display: flex; flex-wrap: wrap; column-gap`. Le titre et l'artiste sont deux éléments : si leur largeur totale dépasse la ligne, l'artiste passe en dessous, entier. L'espacement horizontal vient de `column-gap` (pas de marge gauche résiduelle quand l'artiste est à la ligne).

## Risks / Trade-offs

- [Script bloquant dans `<head>`] → quelques centaines d'octets, en cache immuable : négligeable ; évite l'affichage fugace du menu déplié.

## Migration Plan

Déploiement normal (`deploy/deployer.sh`).

## Open Questions

Aucune.
