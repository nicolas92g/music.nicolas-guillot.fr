# synchronisation-sections Specification

## Purpose

Évite de recopier les refrains et de réaligner à la main les accords de chaque couplet : le refrain est rappelé entre les couplets, et les accords du premier couplet sont reportés sur les suivants, syllabe par syllabe, avec des corrections manuelles possibles.

## Requirements

### Requirement: Synchronisation des refrains
Quand l'option « Synchroniser les refrains » est activée, l'éditeur SHALL garder le refrain écrit une seule fois, à la place du premier refrain. Il MUST placer un rappel `{chorus}` après chaque couplet qui n'est pas déjà suivi d'un refrain ou d'un rappel. Les autres refrains complets sont remplacés par des rappels, après confirmation.

#### Scenario: Activation
- **WHEN** une chanson contient un refrain puis trois couplets et que l'administrateur active l'option
- **THEN** un rappel `{chorus}` est placé après chacun des trois couplets

#### Scenario: Refrain modifié
- **WHEN** l'option est activée et l'administrateur change un accord du refrain
- **THEN** toutes les reprises affichées sur la page de la chanson portent le nouvel accord

#### Scenario: Couplet ajouté
- **WHEN** l'option est activée et l'administrateur ajoute un couplet à la fin
- **THEN** un rappel `{chorus}` est ajouté après ce couplet

#### Scenario: Refrains différents
- **WHEN** l'administrateur active l'option alors que deux refrains complets ont des paroles différentes
- **THEN** l'éditeur demande confirmation avant de remplacer le second par un rappel du premier

### Requirement: Synchronisation des accords des couplets
Quand l'option « Synchroniser les accords des couplets » est activée, les accords du premier couplet SHALL être reportés sur chacun des autres couplets, ligne par ligne. Un accord placé sur la n-ième syllabe chantée d'une ligne du premier couplet MUST être placé sur la n-ième syllabe de la ligne correspondante. Toute modification d'accord du premier couplet MUST être reportée aussitôt.

#### Scenario: Report par syllabe
- **WHEN** le premier couplet contient `[Gm]Salut ô Reine des [Dm]anges` et la ligne correspondante du couplet 2 est « Réjouis-toi, ô Marie, par »
- **THEN** le couplet 2 devient `[Gm]Réjouis-toi, ô Ma[Dm]rie, par`

#### Scenario: Accord changé dans le premier couplet
- **WHEN** l'option est activée et l'administrateur remplace Dm par F dans le premier couplet
- **THEN** l'accord correspondant devient F dans tous les autres couplets

#### Scenario: Ligne trop courte
- **WHEN** une ligne d'un couplet a moins de syllabes que la position d'un accord du premier couplet
- **THEN** l'accord est placé sur la dernière syllabe de la ligne, et la ligne est signalée pour vérification

#### Scenario: Ligne en plus
- **WHEN** un couplet a plus de lignes que le premier couplet
- **THEN** les lignes en plus ne reçoivent aucun accord et sont signalées pour vérification

### Requirement: Activation sur des couplets existants
Activer la synchronisation des accords des couplets SHALL remplacer les accords des autres couplets par ceux du premier couplet, placés automatiquement. Si ces accords diffèrent de ceux qui seraient reportés, l'éditeur MUST demander une confirmation avant de les remplacer.

#### Scenario: Accords différents
- **WHEN** le couplet 2 a déjà des accords différents de ceux du couplet 1 et que l'administrateur active l'option
- **THEN** une confirmation est demandée, et le refus laisse l'option désactivée sans rien changer

### Requirement: Placement par syllabe chantée
Le placement automatique SHALL découper chaque ligne en syllabes chantées, selon les groupes de voyelles du français. Un « e » écrit MUST être compté comme chanté, y compris devant une voyelle et en fin de ligne. Une élision non chantée s'écrit avec une apostrophe (« terr’ sainte ») et ne compte pas. L'accord MUST être ancré sur la première lettre de la syllabe.

#### Scenario: Découpage
- **WHEN** la ligne est « Salut ô Reine des anges »
- **THEN** elle est découpée en « Sa-lut-ô-Rei-ne-des-an-ges »

#### Scenario: Élision écrite
- **WHEN** la ligne est « Ô Marie, terr’ sainte où »
- **THEN** elle est découpée en « Ô-Ma-rie-terr’-sain-te-où », sans syllabe pour l'élision

### Requirement: Corrections manuelles conservées
Dans un couplet synchronisé autre que le premier, l'administrateur SHALL pouvoir déplacer un accord à la main. Cette correction MUST être conservée lors des modifications suivantes du premier couplet, sauf si l'accord correspondant du premier couplet est renommé ou supprimé. Les corrections MUST être retrouvées à la réouverture de l'éditeur.

#### Scenario: Correction conservée
- **WHEN** l'administrateur a déplacé l'accord Dm du couplet 2 d'une syllabe, puis déplace un autre accord du couplet 1
- **THEN** Dm reste à la position corrigée dans le couplet 2

#### Scenario: Correction abandonnée
- **WHEN** l'administrateur a corrigé la position de Dm dans le couplet 2, puis remplace Dm par F dans le couplet 1
- **THEN** F est placé automatiquement dans le couplet 2, à la syllabe calculée

#### Scenario: Réouverture
- **WHEN** l'administrateur enregistre une correction, ferme l'éditeur puis le rouvre
- **THEN** l'accord corrigé est toujours affiché comme corrigé et n'est pas replacé

### Requirement: Options mémorisées dans le fichier
L'état de chaque option SHALL être enregistré dans le fichier de la chanson, par `{meta: synchro refrains}` et `{meta: synchro couplets}`, et retrouvé à la réouverture de l'éditeur. Désactiver une option MUST retirer son marqueur sans modifier les paroles ni les accords.

#### Scenario: Réouverture
- **WHEN** l'administrateur active « Synchroniser les refrains », enregistre, puis rouvre l'éditeur
- **THEN** l'option est toujours activée

#### Scenario: Désactivation
- **WHEN** l'administrateur désactive « Synchroniser les accords des couplets »
- **THEN** le marqueur disparaît, les accords des couplets restent tels quels, et ils ne suivent plus le premier couplet
