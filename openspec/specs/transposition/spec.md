# transposition Specification

## Purpose

Permet au lecteur de transposer les accords d'une chanson par demi-tons, directement dans la page, pour la jouer dans une autre tonalité. Le capo indiqué reste inchangé.

## Requirements

### Requirement: Commandes de transposition
La page chanson SHALL proposer des commandes pour transposer d'un demi-ton vers le haut, d'un demi-ton vers le bas et revenir à la tonalité d'origine. La transposition MUST s'appliquer sans recharger la page.

#### Scenario: Transposer vers le haut
- **WHEN** le lecteur active « +1 » sur une chanson contenant `[G]` et `[Em]`
- **THEN** les accords affichés deviennent G# et Fm sans rechargement de la page

#### Scenario: Retour à l'original
- **WHEN** le lecteur a transposé de +3 puis active « réinitialiser »
- **THEN** les accords affichés redeviennent exactement ceux du fichier

### Requirement: Indication du décalage courant
La page SHALL afficher le décalage de transposition courant en demi-tons lorsqu'il est différent de zéro. Le décalage MUST être ramené à l'intervalle de -11 à +11 et revenir à zéro après un tour complet de 12 demi-tons.

#### Scenario: Décalage affiché
- **WHEN** le lecteur active deux fois « -1 »
- **THEN** la page indique un décalage de -2

#### Scenario: Tour complet
- **WHEN** le lecteur active douze fois « +1 »
- **THEN** le décalage revient à zéro et les accords sont ceux du fichier

### Requirement: Toutes les notes de l'accord sont transposées
La transposition SHALL décaler la fondamentale de chaque accord et, pour les accords avec basse (`C/E`, `Dom(sol)`), la note de basse aussi. Le reste du nom de l'accord (`m`, `7`, `sus4`, `maj7`, etc.) MUST être conservé tel quel.

#### Scenario: Accord enrichi
- **WHEN** l'accord `[F#m7]` est transposé de +2
- **THEN** il devient G#m7

#### Scenario: Accord avec basse
- **WHEN** l'accord `[C/E]` est transposé de +2
- **THEN** il devient D/F#

### Requirement: Accords et grilles transposés ensemble
La transposition SHALL s'appliquer à tous les accords de la page : accords placés dans les paroles, accords des grilles et refrains rappelés.

#### Scenario: Grille transposée
- **WHEN** une chanson contient la grille `| G . . . |` et le lecteur transpose de +2
- **THEN** la grille affiche A

### Requirement: Notation dièses et bémols
Un accord écrit avec un bémol dans le fichier SHALL être transposé en notation bémol. Tout autre accord MUST être transposé en notation dièse.

#### Scenario: Accord en bémol
- **WHEN** l'accord `[Bb]` est transposé de +1
- **THEN** il devient B

#### Scenario: Bémol conservé
- **WHEN** l'accord `[Eb]` est transposé de +3
- **THEN** il devient Gb (et non F#)

#### Scenario: Dièse par défaut
- **WHEN** l'accord `[A]` est transposé de +1
- **THEN** il devient A#

### Requirement: Notation française
La transposition SHALL reconnaître les accords en notation française (Do, Ré, Mi, Fa, Sol, La, Si, éventuellement suivis de # ou b) et les rendre dans la même notation. La basse peut être écrite `/Mi` ou `(mi)` et MUST être transposée en conservant son écriture.

#### Scenario: Accord mineur français
- **WHEN** l'accord `[Solm]` est transposé de +2
- **THEN** il devient Lam

#### Scenario: Bémol français conservé
- **WHEN** l'accord `[Sib4-3]` est transposé de +1
- **THEN** il devient Si4-3, et `[Mib]` transposé de +3 devient Solb

#### Scenario: Basse entre parenthèses
- **WHEN** l'accord `[Dom(sol)]` est transposé de +2
- **THEN** il devient Rém(la)

### Requirement: Détection de la notation d'une chanson
Une chanson SHALL être traitée en notation française dès qu'un de ses accords (ou sa tonalité) commence par Ré, Re, Mi, Sol, La ou Si, ou par Do ou Fa suivis d'une altération, de « m », d'un caractère qui n'est pas une lettre minuscule, ou de rien. Sinon, elle MUST être traitée en notation anglo-saxonne, ce qui lève l'ambiguïté de `Fadd9` ou `Faug`.

#### Scenario: Chanson française
- **WHEN** une chanson contient `[Solm]` et `[Fa4]` et le lecteur transpose de +2
- **THEN** les accords deviennent Lam et Sol4

#### Scenario: Chanson anglo-saxonne
- **WHEN** une chanson contient `[Fadd9]` et `[C]` et le lecteur transpose de +2
- **THEN** les accords deviennent Gadd9 et D

### Requirement: Accords non reconnus
Un accord dont la fondamentale n'est pas une note reconnue dans la notation de la chanson (A à G, ou Do à Si en notation française, éventuellement suivie de # ou b) SHALL être affiché sans modification, quel que soit le décalage.

#### Scenario: Pas d'accord
- **WHEN** la chanson contient `[N.C.]` et le lecteur transpose de +2
- **THEN** « N.C. » reste affiché tel quel

### Requirement: Le capo n'est pas modifié
La transposition MUST NOT modifier l'indication du capo.

#### Scenario: Chanson avec capo transposée
- **WHEN** une chanson déclare `{capo: 2}` et le lecteur transpose de +1
- **THEN** les accords changent et la page affiche toujours « Capo 2 »

### Requirement: La tonalité affichée suit la transposition
Lorsqu'une chanson déclare une tonalité, la tonalité affichée SHALL être transposée du même décalage que les accords, en suivant les mêmes règles de notation.

#### Scenario: Tonalité transposée
- **WHEN** une chanson déclare `{key: G}` et le lecteur transpose de +2
- **THEN** la page affiche la tonalité A

### Requirement: Transposition non persistante
La transposition SHALL concerner uniquement l'affichage en cours. Elle MUST NOT modifier le fichier de la chanson et MUST revenir à zéro au rechargement de la page.

#### Scenario: Rechargement
- **WHEN** le lecteur transpose de +2 puis recharge la page
- **THEN** les accords affichés sont ceux du fichier et le fichier n'a pas été modifié
