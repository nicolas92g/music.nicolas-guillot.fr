# defilement-partage Specification

## Purpose

Permet de faire défiler une partition à plusieurs : une personne (pilote) fait défiler la chanson sur son téléphone, et l'écran des autres (suiveurs, par exemple le guitariste) suit ligne pour ligne. L'administrateur ouvre la séance et invite par un lien.

## Requirements

### Requirement: Ouverture d'une séance
Le système SHALL proposer à l'administrateur connecté une page « Séance », accessible depuis le menu de l'en-tête. Depuis cette page, il peut ouvrir une séance de défilement partagé en choisissant son rôle, pilote ou suiveur.

Il ne peut exister qu'une séance à la fois : en ouvrir une nouvelle MUST terminer la précédente. La page MUST être utilisable sur un téléphone, sans défilement horizontal.

#### Scenario: Ouverture en suiveur
- **WHEN** l'administrateur connecté ouvre une séance en choisissant « Suiveur »
- **THEN** la séance est créée, il en est participant avec le rôle suiveur, et la page affiche l'invitation

#### Scenario: Nouvelle séance
- **WHEN** l'administrateur ouvre une séance alors qu'une autre est en cours
- **THEN** l'ancienne séance est terminée, ses participants en sont sortis, et seule la nouvelle est valable

### Requirement: Séance réservée à l'administrateur
La page « Séance » et son lien SHALL être absents pour un visiteur. Toute tentative d'un visiteur pour ouvrir ou terminer une séance MUST être refusée.

#### Scenario: Visiteur
- **WHEN** un visiteur non connecté demande l'ouverture d'une séance
- **THEN** la demande est refusée et aucune séance n'est créée

### Requirement: Invitation
Tant que la séance est ouverte, la page « Séance » SHALL afficher une invitation sous deux formes :
- un QR code ;
- le lien correspondant, avec un bouton de partage ou de copie.

Elle MUST aussi indiquer le nombre de participants et leurs rôles, sans aucune donnée personnelle, et proposer de terminer la séance.

#### Scenario: QR code scanné
- **WHEN** une personne scanne le QR code avec l'appareil photo de son téléphone
- **THEN** son téléphone ouvre la page « Rejoindre la séance »

### Requirement: Secret d'invitation
Le lien d'invitation SHALL contenir un code secret aléatoire d'au moins 128 bits, placé après `#`. Ce code MUST n'être jamais transmis au serveur dans une adresse, ni écrit dans un journal.

#### Scenario: Secret absent des adresses
- **WHEN** une personne ouvre le lien d'invitation puis rejoint la séance
- **THEN** aucune requête reçue par le serveur ne porte le code secret dans son adresse

### Requirement: Rejoindre une séance
Une personne sans compte SHALL pouvoir rejoindre la séance en trois temps :
1. elle ouvre le lien d'invitation ;
2. elle choisit son rôle (le rôle proposé par défaut est l'inverse de celui de l'administrateur) ;
3. elle confirme.

Elle est ensuite conduite à la chanson ouverte par l'administrateur, s'il y en a une, sinon à l'accueil.

#### Scenario: Arrivée d'un pilote
- **WHEN** l'administrateur, suiveur, est sur « Le vent du nord » et qu'une personne rejoint la séance avec le rôle proposé
- **THEN** elle est pilote et arrive sur « Le vent du nord »

### Requirement: Invitation refusée
Un code invalide, ou celui d'une séance terminée ou expirée, SHALL être refusé avec un message clair. Les échecs répétés depuis une même adresse IP MUST être limités, comme pour la connexion.

#### Scenario: Lien périmé
- **WHEN** une personne ouvre le lien d'une séance terminée
- **THEN** la page indique que la séance n'existe plus, et elle ne devient pas participante

#### Scenario: Essais répétés
- **WHEN** une même adresse IP présente 5 codes invalides en 15 minutes
- **THEN** ses essais suivants sont refusés pendant 15 minutes, même avec le bon code

### Requirement: Rôles pilote et suiveur
Chaque participant SHALL être soit pilote, soit suiveur, et pouvoir changer de rôle à tout moment depuis la page de chanson. Tout participant MUST pouvoir devenir pilote.

