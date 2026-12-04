# notation-accords Specification

## Purpose

Fixe une écriture unique des accords dans les fichiers (la notation américaine), garantit que tout accord valide est transposable, et laisse le lecteur choisir à l'affichage entre notation américaine et française. La transposition précède toujours la traduction.

## Requirements

### Requirement: Notation américaine unique dans les fichiers
Les accords et la tonalité écrits dans les fichiers de partition SHALL utiliser exclusivement la notation américaine : notes A à G en majuscules, éventuellement suivies de `#` ou `b`. Aucune autre écriture des notes (Do, Ré, Mi, Fa, Sol, La, Si) n'est valide dans un fichier.

#### Scenario: Accord américain
- **WHEN** un fichier contient `[Gm]` et `[Bb]`
- **THEN** ces accords sont valides

#### Scenario: Accord français dans un fichier
- **WHEN** un fichier contient `[Solm]`
- **THEN** cet accord est invalide

### Requirement: Structure d'un accord
Un accord valide SHALL se composer d'une note, d'un suffixe facultatif et d'une basse facultative écrite `/note`. Le suffixe MUST n'être composé que de : `m`, `min`, `maj`, `M`, `dim`, `aug`, `sus`, `add`, `+`, `-`, `°`, `ø`, chiffres, `#`, `b`, parenthèses et virgules.

#### Scenario: Accords valides
- **WHEN** un fichier contient `[F#m7]`, `[Csus4]`, `[Bb4-3]`, `[Gm7b5]` et `[C/E]`
- **THEN** ces cinq accords sont valides

#### Scenario: Ancienne écriture de la basse
- **WHEN** un fichier contient `[Solm(fa)]` ou `[Gm(f)]`
- **THEN** l'accord est invalide, la basse devant s'écrire `[Gm/F]`

#### Scenario: Écriture française ambiguë
- **WHEN** un fichier contient `[Fa]`, `[Do]` ou `[Dom]`
- **THEN** ces accords sont invalides, car `a`, `o` et `om` ne font pas partie du suffixe, et ne sont jamais lus comme F, D ou Cm

### Requirement: Le suffixe n'est jamais modifié
Ni la transposition ni la traduction ne SHALL modifier le suffixe d'un accord : il ne contient que des intervalles, jamais des notes.

#### Scenario: Suffixe conservé
- **WHEN** l'accord `[Gm7b5]` est transposé de +2
- **THEN** il devient Am7b5, et en notation française Lam7b5

### Requirement: Tout accord valide est transposable
La transposition SHALL s'appliquer à tout accord valide, sans exception, y compris les suffixes inhabituels et la basse.

#### Scenario: Suffixe non standard
- **WHEN** l'accord `[Bb4-3]` est transposé de +2
- **THEN** il devient C4-3

### Requirement: Silence N.C.
Le contenu `N.C.` entre crochets SHALL être le seul élément accepté qui ne soit pas un accord. Il MUST être affiché tel quel, quels que soient le décalage de transposition et la notation choisie.

#### Scenario: Silence transposé
- **WHEN** une chanson contient `[N.C.]` et le lecteur transpose de +2 en notation française
- **THEN** « N.C. » reste affiché

### Requirement: Accord invalide
Un contenu entre crochets qui n'est ni un accord valide ni `N.C.` SHALL laisser la chanson affichée. L'accord invalide MUST être montré tel quel, visuellement signalé, et jamais transposé ni traduit. Le serveur MUST journaliser un avertissement indiquant le fichier et l'accord.

#### Scenario: Faute de frappe
- **WHEN** un fichier contient `[Gx#]`
- **THEN** la chanson est affichée, « Gx# » apparaît signalé et inchangé quel que soit le décalage, et un avertissement nomme le fichier et l'accord

### Requirement: Tonalité dans la même notation
La tonalité déclarée par `{key: ...}` SHALL utiliser la même notation américaine : une note, suivie éventuellement de `m` pour une tonalité mineure.

#### Scenario: Tonalité mineure
- **WHEN** un fichier déclare `{key: F#m}`
- **THEN** la tonalité est valide et mineure

### Requirement: Transposer d'abord, traduire ensuite
Pour afficher un accord, la page SHALL d'abord le transposer du décalage courant, puis le traduire dans la notation choisie. La transposition MUST toujours partir de l'accord écrit dans le fichier.

#### Scenario: Transposition puis traduction
- **WHEN** l'accord `[Dm]` est affiché en notation française avec un décalage de +2
- **THEN** il est transposé en Em puis affiché Mim

### Requirement: Choix de la notation d'affichage
La page chanson SHALL proposer un choix entre notation française et notation américaine. Le choix MUST s'appliquer à tous les accords, grilles et à la tonalité de la page, sans la recharger. Le français MUST être la valeur par défaut, et le choix mémorisé dans le navigateur pour les visites et les chansons suivantes.

#### Scenario: Valeur par défaut
- **WHEN** un lecteur ouvre une chanson pour la première fois
- **THEN** les accords sont affichés en notation française

#### Scenario: Changement de notation
- **WHEN** le lecteur choisit la notation américaine
- **THEN** tous les accords et la tonalité de la page s'affichent en notation américaine, sans rechargement

#### Scenario: Choix mémorisé
- **WHEN** le lecteur choisit la notation américaine puis ouvre une autre chanson
- **THEN** cette chanson s'affiche directement en notation américaine

### Requirement: Écriture française des notes
En notation française, les notes SHALL s'écrire C=Do, D=Ré, E=Mi, F=Fa, G=Sol, A=La, B=Si, suivies de `#` ou `b` pour une altération.

#### Scenario: Notes altérées
- **WHEN** les accords `[C#]`, `[Bb]` et `[Eb]` sont affichés en notation française
- **THEN** ils apparaissent Do#, Sib et Mib

### Requirement: Écriture française de l'accord
En notation française, le suffixe SHALL rester inchangé, et le mineur s'écrire avec `m` collé à la note. La basse MUST être écrite avec son nom français, après une barre oblique.

#### Scenario: Accords mineurs
- **WHEN** les accords `[Dm]` et `[Cm]` sont affichés en notation française
- **THEN** ils apparaissent Rém et Dom

#### Scenario: Accord avec basse
- **WHEN** l'accord `[Cm/G]` est affiché en notation française
- **THEN** il apparaît Dom/Sol

### Requirement: Affichage sans JavaScript
Sans JavaScript, la page SHALL afficher les accords et la tonalité tels que stockés, c'est-à-dire en notation américaine, sans possibilité de transposer ni de changer de notation.

#### Scenario: JavaScript désactivé
- **WHEN** un lecteur ouvre une chanson avec JavaScript désactivé
- **THEN** les accords sont lisibles en notation américaine et les commandes de transposition et de notation ne sont pas proposées
