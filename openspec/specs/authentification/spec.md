# authentification Specification

## Purpose

Réserve la modification du site à son unique administrateur : connexion par mot de passe, sessions, limitation des tentatives et protection des actions de modification. La lecture reste publique.

## Requirements

### Requirement: Compte administrateur unique
Le système SHALL connaître un seul compte, identifié par un mot de passe seul (sans nom d'utilisateur). Le mot de passe MUST être stocké uniquement sous forme hachée par un algorithme lent (bcrypt), dans un fichier désigné au lancement et situé hors du dossier des partitions.

#### Scenario: Mot de passe correct
- **WHEN** l'administrateur saisit le bon mot de passe sur la page de connexion
- **THEN** il est connecté et redirigé vers la page qu'il voulait atteindre, ou vers l'accueil

#### Scenario: Mot de passe incorrect
- **WHEN** quelqu'un saisit un mauvais mot de passe
- **THEN** la page de connexion se réaffiche avec le message « Mot de passe incorrect » et aucune session n'est créée

### Requirement: Génération du mot de passe haché
Le programme SHALL proposer une commande qui lit un mot de passe saisi au clavier, sans l'afficher, et écrit son haché, prêt à être placé dans le fichier de mot de passe. Un mot de passe de moins de 12 caractères MUST être refusé.

#### Scenario: Génération
- **WHEN** l'administrateur lance la commande et saisit deux fois le même mot de passe de 12 caractères ou plus
- **THEN** la commande affiche un haché bcrypt et ne montre jamais le mot de passe

#### Scenario: Mot de passe trop court
- **WHEN** l'administrateur saisit un mot de passe de 8 caractères
- **THEN** la commande le refuse et n'affiche aucun haché

### Requirement: Édition désactivée sans mot de passe
Si aucun fichier de mot de passe n'est configuré, ou s'il est illisible ou ne contient pas de haché valide, le système SHALL démarrer en lecture seule : la page de connexion et toutes les routes de modification MUST répondre 404, et un avertissement MUST être journalisé au démarrage.

#### Scenario: Lancement sans fichier de mot de passe
- **WHEN** le serveur démarre sans fichier de mot de passe
- **THEN** le site public fonctionne, `/connexion` répond 404 et le journal indique que l'édition est désactivée

### Requirement: Session de l'administrateur
Une connexion réussie SHALL créer une session identifiée par un jeton aléatoire d'au moins 128 bits, transmis dans un cookie `HttpOnly`, `Secure` et `SameSite=Strict`. La session MUST expirer 30 jours après sa création. Les sessions sont gardées en mémoire : un redémarrage du serveur oblige à se reconnecter.

#### Scenario: Session valide
- **WHEN** l'administrateur connecté ouvre la page d'édition d'une chanson
- **THEN** la page s'affiche sans demander de mot de passe

#### Scenario: Session expirée
- **WHEN** l'administrateur revient 31 jours après sa connexion
- **THEN** il doit se reconnecter avant toute modification

### Requirement: Déconnexion
L'administrateur connecté SHALL pouvoir se déconnecter. La déconnexion MUST invalider la session côté serveur, et pas seulement effacer le cookie.

#### Scenario: Cookie réutilisé après déconnexion
- **WHEN** l'administrateur se déconnecte, puis une requête de modification est envoyée avec l'ancien cookie de session
- **THEN** la requête est refusée comme si aucune session n'existait

### Requirement: Accès refusé sans session
Toute page ou action de modification demandée sans session valide SHALL être refusée. Une page d'édition MUST rediriger vers la page de connexion, puis revenir à la page demandée après une connexion réussie. Une action de modification envoyée sans session MUST répondre 403 sans rien modifier.

#### Scenario: Page d'édition sans session
- **WHEN** un visiteur non connecté ouvre `/moi/exemple/modifier`
- **THEN** il est redirigé vers la page de connexion, puis renvoyé vers `/moi/exemple/modifier` une fois connecté

#### Scenario: Enregistrement sans session
- **WHEN** une requête d'enregistrement est envoyée sans cookie de session valide
- **THEN** le serveur répond 403 et le fichier de la chanson n'est pas modifié

### Requirement: Protection contre la falsification de requêtes
Toute action de modification (enregistrer, créer, supprimer, se déconnecter) SHALL exiger un jeton anti-falsification propre à la session, envoyé avec le formulaire. Une requête sans jeton ou avec un jeton invalide MUST répondre 403 sans rien modifier, même avec une session valide.

#### Scenario: Formulaire forgé par un autre site
- **WHEN** une requête de suppression arrive avec un cookie de session valide mais sans le jeton anti-falsification
- **THEN** le serveur répond 403 et la chanson n'est pas supprimée

### Requirement: Limitation des tentatives de connexion
Après 5 échecs de connexion depuis une même adresse IP en moins de 15 minutes, le système SHALL refuser toute tentative depuis cette adresse pendant 15 minutes, même avec le bon mot de passe, en indiquant d'attendre. L'adresse IP prise en compte MUST être celle transmise par le reverse proxy (`X-Forwarded-For`) uniquement si la connexion vient de la machine locale, et l'adresse de connexion sinon.

#### Scenario: Blocage après cinq échecs
- **WHEN** une même adresse IP échoue 5 fois en 10 minutes puis envoie le bon mot de passe
- **THEN** la connexion est refusée avec un message demandant de réessayer plus tard

#### Scenario: En-tête falsifié
- **WHEN** une requête venant directement d'une adresse distante contient un en-tête `X-Forwarded-For` inventé
- **THEN** la limitation s'applique à l'adresse de connexion réelle, et non à celle de l'en-tête

### Requirement: Interface selon la connexion
Les liens « Nouvelle chanson », « Modifier », « Supprimer », « Séance » et « Déconnexion » SHALL n'être affichés qu'à l'administrateur connecté. Pour un visiteur, le site MUST rester identique à la version en lecture seule, à deux exceptions près :
- un lien discret « Connexion » à droite de l'en-tête lorsque l'édition est activée ;
- l'indicateur de séance (et « Rejoindre le pilote ») sur les pages de lecture, pour un visiteur qui a rejoint une séance de défilement partagé.

#### Scenario: Visiteur
- **WHEN** un visiteur non connecté, qui ne participe à aucune séance, ouvre une chanson
- **THEN** aucun lien de modification ni indicateur de séance n'est affiché

#### Scenario: Administrateur
- **WHEN** l'administrateur connecté ouvre une chanson
- **THEN** les liens « Modifier » et « Supprimer » sont affichés sur la page de la chanson, et « Nouvelle chanson », « Séance » et « Déconnexion » dans l'en-tête

#### Scenario: Participant d'une séance
- **WHEN** un visiteur qui a rejoint une séance ouvre une chanson
- **THEN** il voit l'indicateur de séance, mais aucun lien de modification