Le défilement d'un pilote est transmis aux autres participants présents sur la même chanson. Un suiveur ne transmet rien : toute position envoyée au nom d'un suiveur MUST être refusée.

#### Scenario: Changement de rôle
- **WHEN** un suiveur passe pilote puis fait défiler la chanson
- **THEN** les autres participants présents sur cette chanson défilent avec lui

#### Scenario: Suiveur qui envoie
- **WHEN** une position est envoyée au nom d'un participant suiveur
- **THEN** elle est refusée et n'est relayée à personne

### Requirement: Plusieurs pilotes
S'il y a plusieurs pilotes, le dernier qui fait défiler SHALL l'emporter. Un pilote suit aussi les autres pilotes, sauf pendant qu'il fait lui-même défiler son écran.

#### Scenario: Deux pilotes
- **WHEN** deux pilotes font défiler la même chanson l'un après l'autre
- **THEN** les suiveurs, et le pilote resté immobile, suivent celui qui a fait défiler en dernier

### Requirement: Synchronisation par chanson
La séance n'est liée à aucune chanson : chaque participant navigue librement sur le site. La synchronisation SHALL s'appliquer seulement entre participants qui ont la même chanson ouverte, et s'activer d'elle-même dès qu'ils sont au moins deux sur cette chanson.

Un participant qui ouvre une chanson déjà suivie MUST être placé à la dernière position transmise pour elle. Un pilote qui change de chanson MUST NOT entraîner les autres avec lui.

#### Scenario: Activation
- **WHEN** le pilote est sur « Le vent du nord » et que le suiveur ouvre « Le vent du nord »
- **THEN** l'écran du suiveur se place à la position du pilote, puis le suit

#### Scenario: Chansons différentes
- **WHEN** le pilote fait défiler « Le vent du nord » pendant que le suiveur lit une autre chanson
- **THEN** l'écran du suiveur ne bouge pas

### Requirement: Position calée sur les lignes
La position transmise SHALL désigner un endroit de la partition : une ligne, et la part de cette ligne déjà passée en haut de l'écran. Chaque participant place ce même endroit en haut de son propre écran.

Le résultat MUST être juste quels que soient la largeur d'écran, la taille de police, la notation, la transposition ou l'affichage des accords de chacun. Si la ligne visée est masquée chez un participant, la ligne visible suivante MUST servir de repère.

Tant que le pilote est en tête de page (en-tête, boutons, avant la première ligne), et quand le suivi commence sans position reçue, le suiveur MUST avoir le début de la partition en haut de son écran, sans l'en-tête ni ses boutons.

#### Scenario: Écrans et réglages différents
- **WHEN** le pilote, sur un écran large à 100 %, amène en haut de son écran le début du deuxième couplet, alors que le suiveur est sur un téléphone à 80 % en notation américaine
- **THEN** le début du deuxième couplet est aussi en haut de l'écran du suiveur

#### Scenario: Début de la chanson
- **WHEN** le pilote est en haut de sa page, ou le suiveur ouvre une chanson, rejoint le pilote ou reprend le suivi
- **THEN** la première ligne de la partition (intro, premiers accords ou paroles) est en haut de l'écran du suiveur, l'en-tête et ses boutons au-dessus, hors de l'écran

#### Scenario: Accords masqués
- **WHEN** le pilote amène en haut de son écran une ligne d'accords seuls, alors que le suiveur a masqué les accords
- **THEN** l'écran du suiveur se place sur la ligne de paroles qui suit

### Requirement: Indicateur de séance
Sur les pages de lecture (accueil, listes, chansons), un participant SHALL voir un indicateur discret de la séance : son rôle et, sur une chanson, le nombre de présents sur celle-ci. Il permet de changer de rôle et de quitter la séance. Les pages d'édition ne l'affichent pas.

Quand la séance est terminée ou expirée, l'indicateur MUST disparaître sans rechargement, et le participant est sorti de la séance. Un visiteur hors séance ne voit rien.

#### Scenario: Fin de séance
- **WHEN** l'administrateur termine la séance
- **THEN** l'indicateur disparaît chez tous les participants, sans recharger la page

