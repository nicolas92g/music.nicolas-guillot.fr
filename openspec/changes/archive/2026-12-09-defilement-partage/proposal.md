# Proposal

## Why

Pour jouer, l'administrateur a les deux mains sur la guitare : il ne peut pas faire défiler la partition sur son téléphone. Une autre personne présente, avec son propre téléphone, devrait pouvoir faire défiler la même chanson pour lui. Chaque geste de cette personne ferait alors défiler aussi le téléphone du guitariste, au bon endroit, quels que soient la taille d'écran, la police, la notation ou la transposition de chacun.

## What Changes

- **Séance de défilement partagé** : une nouvelle page d'administration, **« Séance »** (`/seance`), est accessible depuis le menu de l'administrateur.
  - **Seul l'administrateur connecté** peut ouvrir une séance. En l'ouvrant, il choisit son rôle : **pilote** (son défilement est transmis) ou **suiveur** (son écran suit les pilotes).
  - Il n'y a qu'une séance à la fois. L'administrateur peut la terminer à tout moment.
- **Rejoindre une séance** : la page affiche un **QR code** et un lien secret, avec un bouton « Partager » sur téléphone.
  - Les autres personnes rejoignent la séance sans compte, en scannant le QR code ou en ouvrant le lien.
  - Chacun choisit son rôle. Par défaut, c'est le rôle inverse de celui de l'administrateur.
- **Tout le monde peut piloter** :
  - chaque participant peut passer de pilote à suiveur, et inversement, à tout moment ;
  - s'il y a plusieurs pilotes, le dernier qui fait défiler l'emporte.
- **Synchronisation par chanson** : la séance n'est pas liée à une chanson.
  - Chacun navigue librement sur le site. La synchronisation s'active d'elle-même dès que des participants ouvrent la même chanson.
  - Un participant qui arrive sur une chanson déjà suivie est placé à la position en cours.
- **Défilement calé sur le contenu** :
  - la position transmise est une ligne de la partition, pas un nombre de pixels ;
  - chaque téléphone place cette ligne au même endroit de son écran.
- **Sur les pages de chanson**, un participant voit :
  - un indicateur discret de séance, qui donne son rôle et le nombre de participants présents sur la même chanson ;
  - le changement de rôle et la sortie de la séance.

  Un suiveur qui fait défiler lui-même met le suivi en pause, puis peut le reprendre. **L'écran reste allumé** pendant la séance.
- **Sécurité** :
  - le lien porte un code secret de 128 bits, placé après `#` : il n'est donc jamais envoyé dans une adresse au serveur ni écrit dans un journal ;
  - la séance vit uniquement en mémoire, expire après inactivité et accepte un nombre limité de participants ;
  - les positions reçues sont strictement vérifiées, et un suiveur ne peut pas en envoyer ;
  - les requêtes d'un autre site sont refusées.
- Le nom de dossier d'artiste `seance` devient réservé, pour ne pas masquer la nouvelle page.

## Capabilities

### New Capabilities
- `defilement-partage` : séance de défilement partagé entre téléphones. Elle couvre :
  - l'ouverture par l'administrateur, avec le choix du rôle, et la fin de la séance ;
  - l'invitation par QR code ou lien secret, et l'arrivée des participants ;
  - les rôles pilote et suiveur ;
  - la synchronisation entre participants présents sur la même chanson, calée sur les lignes ;
  - la pause du suivi et l'écran maintenu allumé ;
  - les protections : secret, expiration, limites, validation.

### Modified Capabilities
- `format-partition` : l'exigence « Dossier d'artiste » ajoute `seance` aux noms réservés.
- `authentification` : l'exigence « Interface selon la connexion » admet une exception pour le lien « Séance » de l'administrateur et l'indicateur de séance d'un participant. Un visiteur hors séance voit toujours le site en lecture seule.

## Impact

- **Code Go** :
  - nouveau paquet `internal/seance` : la séance, les participants, la diffusion des positions, les limites et l'expiration ;
  - dans `internal/web` : les routes `/seance`, le flux d'événements, l'indicateur sur la page chanson et le lien du menu ;
  - `cmd/partitions` : fermeture des flux à l'arrêt du serveur ;
  - `catalog.ArtistDir` : nom réservé `seance`.
- **Interface** :
  - nouveaux gabarits pour la page de séance et la page « Rejoindre » ;
  - nouveau module `static/seance.js` (flux, ancrage sur les lignes, pause, écran allumé), avec ses styles ;
  - les lignes de la page chanson reçoivent un repère numéroté.
- **Une nouvelle dépendance Go** : `rsc.io/qr`, pour dessiner le QR code. Elle est écrite en Go pur et ne dépend de rien d'autre.
- **Serveur et proxy** :
  - le flux d'événements reste ouvert longtemps, alors que le serveur coupe aujourd'hui toute réponse au bout de 30 s : il faut lever cette limite pour ce flux seulement ;
  - Caddy doit transmettre ce flux sans le retenir ni le compresser ; c'est à vérifier sur le Pi ;
  - chaque téléphone de la séance garde une connexion ouverte, ce qui est négligeable pour le Pi.
- **Confidentialité** : aucune donnée personnelle, rien n'est enregistré sur le disque. Une séance disparaît au redémarrage du serveur.
