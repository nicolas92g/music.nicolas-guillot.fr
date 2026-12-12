# retouche-ia Specification

## Purpose

Permet à l'administrateur de corriger une chanson en une phrase depuis l'éditeur (« enlève les Lam ligne 12 ») : une IA, gratuite par défaut, propose les lignes à changer, affichées en différences, que l'administrateur accepte ou refuse avant d'enregistrer.

## Requirements

### Requirement: Champ de retouche dans l'éditeur
Les pages de modification et de création d'une chanson SHALL proposer un champ « Retouche IA » d'une ligne pour une consigne libre, dans les onglets visuel et texte. Le champ MUST être absent sans clé d'IA configurée. Il MUST être absent sans JavaScript. Le raccourci Ctrl+K (⌘K sur Mac) MUST y placer le curseur.

#### Scenario: Consigne envoyée
- **WHEN** l'administrateur saisit « enlève tous les Lam ligne 12 » et valide par Entrée
- **THEN** la demande part avec le texte actuel de l'éditeur, et un indicateur d'attente s'affiche avec un bouton « Annuler »

#### Scenario: Sans clé
- **WHEN** le serveur a démarré sans clé `OPENROUTER_API_KEY`
- **THEN** l'éditeur s'affiche sans champ de retouche

### Requirement: Chanson entière en contexte
L'IA SHALL recevoir le texte de la chanson tel qu'il est dans l'éditeur au moment de la demande, modifications non enregistrées comprises, chaque ligne précédée de son numéro. Elle MUST désigner par leur numéro les lignes à remplacer, supprimer ou ajouter. Les lignes qu'elle ne désigne pas MUST rester exactement celles envoyées. Elle MUST NOT disposer d'outils ni de recherche sur internet, et MUST NOT agir sur une autre chanson.

#### Scenario: Modification non enregistrée prise en compte
- **WHEN** l'administrateur ajoute un couplet dans l'éditeur, sans enregistrer, puis demande « mets des accords sur le dernier couplet »
- **THEN** la proposition porte sur le couplet ajouté

#### Scenario: Ligne désignée par son numéro
- **WHEN** la ligne 12 du fichier est `[Am]Quand le [C]soleil [Am]brille` et que la consigne est « enlève tous les Lam ligne 12 »
- **THEN** la proposition remplace la ligne 12 par `Quand le [C]soleil brille`, et les autres Lam de la chanson sont inchangés

### Requirement: Ligne visée
Quand le curseur est dans une ligne de l'onglet texte, ou qu'une ligne de paroles ou un accord est sélectionné dans l'éditeur visuel, cette ligne SHALL être affichée près du champ comme ligne visée, par exemple « Ligne 12 ». Elle MUST être jointe à la demande. L'administrateur MUST pouvoir la retirer avant l'envoi.

#### Scenario: Consigne sans numéro
- **WHEN** le curseur est sur la ligne 12 et que la consigne est « enlève les Lam ici »
- **THEN** la demande désigne la ligne 12, et seule cette ligne est modifiée dans la proposition

#### Scenario: Ligne visée retirée
- **WHEN** l'administrateur retire la ligne visée puis envoie « corrige les fautes d'orthographe »
- **THEN** la demande ne désigne aucune ligne, et la proposition peut porter sur toute la chanson

### Requirement: Choix du modèle
La retouche SHALL utiliser par défaut le modèle gratuit d'OpenRouter. Un choix près du champ MUST proposer les autres modèles de la liste commune à la création et à la retouche triés par prix des jetons lus croissant, chacun avec son seul prix annoncé par million de jetons (lus / produits). « Réessayer avec DeepSeek » MUST viser DeepSeek quelle que soit sa place. Le choix MUST valoir jusqu'au départ de la page. Chaque nouvelle ouverture de l'éditeur MUST repartir du modèle gratuit.