#### Scenario: Quitter
- **WHEN** un participant touche « Quitter la séance »
- **THEN** il n'est plus participant et son écran ne suit plus personne

### Requirement: Rejoindre le pilote
Un suiveur qui n'est pas sur la chanson du pilote SHALL voir un bouton « Rejoindre le pilote », avec le titre de cette chanson, qui l'y conduit à la position en cours. Le bouton MUST suivre les changements de chanson du pilote sans rechargement.

La chanson du pilote est celle du dernier pilote qui a fait défiler, s'il a encore une chanson ouverte ; sinon celle du pilote arrivé le plus récemment sur une chanson.

#### Scenario: Suiveur sur une autre chanson
- **WHEN** le pilote est sur « Le vent du nord » et le suiveur sur une autre chanson
- **THEN** le suiveur voit « Rejoindre le pilote · Le vent du nord » et, en le touchant, arrive sur cette chanson à la position du pilote

#### Scenario: Le pilote change de chanson
- **WHEN** le suiveur est sur l'accueil et le pilote ouvre une autre chanson
- **THEN** le bouton du suiveur indique la nouvelle chanson, sans recharger la page

#### Scenario: Déjà sur la chanson du pilote
- **WHEN** le suiveur est sur la même chanson que le pilote, ou qu'aucun pilote n'a de chanson ouverte
- **THEN** aucun bouton « Rejoindre le pilote » n'est affiché

### Requirement: Pause du suivi
Un suiveur qui fait lui-même défiler son écran SHALL mettre le suivi en pause. Un bouton « Reprendre le suivi » le replace alors à la position en cours et relance le suivi.

#### Scenario: Pause
- **WHEN** le suiveur fait défiler sa page vers le haut pour relire un couplet
- **THEN** son écran ne suit plus le pilote jusqu'à ce qu'il touche « Reprendre le suivi »

### Requirement: Écran allumé
Pendant qu'un participant a une chanson ouverte dans une séance, le système SHALL demander au navigateur de garder l'écran allumé, quand le navigateur le permet. La demande MUST être levée quand le participant quitte la séance ou la page.

#### Scenario: Guitariste suiveur
- **WHEN** le suiveur joue sans toucher son téléphone pendant plusieurs minutes
- **THEN** l'écran de son téléphone ne s'éteint pas

### Requirement: Durée d'une séance
Une séance SHALL n'exister qu'en mémoire : rien n'est enregistré sur le disque, et un redémarrage du serveur la termine. Elle MUST expirer après 2 heures sans aucune activité (position transmise ou participant connecté), et dans tous les cas 12 heures après son ouverture.

#### Scenario: Séance oubliée
- **WHEN** plus personne n'est connecté et qu'aucune position n'a été transmise depuis 2 heures
- **THEN** la séance est terminée et son lien d'invitation est refusé

### Requirement: Limites d'une séance
Une séance SHALL accepter au plus 10 participants ; au-delà, l'arrivée est refusée avec un message. Le nombre de positions acceptées par seconde et par participant MUST être limité. Chaque participant a au plus un flux d'événements ouvert : le plus récent remplace l'ancien.

#### Scenario: Séance pleine
- **WHEN** une 11ᵉ personne tente de rejoindre la séance
- **THEN** elle est refusée avec le message « Séance complète »

### Requirement: Positions vérifiées
Toute position reçue SHALL être vérifiée avant d'être relayée. Elle MUST désigner une chanson existante, un numéro de ligne entier dans les limites de cette chanson et une part de ligne comprise entre 0 et 1. Une requête trop grande ou mal formée est refusée. Aucun texte libre n'est relayé d'un participant à l'autre.

#### Scenario: Position invalide
- **WHEN** un pilote envoie une position avec une chanson inexistante, ou une part de ligne égale à 3
- **THEN** la position est refusée et n'est relayée à personne

### Requirement: Requêtes d'autres sites refusées
Une requête de séance venue d'un autre site SHALL être refusée : arrivée, position, changement de rôle, sortie. L'identifiant de participant MUST être conservé dans un cookie illisible par JavaScript et réservé au site.

#### Scenario: Autre site
- **WHEN** une page d'un autre site tente d'envoyer une position au nom d'un participant
- **THEN** la requête est refusée
