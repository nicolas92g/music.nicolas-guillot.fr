# Design

## Context

- Le site est public, servi par Caddy en HTTPS (`music.nicolas-guillot.fr`, avec `encode gzip`), devant le serveur Go qui écoute sur `127.0.0.1:8080` sur le Pi.
- Le serveur coupe toute réponse après 30 s (`WriteTimeout`). Il s'arrête par `srv.Shutdown`, qui attend la fin des requêtes en cours.
- La session de l'administrateur (cookie `session` et jeton CSRF), le limiteur de connexion (`auth.Limiter`, 5 échecs en 15 min) et `auth.ClientIP` (lecture de `X-Forwarded-For` derrière Caddy) existent déjà dans `internal/auth`. Les pages de l'administrateur sont servies en `no-store`.
- La CSP est `default-src 'self'`. Les connexions `fetch` et `EventSource` vers le même site sont donc permises, mais aucun script ni style en ligne.
- Page chanson :
  - chaque bloc (`section.block`) contient ses lignes (`.line`, `.comment`, `.gap`, `.grid-row`), précédées d'un `h2` éventuel ;
  - le JavaScript de la page (`song.js`) gère les accords, la transposition, la notation et la taille ;
  - `menu.js` est chargé dans `<head>` et applique les choix mémorisés avant l'affichage.
- Dépendances actuelles : `golang.org/x/{crypto,term,net}` seulement.

## Goals / Non-Goals

**Goals:**
- Une latence perçue de l'ordre de 100 à 300 ms entre le geste du pilote et le défilement du suiveur, en wifi comme en 4G.
- Aucun état sur le disque. Une séance coûte quelques kilo-octets et une goroutine par participant connecté.
- Un serveur aussi simple à exploiter qu'aujourd'hui : pas de nouveau service, pas de réglage obligatoire de Caddy si la vérification sur le Pi le confirme.

**Non-Goals:**
- Pas de nom, de pseudo ni de liste nominative des participants.
- Pas de défilement automatique, ni de prise en charge d'une pédale de tourne-page : ce sont des évolutions possibles, séparées de ce change.
- Pas de synchronisation de la transposition, de la notation ou de la taille : chacun garde ses réglages.
- Pas de plusieurs séances simultanées, ni de séance ouverte par un visiteur.

## Decisions

### 1. Transport : flux SSE en réception, `POST` JSON en émission

- **Réception** : `GET /seance/flux?chanson=<id>` est un flux `text/event-stream` qui reste ouvert. Il reçoit les événements `position`, `presence` et `fin`.
- **Émission** : le pilote envoie `POST /seance/position` avec `{chanson, ligne, part}`.
- Le changement de rôle et la sortie passent par `POST /seance/role` et `POST /seance/quitter`.

Pourquoi ce choix :
- tout vient de la bibliothèque standard ;
- le navigateur reconnecte seul le flux après une coupure (`EventSource`) ;
- les envois sont rares, au plus 10 par seconde, ce que des `POST` ordinaires suffisent à porter.

Alternatives écartées :
- **WebSocket** : une dépendance en plus, la vérification d'`Origin` à faire soi-même, et aucun gain réel à ce débit ;
- **WebRTC** : il faudrait de la signalisation et des serveurs STUN, un ordre de grandeur plus complexe ;
- **interrogation régulière** : trop lente, ou trop coûteuse en batterie.

Contrainte de durée : le gestionnaire du flux appelle `http.NewResponseController(w).SetWriteDeadline(time.Time{})`. La limite de 30 s du serveur ne s'applique ainsi pas à ce flux, et reste en place partout ailleurs. Un commentaire SSE (`: ping`) part toutes les 20 s pour que les connexions mobiles et le proxy ne coupent pas le flux.

### 2. Identité : code d'invitation, puis cookie de participant

1. L'invitation est `https://<site>/seance/rejoindre#<code>` :
   - le code est un nombre aléatoire de 128 bits tiré par `crypto/rand`, écrit en base64url ;
   - ce qui suit `#` n'est jamais envoyé au serveur, donc jamais écrit dans un journal de Caddy ni du serveur.