#### Scenario: Par défaut
- **WHEN** l'administrateur ouvre l'éditeur et envoie une consigne sans toucher au choix du modèle
- **THEN** la demande utilise le modèle gratuit, et le coût affiché est « gratuit »

#### Scenario: Liste commune
- **WHEN** l'administrateur compare le choix du modèle de la page « Créer avec l'IA » et celui de la retouche
- **THEN** les mêmes modèles y figurent, dans le même ordre, chacun avec son prix annoncé et aucune autre mention (ni essai, ni coût constaté)

#### Scenario: Modèles gratuits saturés
- **WHEN** le service répond que les modèles gratuits sont saturés
- **THEN** un message le dit et propose « Réessayer avec DeepSeek », qui renvoie la même consigne avec ce modèle

### Requirement: Différences affichées
La proposition SHALL s'afficher sous forme de différences avant toute application. Les lignes retirées et ajoutées MUST être distinguées autrement que par la couleur, par exemple par « − » et « + ». Les lignes sont numérotées. Dans une ligne modifiée, les mots ou accords changés MUST être mis en évidence. Les longues parties inchangées sont repliées.

#### Scenario: Accord retiré
- **WHEN** la proposition retire `[Am]` deux fois de la ligne 12
- **THEN** le panneau montre la ligne 12 avant et après, les deux `[Am]` retirés en évidence, et aucune autre ligne

#### Scenario: Aucune modification
- **WHEN** la réponse de l'IA est identique au texte envoyé
- **THEN** le panneau indique « Aucune modification proposée », avec le message de l'IA s'il y en a un

### Requirement: Accepter ou refuser
Le panneau des différences SHALL proposer « Accepter » et « Refuser ». Accepter MUST remplacer le texte de l'éditeur par la proposition et marquer la chanson comme modifiée, sans l'enregistrer. Refuser MUST laisser l'éditeur inchangé. Une proposition dont le texte de départ a changé entre-temps MUST NOT pouvoir être acceptée. Tant qu'une proposition attend « Accepter » ou « Refuser », « Enregistrer » MUST NOT envoyer le formulaire : un message MUST dire que rien n'a été enregistré et mettre les deux boutons sous les yeux. Pendant la lecture d'une longue différence, « Accepter » et « Refuser » SHALL rester visibles au bas de l'écran.

#### Scenario: Acceptation
- **WHEN** l'administrateur accepte la proposition
- **THEN** l'éditeur affiche la chanson modifiée, la mention « Modifications non enregistrées » apparaît, et le fichier n'est modifié qu'après « Enregistrer »

#### Scenario: Refus
- **WHEN** l'administrateur refuse la proposition
- **THEN** le panneau se ferme et le texte de l'éditeur est celui d'avant la demande

#### Scenario: Éditeur modifié pendant l'attente
- **WHEN** l'administrateur déplace un accord pendant que la proposition est calculée
- **THEN** la proposition arrivée est affichée avec la mention que la chanson a changé depuis la demande, et seul « Refuser » est possible

#### Scenario: Enregistrer avant de décider
- **WHEN** une proposition qui change tous les couplets est affichée et l'administrateur appuie sur « Enregistrer » sans avoir accepté ni refusé
- **THEN** rien n'est envoyé, l'éditeur reste ouvert avec la proposition, un message indique que la proposition attend sa décision, et « Accepter » est mis en évidence ; après « Accepter » puis « Enregistrer », la chanson modifiée est enregistrée

### Requirement: Proposition invalide
Une proposition qui ne passe pas la validation de la partition SHALL être renvoyée une fois à l'IA avec les problèmes, pour correction. Si elle reste invalide, le panneau MUST afficher les différences et les problèmes, et l'acceptation reste possible. L'enregistrement appliquera ensuite les règles habituelles de validation.

#### Scenario: Accord inventé
- **WHEN** la proposition contient l'accord `[Lam]` en notation française
- **THEN** l'IA reçoit le problème et rend une proposition avec `[Am]`, ou bien le panneau affiche le problème avec la proposition

