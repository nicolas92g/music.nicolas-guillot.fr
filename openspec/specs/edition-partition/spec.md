# edition-partition Specification

## Purpose

Permet à l'administrateur connecté de créer, modifier et supprimer des partitions depuis le site, sans jamais corrompre un fichier ni perdre de travail, et en voyant immédiatement le résultat sur le site public.

## Requirements

### Requirement: Éditeur texte ChordPro
La page d'édition d'une chanson SHALL présenter, dans son mode « Texte .cho », le contenu exact de son fichier `.cho` dans une zone de texte modifiable. Le mode visuel est décrit dans la spec `edition-visuelle`. La page MUST avoir un bouton d'enregistrement et un lien d'annulation qui revient à la page de la chanson sans rien modifier.

#### Scenario: Ouverture de l'éditeur
- **WHEN** l'administrateur ouvre `/moi/exemple/modifier` et choisit le mode « Texte .cho »
- **THEN** la zone de texte contient le fichier `moi/exemple.cho` tel qu'il est sur le disque, lignes `#` comprises

### Requirement: Validation avant enregistrement
Le système SHALL refuser d'enregistrer une chanson sans titre, ou contenant un accord ou une tonalité invalides au sens de la spec `notation-accords`. Le refus MUST réafficher l'éditeur avec le texte saisi intact et un message qui nomme chaque problème (accord fautif, tonalité fautive, titre manquant). Rien n'est écrit sur le disque.

#### Scenario: Accord invalide
- **WHEN** l'administrateur enregistre un texte contenant `[Gx#]`
- **THEN** l'enregistrement est refusé, le message cite « Gx# » et le texte saisi est conservé dans l'éditeur

#### Scenario: Accord en notation française
- **WHEN** l'administrateur enregistre un texte contenant `[Solm]`
- **THEN** l'enregistrement est refusé et le message rappelle que les accords s'écrivent en notation américaine (`Gm`)

#### Scenario: Titre manquant
- **WHEN** l'administrateur enregistre un texte sans directive de titre
- **THEN** l'enregistrement est refusé avec le message « Titre manquant »

### Requirement: Prise en compte immédiate
Un enregistrement, une création ou une suppression réussis SHALL être visibles immédiatement sur la page de la chanson et dans la navigation (accueil, artistes, styles), sans redémarrage du serveur. Après un enregistrement, l'administrateur MUST être redirigé vers la page de la chanson.

#### Scenario: Changement d'artiste
- **WHEN** l'administrateur remplace `{artist: Moi}` par `{artist: Lui}` et enregistre
- **THEN** la chanson apparaît sous « Lui » et n'apparaît plus sous « Moi » dans la navigation par artiste

### Requirement: Écriture sans corruption
L'enregistrement SHALL remplacer le fichier de façon atomique : à tout instant, le fichier sur le disque contient soit l'ancienne version complète, soit la nouvelle. Un échec d'écriture MUST laisser l'ancien fichier intact, conserver le texte saisi dans l'éditeur et afficher un message d'erreur.

#### Scenario: Échec d'écriture
- **WHEN** le dossier des partitions n'est pas accessible en écriture et l'administrateur enregistre
- **THEN** un message d'erreur s'affiche, le texte saisi est conservé et l'ancien fichier est inchangé

### Requirement: Détection des conflits
L'éditeur SHALL mémoriser la version du fichier ouverte. Si le fichier a été modifié sur le disque depuis l'ouverture de l'éditeur (autre onglet, autre appareil, modification manuelle), l'enregistrement MUST être refusé avec un message expliquant le conflit, en conservant le texte saisi. L'administrateur peut alors recharger la version actuelle ou forcer l'enregistrement de son texte.

#### Scenario: Modification concurrente
- **WHEN** l'administrateur ouvre l'éditeur sur son téléphone, enregistre une modification depuis son ordinateur, puis enregistre depuis son téléphone
- **THEN** l'enregistrement depuis le téléphone est refusé, son texte reste dans l'éditeur et un message signale que la chanson a changé entre-temps

#### Scenario: Enregistrement forcé
- **WHEN** l'administrateur, informé du conflit, choisit de forcer l'enregistrement
- **THEN** son texte remplace la version actuelle du fichier

### Requirement: Création d'une chanson
L'administrateur SHALL pouvoir créer une chanson à partir d'un éditeur pré-rempli avec un modèle minimal (titre, artiste, style, un couplet). Le fichier MUST être créé dans le dossier de l'artiste (voir `format-partition`), sous un nom dérivé du titre (minuscules, sans accents, mots séparés par des tirets). Si ce nom est déjà pris dans ce dossier, un suffixe numérique `-2`, `-3`… est ajouté.

#### Scenario: Nouvelle chanson
- **WHEN** l'administrateur crée une chanson de titre « Été indien » et d'artiste « Joe Dassin »
- **THEN** le fichier `joe-dassin/ete-indien.cho` est créé et la chanson est accessible à `/joe-dassin/ete-indien`

