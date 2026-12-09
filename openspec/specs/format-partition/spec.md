# format-partition Specification

## Purpose

Définit le format de stockage des partitions : des fichiers texte ChordPro, un par chanson, qui sont la source de vérité du site. Précise ce qui en est extrait et comment les fichiers incorrects sont traités.

## Requirements

### Requirement: Une partition est un fichier ChordPro
Le système SHALL charger comme une chanson chaque fichier portant l'extension `.cho` placé dans un sous-dossier d'artiste du dossier des partitions. Les fichiers portant une autre extension, les sous-dossiers cachés (dont `.corbeille`) et les niveaux plus profonds MUST être ignorés.

#### Scenario: Chargement des fichiers .cho
- **WHEN** le dossier des partitions contient `moi/a.cho`, `moi/b.cho` et `moi/notes.txt`
- **THEN** le site expose exactement deux chansons, issues de `moi/a.cho` et `moi/b.cho`

#### Scenario: Dossiers ignorés
- **WHEN** le dossier des partitions contient `.corbeille/moi/c.cho` et `moi/archives/d.cho`
- **THEN** aucune de ces deux chansons n'est exposée

### Requirement: Identifiant stable d'une chanson
Le système SHALL dériver l'identifiant d'une chanson, utilisé dans son URL, du nom de son sous-dossier d'artiste et du nom de son fichier sans l'extension, sous la forme `<artiste>/<titre>`.

#### Scenario: URL dérivée du nom de fichier
- **WHEN** le fichier `gilles-vigneault/le-vent-du-nord.cho` existe
- **THEN** la chanson est accessible à l'URL `/gilles-vigneault/le-vent-du-nord`

### Requirement: Métadonnées de la chanson
Le système SHALL lire les directives `title` (ou `t`), `artist`, `capo`, `key` et la métadonnée de style (`{meta: style <valeur>}`). Seul le titre MUST être obligatoire. Une chanson peut avoir plusieurs styles, chacun déclaré par sa propre directive.

#### Scenario: Métadonnées complètes
- **WHEN** un fichier contient `{title: Exemple}`, `{artist: Moi}`, `{meta: style folk}`, `{capo: 2}` et `{key: A}`
- **THEN** la chanson a le titre « Exemple », l'artiste « Moi », le style « folk », le capo 2 et la tonalité A

#### Scenario: Plusieurs styles
- **WHEN** un fichier contient `{meta: style folk}` et `{meta: style chanson française}`
- **THEN** la chanson est associée aux deux styles

#### Scenario: Métadonnées facultatives absentes
- **WHEN** un fichier contient un titre mais ni artiste, ni style, ni capo
- **THEN** la chanson est chargée sans artiste, sans style et sans capo

### Requirement: Accords placés dans les paroles
Le système SHALL interpréter chaque accord entre crochets (`[G]`, `[F#m7]`, `[C/E]`) comme ancré sur le caractère des paroles qui le suit immédiatement.

#### Scenario: Accord au milieu d'un mot
- **WHEN** une ligne vaut `Quand le so[Em]leil`
- **THEN** l'accord Em est ancré sur le « l » de « soleil »

#### Scenario: Accord en fin de ligne
- **WHEN** une ligne se termine par `[D]` sans texte après
- **THEN** l'accord D est conservé et placé après la fin des paroles

### Requirement: Sections de la chanson
Le système SHALL reconnaître les sections délimitées par `start_of_verse`/`end_of_verse`, `start_of_chorus`/`end_of_chorus` et `start_of_bridge`/`end_of_bridge` (ainsi que leurs abréviations `sov`, `eov`, `soc`, `eoc`, `sob`, `eob`), avec un libellé facultatif. Les lignes situées hors de toute section MUST être conservées dans l'ordre du fichier.

#### Scenario: Couplet avec libellé
- **WHEN** un fichier contient `{start_of_verse: Couplet 1}` puis des lignes puis `{end_of_verse}`
- **THEN** la chanson contient une section de type couplet, de libellé « Couplet 1 », regroupant ces lignes

### Requirement: Lignes de paroles seules
Le système SHALL accepter les lignes et sections ne contenant aucun accord.

#### Scenario: Section parlée sans accords
- **WHEN** une section ne contient que du texte sans crochets
- **THEN** la section est chargée avec ses paroles et aucun accord

### Requirement: Grilles d'accords seuls
Le système SHALL reconnaître les sections `start_of_grid`/`end_of_grid` (ou `sog`/`eog`) comme des grilles d'accords sans paroles, composées de mesures séparées par `|`. Le symbole `.` indique la prolongation de l'accord précédent.

#### Scenario: Grille d'introduction
- **WHEN** un fichier contient `{start_of_grid: Intro}`, `| G . . . | Em . . . |` et `{end_of_grid}`
- **THEN** la chanson contient une grille libellée « Intro » de deux mesures, la première sur G et la seconde sur Em

### Requirement: Rappel du refrain
Le système SHALL interpréter la directive `{chorus}` comme une répétition du dernier refrain défini avant elle.

#### Scenario: Refrain rappelé
- **WHEN** un refrain est défini puis la directive `{chorus}` apparaît plus loin
- **THEN** le contenu de ce refrain est repris à l'emplacement de la directive