### Requirement: Réponse sans partition
Quand l'IA ne rend pas de modification lisible, la réponse SHALL être affichée comme message, sans proposition à accepter. C'est le cas d'une question en retour ou d'une consigne incomprise. Une réponse qui perd une grande partie de la chanson MUST être refusée avec un message, sauf si la consigne demande une suppression.

#### Scenario: Consigne ambiguë
- **WHEN** l'IA répond « Quel couplet voulez-vous modifier ? » sans partition
- **THEN** ce message s'affiche sous le champ, et l'éditeur reste inchangé

### Requirement: Retouche sur téléphone
Le champ, le choix du modèle et le panneau des différences SHALL être utilisables au toucher sur un écran de 375 px de large, sans défilement horizontal de la page. Les lignes longues du panneau MUST passer à la ligne.

#### Scenario: Téléphone
- **WHEN** l'administrateur envoie une consigne depuis un téléphone de 375 px de large
- **THEN** le panneau des différences est lisible sans défilement horizontal, et les boutons « Accepter » et « Refuser » sont assez grands pour le doigt

### Requirement: Limites et confidentialité de la retouche
Seul l'administrateur connecté, avec un jeton anti-falsification valide, MUST pouvoir lancer une retouche. La taille du texte et la longueur de la consigne MUST être limitées, ainsi que le nombre de retouches simultanées et la durée d'une retouche. Seul un modèle proposé par le choix MUST être accepté. Le texte, la consigne et la clé MUST NOT être écrits dans le journal, qui note seulement le modèle, la durée et le coût.

#### Scenario: Visiteur
- **WHEN** une requête de retouche arrive sans session d'administrateur
- **THEN** elle est refusée comme les autres actions d'administration, sans appel au service d'IA

#### Scenario: Modèle hors liste
- **WHEN** une requête de retouche demande un modèle hors de cette liste (la liste commune)
- **THEN** elle est refusée sans appel au service d'IA

#### Scenario: Annulation
- **WHEN** l'administrateur clique « Annuler » pendant l'attente
- **THEN** l'appel au service d'IA est interrompu, et l'éditeur reste inchangé

### Requirement: Images jointes à la retouche
L'administrateur SHALL pouvoir joindre à une retouche jusqu'à 4 images :
- par le bouton 📷 de la barre, qui ouvre le choix du téléphone (appareil photo ou galerie) ou de l'ordinateur ;
- en collant une capture d'écran (Ctrl+V) dans le champ de consigne, ou hors de tout champ de texte. Un collage dans le texte de la chanson MUST rester un collage de texte.

Les images MUST être affichées en vignettes, chacune avec un bouton pour la retirer, et réduites dans le navigateur (2000 pixels, JPEG) avant l'envoi. Elles sont transmises au modèle avec la chanson numérotée, comme référence pour la consigne. Le format de réponse, la différence et l'acceptation sont inchangés. Avec au moins une image, la consigne est facultative : l'IA met alors la chanson en accord avec l'image. Le serveur MUST refuser un fichier qui n'est pas une image (JPEG, PNG, WebP ou GIF, d'après son contenu), plus de 4 images ou une demande de plus de 20 Mio. Une retouche acceptée retire les images de la barre.

#### Scenario: Correction d'après une photo
- **WHEN** l'administrateur prend une photo de la partition papier avec le bouton 📷, écrit « corrige les accords du refrain d'après la photo » et envoie
- **THEN** l'IA reçoit la chanson, la consigne et la photo, et propose les lignes du refrain corrigées, affichées en différences

#### Scenario: Capture collée sans consigne
- **WHEN** l'administrateur colle une capture d'écran dans le champ de consigne et envoie sans rien écrire
- **THEN** la demande part avec la consigne « Mets la chanson en accord avec l'image jointe »

#### Scenario: Fichier qui n'est pas une image
- **WHEN** une demande de retouche contient un PDF dans le champ des images
- **THEN** le serveur répond par une erreur, sans appeler l'IA
