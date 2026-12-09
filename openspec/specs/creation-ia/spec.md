# creation-ia Specification

## Purpose

Crée une partition à partir de sources existantes (photos d'une partition papier, fichiers, page web, texte) grâce à un agent d'IA. L'agent complète les accords et les métadonnées, puis le résultat s'ouvre dans l'éditeur visuel pour relecture avant enregistrement.

## Requirements

### Requirement: Page de création par l'IA
Le système SHALL proposer à l'administrateur connecté une page « Créer avec l'IA », accessible depuis le menu de l'en-tête. La page et son lien MUST être absents pour un visiteur, et absents aussi quand aucune clé d'IA n'est configurée. La page MUST être utilisable sur un écran de téléphone, sans défilement horizontal.

#### Scenario: Administrateur
- **WHEN** l'administrateur connecté ouvre le menu
- **THEN** le lien « Créer avec l'IA » y figure et mène à la page de création

#### Scenario: Visiteur
- **WHEN** un visiteur non connecté demande `/ia`
- **THEN** il reçoit la même réponse que pour les autres pages d'administration, et le lien n'apparaît pas dans son menu

#### Scenario: Sans clé
- **WHEN** le serveur a démarré sans clé `OPENROUTER_API_KEY`
- **THEN** le lien est absent du menu de l'administrateur, et la page `/ia` explique comment configurer la clé

#### Scenario: Téléphone
- **WHEN** la page est affichée sur un écran de 375 pixels de large
- **THEN** tout le contenu est lisible sans défilement horizontal, et les boutons sont assez grands pour le doigt

### Requirement: Sources d'une demande
Une demande SHALL accepter, seules ou combinées :
- des photos prises directement depuis la page avec l'appareil photo de l'appareil ;
- des fichiers images, PDF, texte ou ChordPro, choisis ou glissés sur la zone des photos ;
- des captures d'écran collées depuis le presse-papiers (Ctrl+V, ou bouton « Coller une capture » quand le navigateur le permet) ;
- un lien vers une page web ;
- du texte collé ;
- une consigne libre.

Plusieurs photos ou pages MUST pouvoir être ajoutées, retirées et réordonnées avant l'envoi. Une demande sans aucune source MUST être refusée avec un message.

#### Scenario: Plusieurs photos
- **WHEN** l'administrateur prend trois photos des pages d'une partition depuis la page, puis place la troisième en premier
- **THEN** les trois photos sont envoyées dans l'ordre affiché

#### Scenario: Capture d'écran collée
- **WHEN** l'administrateur fait une capture d'écran d'une partition sur son ordinateur, puis appuie sur Ctrl+V dans la page, hors d'un champ de texte
- **THEN** la capture est ajoutée à la liste des photos, nommée « capture-1 », et sera envoyée comme une photo

#### Scenario: Texte collé dans un champ
- **WHEN** l'administrateur colle dans le champ « Texte collé » un passage copié d'une page web, qui contient du texte et une image
- **THEN** le texte est collé dans le champ, et aucune image n'est ajoutée aux photos

#### Scenario: Lien
- **WHEN** l'administrateur saisit le lien d'une page web publique qui donne les accords et les paroles d'une chanson, et lance la création
- **THEN** l'agent lit la page, y compris les accords placés dans les paroles, et produit la partition de la chanson

#### Scenario: Demande vide
- **WHEN** l'administrateur lance la création sans photo, fichier, lien ni texte
- **THEN** la demande est refusée avec le message « Ajoutez au moins une source »

### Requirement: Partition produite
L'agent SHALL produire une partition ChordPro valide au sens du site :
- un titre ;
- des accords en notation américaine, valides ;
- les sections couplet, refrain et pont reconnues ;
- un refrain répété écrit une seule fois puis rappelé par `{chorus}`.

Si sa première réponse n'est pas valide, les problèmes MUST lui être renvoyés pour correction. Si la réponse reste invalide, l'échec MUST être signalé à l'administrateur, avec le texte obtenu pour qu'il puisse le corriger lui-même.

Les styles déjà utilisés sur le site SHALL être transmis à l'agent, qui MUST choisir en priorité parmi eux, avec la même orthographe, et ne créer un nouveau style que si aucun ne convient.

#### Scenario: Style existant réutilisé
- **WHEN** le site a déjà le style « Variété » et que l'agent transcrit une chanson de variété
- **THEN** la partition produite porte `{meta: style Variété}` plutôt qu'une variante (« variété française », « Variete »)

#### Scenario: Notation française dans la source
- **WHEN** la partition photographiée porte des accords en notation française (« Rém », « Sol7 »)
- **THEN** la partition produite les écrit en notation américaine (« Dm », « G7 »)

#### Scenario: Réponse invalide corrigée
- **WHEN** la première réponse de l'agent contient un accord invalide
- **THEN** l'agent reçoit le message de validation et renvoie une partition corrigée

### Requirement: Accords complétés
Quand des couplets n'ont pas d'accords alors qu'un couplet en a, la partition produite SHALL porter des accords sur tous les couplets. Les accords d'un couplet sans accords MUST suivre la grille du couplet qui en a, placés aux mêmes syllabes chantées. Les remarques de l'agent MUST signaler les couplets complétés.

#### Scenario: Seul le premier couplet est annoté
- **WHEN** la source ne donne les accords que sur le premier des trois couplets
- **THEN** la partition, ouverte dans l'éditeur, porte des accords sur les trois couplets, et les remarques indiquent que les couplets 2 et 3 ont été complétés

### Requirement: Solfège et mélodie
L'agent SHALL reprendre les accords écrits sur la source. Il MUST NOT en déduire de la portée musicale : aucune option ne le permet.

#### Scenario: Portée sans accords
- **WHEN** une partition photographiée porte une portée sans accords sur une partie
- **THEN** cette partie n'a pas d'accords, et les remarques le signalent

### Requirement: Recherches sur internet
L'agent SHALL pouvoir consulter des pages web et faire des recherches sur internet. Il s'en sert pour compléter les métadonnées absentes de la source : artiste, tonalité, style, capo. Une information trouvée ainsi MUST être signalée dans les remarques avec sa source. Une information incertaine MUST être omise plutôt qu'inventée.

#### Scenario: Artiste absent de la photo
- **WHEN** la photo ne montre que le titre et les paroles d'une chanson connue
- **THEN** l'agent recherche la chanson, renseigne l'artiste, et les remarques citent la page consultée

### Requirement: Source des accords
Les accords SHALL venir uniquement des sources de la demande. Les recherches MUST NOT servir à trouver d'autres accords, ni à changer ceux des sources. Exception : si les sources n'ont aucun accord, l'agent MAY les chercher sur internet ; les remarques MUST alors le dire, avec l'adresse de la page reprise.

#### Scenario: Accords des sources conservés
- **WHEN** la source donne des accords et que l'agent fait une recherche pour l'artiste
- **THEN** la partition reprend les accords de la source, sans en ajouter ni en changer d'après la recherche

#### Scenario: Aucun accord dans les sources
- **WHEN** la source ne contient que les paroles, sans accord ni portée, et que l'agent trouve les accords de la chanson sur une page web
- **THEN** la partition porte ces accords, et les remarques indiquent « Aucun accord dans les sources : accords repris de » suivi de l'adresse de la page

### Requirement: Suivi et annulation
Pendant la génération, la page SHALL afficher les étapes en cours, par exemple « Lecture des photos » ou « Recherche : … ». L'administrateur MUST pouvoir annuler. Une génération MUST être interrompue au-delà d'une durée maximale, avec un message d'erreur. Quitter la page puis revenir MUST permettre de retrouver une génération en cours ou terminée de la même session, tant qu'elle n'a pas expiré.

#### Scenario: Étapes
- **WHEN** une génération avec un lien est en cours
- **THEN** la page affiche successivement la lecture de la page, puis l'écriture de la partition

#### Scenario: Annulation
- **WHEN** l'administrateur clique « Annuler » pendant la génération
- **THEN** la génération s'arrête, et aucune partition n'est créée

#### Scenario: Erreur du service
- **WHEN** le service d'IA répond par une erreur (clé refusée, crédit épuisé, indisponibilité)
- **THEN** la page affiche un message compréhensible, et les sources saisies sont conservées pour réessayer

### Requirement: Résultat ouvert dans l'éditeur
Le résultat SHALL s'ouvrir dans l'éditeur visuel comme une nouvelle chanson non enregistrée. Les remarques de l'agent MUST être affichées au-dessus de l'éditeur : ce qu'il a déduit ou complété, ses incertitudes et les sources consultées. Rien n'est enregistré avant que l'administrateur clique « Enregistrer ». L'enregistrement suit les mêmes règles qu'une création manuelle.

#### Scenario: Relecture puis enregistrement
- **WHEN** la génération se termine
- **THEN** l'éditeur visuel s'ouvre avec la partition et les remarques, et la chanson n'existe pas encore dans le catalogue

#### Scenario: Abandon
- **WHEN** l'administrateur quitte l'éditeur sans enregistrer
- **THEN** aucune chanson n'est créée

### Requirement: Configuration et confidentialité
La clé d'accès au service d'IA SHALL être lue dans la configuration du serveur, et MUST NOT être envoyée au navigateur ni écrite dans le journal. Le modèle utilisé MUST pouvoir être changé par la configuration, sans modifier le code. Le contenu des sources MUST NOT être écrit dans le journal.

#### Scenario: Clé protégée
- **WHEN** l'administrateur utilise la page de création
- **THEN** aucune page ni réponse du site ne contient la clé

#### Scenario: Autre modèle
- **WHEN** `OPENROUTER_MODEL` désigne un autre modèle dans la configuration
- **THEN** les générations suivantes utilisent ce modèle

### Requirement: Limites et protections
Le système SHALL limiter la taille totale d'une demande, le nombre de photos et de fichiers, ainsi que le nombre de générations simultanées. Les pages web lues par l'agent MUST être limitées aux adresses publiques en `http` ou `https` : jamais le serveur lui-même ni le réseau local. Leur taille et leur temps de lecture MUST être bornés. Seul l'administrateur connecté, avec un jeton anti-falsification valide, MUST pouvoir lancer, suivre ou annuler une génération.

#### Scenario: Adresse locale refusée
- **WHEN** l'agent ou l'administrateur demande la lecture de `http://192.168.1.1/` ou de `http://localhost:8080/`
- **THEN** la lecture est refusée, et l'agent reçoit un message d'erreur à la place du contenu

#### Scenario: Demande trop volumineuse
- **WHEN** les fichiers envoyés dépassent la taille maximale
- **THEN** la demande est refusée avec un message qui indique la limite

### Requirement: Aucun site tiers nommé
Le site et le dépôt MUST NOT nommer de site tiers de partitions ou d'accords (site concurrent) : ni dans les pages et leurs textes d'aide ou exemples de saisie, ni dans la documentation, le code, les tests ou les spécifications. Un exemple d'adresse MUST rester générique (`https://…`, `exemple.org`). Les adresses saisies par l'administrateur et les sources citées par l'agent dans les remarques d'une génération ne sont pas concernées : ce sont des données, pas du contenu du site.

#### Scenario: Champ du lien
- **WHEN** l'administrateur ouvre la page « Créer avec l'IA »
- **THEN** l'exemple du champ du lien ne nomme aucun site
