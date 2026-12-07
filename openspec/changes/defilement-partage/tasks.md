# Tasks

## 1. Socle

- [x] 1.1 Ajouter la dépendance `rsc.io/qr` (`go get`, `go mod tidy`) et vérifier que `go build ./...` passe avec `GOTOOLCHAIN=local`, y compris en compilation croisée ARM (`GOARCH=arm64`)
- [x] 1.2 `catalog.ArtistDir` : nom réservé `seance` (→ `seance-2`) ; test « Nom réservé par la séance »

## 2. Paquet `internal/seance` (modèle en mémoire, sans HTTP)

- [x] 2.1 `Hub` et `Room` :
  - `Open(rôle)` ferme la séance précédente ;
  - code d'invitation de 128 bits (`crypto/rand`, base64url), comparé en temps constant ;
  - participants avec jeton propre et rôle, 10 au plus ;
  - `Join`, `SetRole`, `Leave`, `Close`.

  Tests : séance unique, code faux, séance pleine (« Séance complète »), sortie, jetons distincts.
- [x] 2.2 Flux et diffusion :
  - un flux par participant, le plus récent remplace l'ancien ;
  - canal de position de capacité 1 où le plus récent l'emporte, canal séparé pour `presence` et `fin` ;
  - relais aux seuls flux de la même chanson, jamais à l'émetteur ;
  - dernière position gardée par chanson et remise à l'arrivée ;
  - nombre de présents par chanson ;
  - « chanson de la séance » (flux de l'administrateur, sinon dernière position).

  Tests : chansons différentes isolées, rafale de positions où le dernier l'emporte sans blocage, remplacement de flux.
- [x] 2.3 Règles : positions refusées pour un suiveur, débit limité à 20 par seconde et par participant (seau à jetons) ; tests
- [x] 2.4 Expiration :
  - balayage par minute, fin après 2 h sans activité, ou 12 h après l'ouverture ;
  - `Close` du `Hub` pour l'arrêt du serveur ;
  - fermeture des flux avec `fin`.

  Tests avec une horloge injectée.

## 3. Repères de la page chanson

- [x] 3.1 Numéroter les repères au rendu (`data-r` sur les titres de section, lignes, commentaires, espaces et rangées de grille, dans l'ordre du document) ; fonction Go qui compte les repères d'une chanson avec la même règle. Test qui vérifie, sur plusieurs chansons (grilles, commentaires, accords seuls, `{chorus}`), que le nombre de `data-r` du HTML rendu égale le compte, et que les numéros se suivent
- [x] 3.2 `static/seance-ancre.js` : fonctions pures pour lire la position (premier repère visible dont le bas dépasse le haut de l'écran, part bornée à [0, 1], repères masqués ignorés) et pour la cible de défilement (repère visible suivant si masqué, borne au dernier repère). Tests `node --test` dans `internal/web/jstest/` : écrans de hauteurs différentes, repère masqué, haut et bas de page

## 4. Routes HTTP

- [x] 4.1 Page « Séance » (`GET`/`POST /seance`, `POST /seance/terminer`) :
  - réservée à l'administrateur, avec CSRF et `no-store` ;
  - formulaire de rôle ;
  - invitation avec le QR code en SVG (niveau M) et le lien `…/seance/rejoindre#code` ;
  - participants et rôles ;
  - « Terminer » ;
  - cookie de participant posé pour l'administrateur.

  Lien « Séance » dans le menu de l'administrateur. Tests Go : visiteur refusé (redirection ou 403), ouverture, nouvelle séance qui termine l'ancienne, lien absent pour un visiteur, SVG présent et code seulement dans le corps de la page.
- [x] 4.2 Rejoindre (`GET`/`POST /seance/rejoindre`) :
  - page publique sans secret ;
  - `POST` JSON `{code, role}` ;
  - contrôles de type, d'`Origin` et de taille ;
  - limiteur par IP (instance dédiée de `auth.Limiter`) ;
  - cookie `seance` (`HttpOnly`, `SameSite=Strict`, `Secure` en HTTPS, expiration de la séance) ;
  - réponse `{suite}` vers la chanson de la séance ou l'accueil.

  Tests : bon code, mauvais code, séance terminée, séance pleine, blocage après 5 échecs, `Content-Type` non JSON refusé, `Origin` étranger refusé, cookie conforme.
- [x] 4.3 Flux `GET /seance/flux?chanson=` :
  - cookie exigé (401 sinon), chanson existante ;
  - `SetWriteDeadline` levé ;
  - en-têtes `text/event-stream` et `Cache-Control: no-cache, no-transform` ;
  - ping toutes les 20 s (réglable en test) ;
  - événements `position`, `presence` et `fin`.

  Tests avec `httptest.NewServer` et un vrai client en flux : réception d'une position, présence, fin à la clôture, flux remplacé.
- [x] 4.4 `POST /seance/position`, `/seance/role` et `/seance/quitter` :
  - JSON, `Origin` et taille contrôlés ;
  - position vérifiée (chanson existante, `ligne` dans le compte des repères, `part` dans [0, 1]) ;
  - suiveur refusé (403) ;
  - débit dépassé (429) ;
  - sortie qui efface le cookie.

  Tests de chaque refus et du relais de bout en bout entre deux participants.
- [x] 4.5 Page chanson d'un participant :
  - `data-seance` sur le `<body>` ;
  - script `seance.js` chargé ;
  - `no-store` ;
  - rien de changé pour un visiteur hors séance (test de non-régression du HTML visiteur).
- [x] 4.6 `cmd/partitions` : `srv.RegisterOnShutdown(hub.Close)`. Test qui démarre le serveur avec un flux ouvert, lance l'arrêt et vérifie qu'il se termine en moins de 2 s

## 5. Client `static/seance.js` et styles

- [x] 5.1 Flux `EventSource` sur la chanson ouverte, application des positions par `seance-ancre.js` (défilement doux sous un écran, immédiat au-delà), position reçue à l'arrivée, sortie sur `fin` ou 401
- [x] 5.2 Pilote :
  - émission au plus toutes les 100 ms ;
  - aucun écho des défilements appliqués (`scrollend`, sinon 150 ms) ;
  - réception ignorée pendant un geste local et la seconde qui suit.
- [x] 5.3 Suiveur : un geste local met le suivi en pause, et « Reprendre le suivi » replace à la dernière position reçue
- [x] 5.4 Pastille fixe (rôle, nombre de présents sur la chanson) et panneau (Pilote / Suiveur, « Quitter la séance », lien « Séance » pour l'administrateur). Styles adaptés au téléphone, masqués à l'impression, aucun défilement horizontal à 375 px
- [x] 5.5 Écran allumé : Wake Lock tant que le flux est ouvert et la page visible, redemandé à `visibilitychange`, relâché à la sortie, indication quand le navigateur ne le permet pas
- [x] 5.6 Pages « Séance » et « Rejoindre » :
  - partage (`navigator.share`, sinon copie) ;
  - lecture du code dans `location.hash`, envoi, puis effacement de l'adresse (`history.replaceState`) ;
  - choix du rôle, inverse de celui de l'administrateur par défaut ;
  - messages d'erreur (lien périmé, séance complète, trop d'essais).

## 5 bis. Rejoindre le pilote

- [x] 5.7 `Hub` : chanson du pilote (dernier pilote à avoir défilé s'il a une chanson ouverte, sinon pilote arrivé le plus récemment), annoncée à tous les flux quand elle change ; flux sans chanson pour les pages hors chanson. Tests : changement de chanson, de rôle, départ du pilote, pas d'annonce inutile
- [x] 5.8 Flux : événement `pilote` `{chanson, titre}` ; `chanson` vide accepté. Pastille et `seance.js` sur l'accueil, les listes et les chansons, pas sur les pages d'édition. Tests Go
- [x] 5.9 Client : bouton « Rejoindre le pilote · titre » pour un suiveur hors de la chanson du pilote, mis à jour en direct ; Wake Lock seulement sur une chanson. Essai de bout en bout : autre chanson, accueil, lien suivi, pilote reparti

## 6. Documentation

- [x] 6.1 README :
  - séance de défilement partagé (ouvrir, inviter, rôles, pause, écran allumé, fin, expiration, redémarrage) ;
  - sécurité (secret après `#`, cookie, limites) ;
  - réglage éventuel de Caddy si le flux est retenu ;
  - nom réservé `seance` dans la liste des dossiers.

## 7. Vérification d'ensemble

- [x] 7.1 `go test -race ./...`, `node --test internal/web/jstest/*.test.js` et `openspec validate defilement-partage` passent
- [x] 7.2 Essai de bout en bout avec deux Chrome sans affichage, administrateur suiveur à 375 px et invité pilote à 1280 px avec une taille de police différente. À vérifier :
  - le QR code et le lien de la page « Séance » ;
  - l'arrivée sur la chanson de l'administrateur ;
  - la même ligne en haut des deux écrans après plusieurs défilements ;
  - aucun mouvement sur une autre chanson ;
  - la pause et la reprise ;
  - le changement de rôle (deux pilotes) ;
  - la fin de séance (pastille retirée) ;
  - aucune erreur JavaScript et aucun défilement horizontal.
- [x] 7.3 Après le déploiement sur le Pi, vérifier avec `curl -N`, à travers Caddy (2.6.2, `encode gzip`), que les événements arrivent sans retard ; sinon, appliquer et documenter l'exclusion de `/seance/flux` de `encode`. Vérifié sur une instance d'essai isolée : flux non compressé (`no-transform` respecté), positions reçues 45 à 75 ms après l'envoi, aucun réglage de Caddy nécessaire
- [ ] 7.4 Essai réel entre deux téléphones sur le site en ligne (wifi, puis 4G) : suivi ligne pour ligne, pause et reprise, écran allumé, reprise après une mise en veille

## Workflow follow-up

- Commiter et déployer à la demande de l'utilisateur.
- Archiver le change une fois la fonctionnalité validée sur de vrais téléphones.