#### Scenario: Rappel sans refrain défini
- **WHEN** `{chorus}` apparaît avant toute définition de refrain
- **THEN** la directive est ignorée sans erreur

### Requirement: Commentaires
Le système SHALL conserver les directives `{comment: ...}` (ou `{c: ...}`) comme des indications à afficher. Les lignes commençant par `#` MUST être ignorées.

#### Scenario: Indication de jeu
- **WHEN** un fichier contient `{comment: Arpèges}`
- **THEN** l'indication « Arpèges » fait partie de la chanson à son emplacement

### Requirement: Tolérance aux fichiers incorrects
Le système MUST ignorer les directives inconnues sans erreur. Un fichier sans titre ou illisible MUST être exclu du site, et son nom signalé dans les journaux du serveur, sans empêcher le chargement des autres chansons. Si une chanson déjà affichée devient invalide après une modification de son fichier, le système MUST conserver sa dernière version valide et signaler l'erreur dans les journaux, jusqu'à ce que le fichier soit corrigé ou supprimé.

#### Scenario: Directive inconnue
- **WHEN** un fichier contient `{tempo: 120}`
- **THEN** la chanson est chargée normalement et la directive n'a aucun effet

#### Scenario: Fichier sans titre
- **WHEN** un fichier `.cho` ne contient aucune directive de titre
- **THEN** il n'apparaît pas sur le site, un avertissement nommant le fichier est journalisé et les autres chansons restent disponibles

#### Scenario: Chanson devenue invalide
- **WHEN** la directive de titre d'une chanson affichée est effacée par erreur dans son fichier
- **THEN** le site continue d'afficher la dernière version valide de la chanson et un avertissement nommant le fichier est journalisé

#### Scenario: Correction après erreur
- **WHEN** le fichier devenu invalide est corrigé et enregistré
- **THEN** le site affiche la version corrigée

### Requirement: Dossier d'artiste
Le nom du dossier d'une chanson SHALL être dérivé de son artiste comme l'adresse de la page de l'artiste (minuscules, sans accents, mots séparés par des tirets). Une chanson sans artiste MUST être rangée dans `_inconnu`. Si le nom obtenu est `artiste`, `style`, `chanson`, `static`, `ia` ou `seance`, `-2` lui est ajouté pour ne pas masquer une page du site.

#### Scenario: Artiste accentué
- **WHEN** une chanson a pour artiste « Guillaume de Machaut »
- **THEN** son fichier est rangé dans le dossier `guillaume-de-machaut`

#### Scenario: Sans artiste
- **WHEN** une chanson n'a pas de directive `artist`
- **THEN** son fichier est rangé dans le dossier `_inconnu`

#### Scenario: Nom réservé
- **WHEN** une chanson a pour artiste « Style »
- **THEN** son fichier est rangé dans le dossier `style-2`

#### Scenario: Nom réservé par la création par l'IA
- **WHEN** une chanson a pour artiste « IA »
- **THEN** son fichier est rangé dans le dossier `ia-2`

#### Scenario: Nom réservé par la séance
- **WHEN** une chanson a pour artiste « Séance »
- **THEN** son fichier est rangé dans le dossier `seance-2`

### Requirement: Rangement automatique
Au démarrage, puis à chaque changement détecté dans le dossier des partitions, le système SHALL déplacer dans le dossier de son artiste tout fichier `.cho` mal placé : à la racine, ou dans un sous-dossier qui ne correspond pas à son artiste. Le contenu du fichier et son nom MUST être conservés ; en cas de nom déjà pris, un suffixe `-2`, `-3`… est ajouté. Un fichier illisible ou sans titre MUST rester en place.

#### Scenario: Migration au premier démarrage
- **WHEN** le serveur démarre et que `songs/` contient `ete-indien.cho`, d'artiste « Joe Dassin », à la racine
- **THEN** le fichier est déplacé en `joe-dassin/ete-indien.cho`, son contenu est identique, et la chanson est accessible à `/joe-dassin/ete-indien`

#### Scenario: Fichier dans le mauvais dossier
- **WHEN** `moi/exemple.cho` déclare l'artiste « Lui »
- **THEN** il est déplacé en `lui/exemple.cho`

#### Scenario: Nom déjà pris
- **WHEN** `ete-indien.cho` est posé à la racine alors que `joe-dassin/ete-indien.cho` existe et que les deux sont de Joe Dassin
- **THEN** le nouveau fichier devient `joe-dassin/ete-indien-2.cho` et le premier n'est pas modifié

#### Scenario: Fichier invalide
- **WHEN** un fichier `.cho` sans titre est posé à la racine
- **THEN** il reste à la racine, n'est pas exposé, et un avertissement est journalisé

### Requirement: Marqueurs de synchronisation
Le système SHALL reconnaître les métadonnées `{meta: synchro refrains}` et `{meta: synchro couplets}`, qui mémorisent les options de l'éditeur (voir `synchronisation-sections`). Elles MUST NOT être affichées sur la page de la chanson, et un fichier qui en contient reste valide pour toute version du site.

#### Scenario: Marqueur invisible
- **WHEN** un fichier contient `{meta: synchro couplets}`
- **THEN** la page de la chanson s'affiche comme sans ce marqueur