2. La page « Rejoindre » est publique et ne contient aucun secret. Son script lit le code dans `location.hash` et l'envoie dans le corps de `POST /seance/rejoindre`, avec le rôle choisi.
3. Le serveur compare le code en temps constant (`subtle`). Il crée alors un participant et pose un cookie `seance` :
   - le cookie contient un jeton propre au participant, 128 bits lui aussi, et non le code d'invitation ;
   - il est `HttpOnly`, `SameSite=Strict` et `Path=/`, `Secure` en HTTPS comme le cookie de session, et expire avec la séance ;
   - le code est ensuite effacé de la barre d'adresse (`history.replaceState`).
4. L'administrateur qui ouvre la séance reçoit le même type de cookie, avec le rôle choisi.

Pourquoi un cookie plutôt que le code dans l'adresse du flux : `EventSource` ne peut pas envoyer d'en-têtes. Le code finirait donc dans l'adresse, et de là dans les journaux. Un cookie `HttpOnly` reste aussi hors de portée d'un script injecté.

Alternatives écartées :
- **code court à taper (6 chiffres)** : il se devine par essais ;
- **le code d'invitation comme identité permanente** : on ne pourrait plus faire sortir un participant sans changer le code de tous.

### 3. Protection contre les autres sites (CSRF)

Les requêtes `POST` de séance doivent toutes passer quatre contrôles :
- le cookie `SameSite=Strict` : le navigateur ne l'envoie pas depuis un autre site ;
- `Content-Type: application/json` obligatoire : depuis un autre site, ce type déclenche une vérification préalable (*preflight*) CORS, que le serveur ne satisfait jamais ;
- l'en-tête `Origin`, quand il est présent, doit correspondre à l'hôte de la requête ;
- un corps de 512 octets au plus (`MaxBytesReader`).

Ouvrir et terminer une séance passe par les formulaires de l'administrateur, qui gardent la protection existante (session et jeton CSRF).

### 4. Paquet `internal/seance` : la séance et sa diffusion

Le paquet contient le modèle en mémoire. Il n'a aucune dépendance HTTP, ce qui permet de le tester seul.

```
Hub        une séance au plus ; Open(rôleAdmin) ferme la précédente
Room       code d'invitation, participants, dernière position par chanson,
           dates d'ouverture et de dernière activité
Participant jeton, rôle, flux courant (chanson + canal), compteur de débit
```

- **Diffusion** :
  - chaque flux a un canal de capacité 1, où le plus récent l'emporte : un nouvel événement remplace celui qui n'a pas encore été lu, et un téléphone lent ne bloque jamais les autres ;
  - les événements `presence` et `fin` passent par un second petit canal pour ne pas être écrasés par une position.
- **Relais** : une position est envoyée aux flux ouverts sur la même chanson, sauf à celui de l'émetteur. La dernière position de chaque chanson est gardée : un participant qui arrive sur cette chanson la reçoit aussitôt.
- **Un flux par participant** : un nouveau flux ferme le précédent. Un téléphone qui change de chanson ouvre un nouveau flux, qui remplace celui de l'ancienne chanson.
- **Présence** : à chaque ouverture ou fermeture de flux, les participants de la chanson concernée reçoivent le nombre de présents.
- **Débit** : au plus 20 positions par seconde et par participant (seau à jetons). Au-delà, la réponse est 429 et rien n'est relayé. Le client envoie lui-même au plus une position toutes les 100 ms.
- **Expiration** : un balayage toutes les minutes termine la séance après 2 h sans activité, ou 12 h après son ouverture. La fin d'une séance ferme tous ses flux avec un événement `fin`.
- **Arrêt du serveur** : `cmd/partitions` enregistre `srv.RegisterOnShutdown(hub.Close)`. Les flux se ferment donc et `Shutdown` n'attend pas indéfiniment.
- **Chanson de la séance** : c'est la chanson du flux de l'administrateur s'il en a un, sinon la chanson de la dernière position transmise. Elle sert à conduire un nouvel arrivant au bon endroit.