#### Scenario: Titre déjà utilisé
- **WHEN** une chanson `joe-dassin/ete-indien` existe et l'administrateur crée une autre chanson de titre « Été indien » et d'artiste « Joe Dassin »
- **THEN** la nouvelle chanson reçoit l'identifiant `joe-dassin/ete-indien-2` et la première n'est pas modifiée

#### Scenario: Même titre, autre artiste
- **WHEN** une chanson `joe-dassin/ete-indien` existe et l'administrateur crée une chanson de titre « Été indien » et d'artiste « Moi »
- **THEN** la nouvelle chanson reçoit l'identifiant `moi/ete-indien`

### Requirement: Identifiant stable
Modifier le titre d'une chanson existante MUST NOT changer son nom de fichier ni son URL.

#### Scenario: Titre corrigé
- **WHEN** l'administrateur remplace le titre de `joe-dassin/ete-indien` par « L'été indien » et enregistre
- **THEN** la chanson reste accessible à `/joe-dassin/ete-indien` et affiche le nouveau titre

### Requirement: Suppression dans une corbeille
L'administrateur SHALL pouvoir supprimer une chanson après une page de confirmation. La suppression MUST déplacer le fichier dans le sous-dossier `.corbeille/<artiste>/` du dossier des partitions, sous un nom horodaté, plutôt que l'effacer. La chanson disparaît alors du site.

#### Scenario: Suppression confirmée
- **WHEN** l'administrateur confirme la suppression de `moi/exemple`
- **THEN** `/moi/exemple` répond 404, la chanson n'apparaît plus dans la navigation, et le fichier se trouve dans `.corbeille/moi/` sous un nom contenant `exemple` et la date

#### Scenario: Restauration manuelle
- **WHEN** l'administrateur replace à la main un fichier de `.corbeille/` dans le dossier des partitions et redémarre le serveur
- **THEN** la chanson réapparaît sur le site

### Requirement: Taille limitée
Le système SHALL refuser tout texte de chanson de plus de 256 Kio, sans rien écrire.

#### Scenario: Texte trop volumineux
- **WHEN** une requête d'enregistrement contient 1 Mio de texte
- **THEN** elle est refusée et aucun fichier n'est modifié

### Requirement: Changement d'artiste
Enregistrer une chanson dont l'artiste a changé SHALL déplacer son fichier dans le dossier du nouvel artiste, en gardant son nom (suffixe `-2`, `-3`… si ce nom y est déjà pris). L'administrateur MUST être redirigé vers la nouvelle adresse, et l'ancienne répond 404.

#### Scenario: Nouvel artiste
- **WHEN** l'administrateur remplace `{artist: Moi}` par `{artist: Lui}` dans `moi/exemple` et enregistre
- **THEN** le fichier devient `lui/exemple.cho`, l'administrateur arrive sur `/lui/exemple`, et `/moi/exemple` répond 404

#### Scenario: Artiste inchangé
- **WHEN** l'administrateur modifie les paroles de `moi/exemple` sans toucher à l'artiste
- **THEN** le fichier reste `moi/exemple.cho`

### Requirement: Historique après un formulaire validé
Avec JavaScript, un formulaire d'édition validé avec succès (enregistrement, création, suppression) SHALL quitter l'historique du navigateur : le bouton Retour MUST mener à la page d'avant le formulaire, jamais au formulaire déjà envoyé. Quand le formulaire a été ouvert depuis la page de la chanson, le site MUST revenir à cette page et l'afficher dans sa version enregistrée. Sinon, la page de destination MUST remplacer le formulaire dans l'historique. Un échec (texte invalide, conflit, session expirée) SHALL afficher la même page d'erreur que sans JavaScript, texte conservé. Une coupure réseau MUST laisser l'éditeur intact, avec un message. Le lien « Annuler » SHALL revenir en arrière quand la page précédente est sa destination, après la confirmation habituelle s'il y a des modifications non enregistrées. Sans JavaScript, les formulaires gardent leur fonctionnement classique (redirection après succès).

#### Scenario: Retour après un enregistrement
- **WHEN** l'administrateur ouvre une chanson depuis l'accueil, clique « Modifier », enregistre, puis appuie sur Retour
- **THEN** il voit la chanson dans sa version enregistrée, puis l'accueil au Retour suivant, sans repasser par l'éditeur

#### Scenario: Retour après une création
- **WHEN** l'administrateur crée une chanson (à la main ou depuis une proposition de l'IA), puis appuie sur Retour depuis la chanson créée
- **THEN** il revient à la page d'avant le formulaire (accueil, ou formulaire « Créer avec l'IA »), jamais au formulaire de création, et aucun second envoi n'est possible par ce chemin

#### Scenario: Retour après une suppression
- **WHEN** l'administrateur supprime une chanson ouverte depuis l'accueil
- **THEN** il arrive sur l'accueil rechargé, sans la chanson, et ni la confirmation ni la chanson supprimée ne sont derrière lui dans l'historique

#### Scenario: Échec de l'enregistrement
- **WHEN** l'enregistrement est refusé (conflit de version)
- **THEN** la page de conflit s'affiche comme sans JavaScript, et « Enregistrer quand même » fonctionne
