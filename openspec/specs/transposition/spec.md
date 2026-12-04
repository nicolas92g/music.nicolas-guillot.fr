# transposition Specification

## Purpose

Permet au lecteur de transposer les accords d'une chanson par demi-tons, directement dans la page, pour la jouer dans une autre tonalité. Le capo indiqué reste inchangé.

## Requirements

### Requirement: Commandes de transposition
La page chanson SHALL proposer des commandes pour transposer d'un demi-ton vers le haut, d'un demi-ton vers le bas et revenir à la tonalité d'origine. La transposition MUST s'appliquer sans recharger la page.

#### Scenario: Transposer vers le haut
- **WHEN** le lecteur, avec la notation américaine choisie, active « +1 » sur une chanson contenant `[G]` et `[Em]`
- **THEN** les accords affichés deviennent Ab et Fm sans rechargement de la page

#### Scenario: Retour à l'original
- **WHEN** le lecteur a transposé de +3 puis active « réinitialiser »
- **THEN** les accords affichés redeviennent ceux du fichier, dans la notation choisie, avec leur écriture d'origine

### Requirement: Indication du décalage courant
La page SHALL afficher le décalage de transposition courant en demi-tons lorsqu'il est différent de zéro. Le décalage MUST être ramené à l'intervalle de -11 à +11 et revenir à zéro après un tour complet de 12 demi-tons.

#### Scenario: Décalage affiché
- **WHEN** le lecteur active deux fois « -1 »
- **THEN** la page indique un décalage de -2

#### Scenario: Tour complet
- **WHEN** le lecteur active douze fois « +1 »
- **THEN** le décalage revient à zéro et les accords sont ceux du fichier

### Requirement: Toutes les notes de l'accord sont transposées
La transposition SHALL décaler la fondamentale de chaque accord et, pour les accords avec basse (`C/E`), la note de basse aussi. Le suffixe de l'accord (`m`, `7`, `sus4`, `maj7`, `4-3`, etc.) MUST être conservé tel quel.

#### Scenario: Accord enrichi
- **WHEN** l'accord `[F#m7]` est transposé de +2 (sans tonalité déclarée, notation américaine)
- **THEN** il devient G#m7

#### Scenario: Accord avec basse
- **WHEN** l'accord `[C/E]` est transposé de +2 (sans tonalité déclarée, notation américaine)
- **THEN** il devient D/F#

### Requirement: Accords et grilles transposés ensemble
La transposition SHALL s'appliquer à tous les accords de la page : accords placés dans les paroles, accords des grilles et refrains rappelés.

#### Scenario: Grille transposée
- **WHEN** une chanson contient la grille `| G . . . |` et le lecteur transpose de +2
- **THEN** la grille affiche A

### Requirement: Accords non reconnus
Seuls le silence `N.C.` et les accords invalides (voir la spec `notation-accords`) SHALL rester affichés sans modification, quel que soit le décalage. Tout accord valide MUST être transposé.

#### Scenario: Pas d'accord
- **WHEN** la chanson contient `[N.C.]` et le lecteur transpose de +2
- **THEN** « N.C. » reste affiché tel quel

#### Scenario: Accord invalide
- **WHEN** la chanson contient l'accord invalide `[Gx#]` et le lecteur transpose de +2
- **THEN** « Gx# » reste affiché tel quel

### Requirement: Le capo n'est pas modifié
La transposition MUST NOT modifier l'indication du capo.

#### Scenario: Chanson avec capo transposée
- **WHEN** une chanson déclare `{capo: 2}` et le lecteur transpose de +1
- **THEN** les accords changent et la page affiche toujours « Capo 2 »

### Requirement: La tonalité affichée suit la transposition
Lorsqu'une chanson déclare une tonalité, la tonalité affichée SHALL être transposée du même décalage que les accords, en suivant les mêmes règles de notation et dans la notation choisie par le lecteur.

#### Scenario: Tonalité transposée
- **WHEN** une chanson déclare `{key: G}` et le lecteur, avec la notation américaine choisie, transpose de +2
- **THEN** la page affiche la tonalité A

#### Scenario: Tonalité mineure transposée
- **WHEN** une chanson déclare `{key: Am}` et le lecteur transpose de +1 en notation française
- **THEN** la page affiche la tonalité Sibm

### Requirement: Transposition non persistante
La transposition SHALL concerner uniquement l'affichage en cours. Elle MUST NOT modifier le fichier de la chanson et MUST revenir à zéro au rechargement de la page.

#### Scenario: Rechargement
- **WHEN** le lecteur transpose de +2 puis recharge la page
- **THEN** les accords affichés sont ceux du fichier et le fichier n'a pas été modifié

### Requirement: Choix des dièses et des bémols
Lorsque le décalage n'est pas nul, les notes altérées SHALL s'écrire avec des bémols si la tonalité d'arrivée est à bémols, et avec des dièses sinon. La tonalité d'arrivée est la tonalité déclarée par `{key}`, transposée du décalage.

#### Scenario: Tonalité d'arrivée à bémols
- **WHEN** une chanson déclare `{key: G}` et contient `[G]`, `[C]`, `[D]` et `[Em]`, et le lecteur transpose de +1
- **THEN** la tonalité d'arrivée est Ab et les accords deviennent Ab, Db, Eb et Fm

#### Scenario: Tonalité d'arrivée à dièses
- **WHEN** une chanson déclare `{key: C}` et contient `[C]`, `[F]`, `[G]` et `[Am]`, et le lecteur transpose de +6
- **THEN** la tonalité d'arrivée est F# et les accords deviennent F#, B, C# et D#m

### Requirement: Tonalités à bémols
Les tonalités majeures F, Bb, Eb, Ab et Db, et les tonalités mineures D, G, C, F, Bb et Eb SHALL être considérées comme à bémols. Toute autre tonalité d'arrivée, y compris F# majeur, MUST être considérée comme à dièses.

#### Scenario: Tonalité mineure à bémols
- **WHEN** une chanson déclare `{key: Am}` et contient `[Am]` et `[Dm]`, et le lecteur transpose de +1
- **THEN** la tonalité d'arrivée est Bbm (à bémols) et les accords deviennent Bbm et Ebm

### Requirement: Écriture sans tonalité déclarée
Sans tonalité déclarée, chaque accord SHALL être écrit selon une table fixe : les accords majeurs avec Db, Eb, F#, Ab, Bb, et les accords mineurs (suffixe commençant par `m` sans être `maj`) avec C#m, Ebm, F#m, G#m, Bbm. La basse d'un accord MUST suivre la table des accords majeurs.

#### Scenario: Accord majeur
- **WHEN** une chanson sans tonalité déclarée contient `[A]` et le lecteur transpose de +1
- **THEN** l'accord devient Bb

#### Scenario: Accord mineur
- **WHEN** une chanson sans tonalité déclarée contient `[Dm]` et le lecteur transpose de +1
- **THEN** l'accord devient Ebm

#### Scenario: Basse d'un accord mineur
- **WHEN** une chanson sans tonalité déclarée contient `[Am/C]` et le lecteur transpose de +1
- **THEN** l'accord devient Bbm/Db

### Requirement: Décalage nul
Lorsque le décalage est nul, chaque accord SHALL conserver l'écriture du fichier, sans réécriture des altérations.

#### Scenario: Dièse conservé
- **WHEN** le fichier contient `[A#]` et le décalage est nul
- **THEN** l'accord reste A#