### 5. Vérification d'une position

Une position contient :
- `chanson` : un identifiant présent dans le catalogue, vérifié par `cat.Song(id)` ;
- `ligne` : un entier de 0 au nombre de repères de la chanson moins 1 ;
- `part` : un nombre de 0 à 1.

Le serveur connaît le nombre de repères de chaque chanson parce qu'il les numérote lui-même au rendu (décision 6). Il le calcule depuis la chanson analysée, avec la même règle que le gabarit. Un test vérifie que les deux comptes concordent. Le flux est refusé si `chanson` n'existe pas.

### 6. Ancrage sur les lignes

- **Numérotation** : au rendu, le gabarit `song.html` donne à chaque élément de la partition un attribut `data-r="<n>"`, numéroté de 0 dans l'ordre du document. Cela concerne les titres de section, les lignes, les commentaires, les espaces et les rangées de grille. La numérotation dépend du fichier, et non de l'affichage. Elle est donc la même sur tous les téléphones.
- **Lecture de la position (pilote)** : le repère retenu est le premier dont le bas dépasse le haut de l'écran, et `part = (scrollY − haut) / hauteur`, bornée à [0, 1]. Les repères masqués (`display: none`, accords masqués) sont ignorés.
- **Application (suiveur)** : le suiveur prend le repère `ligne`, ou le premier repère visible après lui s'il est masqué, puis fait défiler jusqu'à `haut + part × hauteur`.
  - Le défilement est doux s'il fait moins d'un écran, immédiat au-delà.
  - Les calculs se font en coordonnées du document, ce qui les rend indépendants de la largeur, de la police et de la notation.
- **Fonctions pures** : la lecture et l'application de la position sont des fonctions pures dans `static/seance-ancre.js`. Elles reçoivent une liste de rectangles et rendent un résultat. Elles sont testées avec `node --test`, comme les modules de l'éditeur.

Alternatives écartées :
- **position en pixels ou en pourcentage** : elle est fausse dès que les écrans ou les tailles de police diffèrent ;
- **numérotation faite par le navigateur** : elle n'est possible côté client que si le serveur ne valide pas les bornes. La numérotation au rendu donne une seule règle, que le serveur peut vérifier.

### 7. Rôles, échos et pause (`static/seance.js`)

- **Pas d'écho** : un défilement que le script provoque lui-même n'est jamais renvoyé. Une marque « défilement appliqué » est posée, puis levée à l'événement `scrollend`, ou 150 ms après le dernier `scroll` quand le navigateur ne connaît pas `scrollend`.
- **Geste local** : un geste de l'utilisateur est un `pointerdown`, `touchstart`, `wheel` ou une touche de défilement. Pendant ce geste et la seconde qui suit :
  - un pilote émet ses positions et ignore celles qu'il reçoit ; le dernier qui fait défiler l'emporte donc naturellement ;
  - chez un suiveur, ce geste met le suivi en pause et affiche « Reprendre le suivi ».
- **Indicateur** :
  - une pastille fixe en bas de l'écran (`⇅ Suiveur · 2 sur cette chanson`) ;
  - en la touchant, on ouvre un petit panneau : rôle Pilote / Suiveur et « Quitter la séance » ; l'administrateur y trouve aussi un lien vers la page « Séance » ;
  - la pastille est masquée à l'impression.
- **Écran allumé** : le script appelle `navigator.wakeLock.request("screen")` tant que le flux est ouvert et la page visible. Il le redemande à chaque `visibilitychange`, car le navigateur le relâche quand la page passe en arrière-plan.
- **Reprise après une coupure** : quand le flux se rouvre, le serveur renvoie la dernière position et le nombre de présents. Un événement `fin`, ou une réponse 401 du flux, sort le participant de la séance et retire la pastille.
- **Activation** : le serveur ajoute `data-seance="pilote|suiveur"` au `<body>` des pages de chanson d'un participant, et charge alors `seance.js`. Pour un visiteur hors séance, la page reste identique.
  - Une page qui contient l'état de séance est servie en `no-store`.
  - La mise en cache des pages ne doit jamais mélanger visiteur et participant.

### 8. QR code : `rsc.io/qr`, rendu en SVG

- Le serveur produit le QR code avec `rsc.io/qr` (Go pur, licence BSD, sans dépendance), au niveau de correction M.
- Le gabarit le dessine en SVG dans la page « Séance », un rectangle par module noir. Cela respecte la CSP, sans image externe ni `data:`.
- La page « Séance » est réservée à l'administrateur et servie en `no-store`. Le code d'invitation n'y figure que dans le corps de la page.

Alternatives écartées :
- **écrire notre propre encodeur** : environ 300 lignes difficiles à vérifier sans décodeur ;
- **une bibliothèque JavaScript** : du code tiers servi aux visiteurs ;
- **un service externe** : il recevrait le secret.

Partage : le bouton utilise `navigator.share` sur téléphone, et le presse-papiers ailleurs.

### 9. Routes

| Route | Accès | Rôle |
|---|---|---|
| `GET /seance` | administrateur | ouvrir une séance (choix du rôle), ou voir l'invitation, les participants et « Terminer » |
| `POST /seance` | administrateur + CSRF | ouvrir une séance (`role=pilote\|suiveur`) |
| `POST /seance/terminer` | administrateur + CSRF | terminer la séance |
| `GET /seance/rejoindre` | public | page « Rejoindre » (choix du rôle), sans secret |
| `POST /seance/rejoindre` | public, JSON, limité par IP | `{code, role}` → cookie `seance`, puis `{suite: "/artiste/titre"}` |
| `GET /seance/flux?chanson=` | cookie `seance` | flux SSE |
| `POST /seance/position` | cookie, JSON, pilote | relais d'une position |
| `POST /seance/role` | cookie, JSON | changement de rôle |
| `POST /seance/quitter` | cookie, JSON | sortie de la séance et effacement du cookie |

Le dossier d'artiste `seance` devient réservé (`catalog.reservedDirs`), comme `ia`.

## Risks / Trade-offs

- [Caddy compresse le flux avec `encode gzip`, ce qui retarde les événements] → le serveur envoie `Cache-Control: no-cache, no-transform`, et on vérifie sur le Pi avec `curl -N` à travers le domaine. Si le flux est retenu, on exclut `/seance/flux` de la compression dans le Caddyfile, et le README le documente.
- [La 4G coupe les connexions inactives] → ping toutes les 20 s, reconnexion automatique d'`EventSource` et renvoi de la dernière position à la reconnexion.
- [Le téléphone se met en veille malgré tout (Wake Lock absent, batterie faible)] → l'indicateur le signale (« écran : veille possible »). Le flux reprend au réveil et replace l'écran.
- [La chanson est modifiée entre deux chargements, et les repères ne correspondent plus] → les bornes sont vérifiées côté serveur, la position est bornée au dernier repère côté client. L'écart reste local et disparaît au rechargement. La version de la chanson n'est pas suivie, car c'est un cas rare.
- [Les gestes d'inertie sur iOS (défilement qui continue après le doigt levé) sont pris pour un défilement appliqué, ou l'inverse] → la fenêtre de geste local dure jusqu'à 1 s après le dernier `scroll` provoqué par l'utilisateur. C'est à régler à l'essai sur de vrais téléphones.
- [Deux onglets d'un même participant sur deux chansons] → le flux le plus récent remplace l'ancien, qui reçoit `fin` pour cet onglet seulement, et non une sortie de la séance. Le cas est documenté.
- [Un redémarrage du serveur (déploiement) termine la séance] → c'est accepté : il suffit d'en ouvrir une nouvelle. Le README le dit.

## Migration Plan

1. Déployer normalement avec `deploy/deployer.sh`. Il n'y a ni migration de données ni nouvelle variable d'environnement.
2. Sur le Pi, vérifier que le flux traverse Caddy sans retard, avec `curl -N` et un cookie de participant de test.
3. Retour arrière : redéployer la version précédente. Les séances sont en mémoire, il n'y a rien à nettoyer.
