# Proposal

## Why

La transposition actuelle déduit la notation (américaine ou française) de chaque chanson en lisant ses accords. Cette détection est fragile : un fichier qui mélange les deux écritures n'est pas transposé correctement, et les accords ambigus (`Do`, `Fa`) dépendent de leur voisinage. Les fichiers eux-mêmes ne suivent pas une écriture unique (`o-clemens-maria.cho` est en français, les autres en américain). Le lecteur ne peut en outre pas choisir comment il veut lire les accords.

## What Changes

- **Stockage canonique** : les accords et la tonalité des fichiers `.cho` s'écrivent désormais dans **une seule notation, la notation américaine** (`Gm`, `Bb4-3`, `C/E`). La basse s'écrit toujours `/note`.
- **Grammaire de l'accord** : une note (A à G, avec `#` ou `b`), un suffixe d'un vocabulaire défini (`m`, `7`, `maj7`, `sus4`, `add9`, `4-3`, etc.) et une basse facultative. Le suffixe est un simple intervalle : il n'est jamais transposé ni traduit. Tout accord conforme est donc transposable.
- **Silence `N.C.`** : seul élément qui n'est pas un accord, accepté et jamais modifié.
- **Accord invalide** (par exemple un accord écrit en français dans un fichier) : la chanson reste affichée, l'accord invalide apparaît tel quel et en rouge, et le serveur écrit un avertissement dans ses journaux.
- **Traitement dans le navigateur, en trois étapes** : analyser l'accord canonique, le **transposer**, puis le **traduire** dans la notation choisie. La détection de notation par chanson disparaît.
- **Choix de la notation d'affichage** : un bouton FR / US sur la page chanson. Le choix est mémorisé dans le navigateur et le français est la valeur par défaut. Sans JavaScript, les accords restent en notation américaine.
- **Écriture française** : Do, Ré, Mi, Fa, Sol, La, Si avec `#` et `b`, mineur en `m` collé (Dm devient Rém, Cm devient Dom), suffixe et basse conservés (`Cm/G` devient `Dom/Sol`).
- **Dièses ou bémols après transposition** : le choix suit la tonalité d'arrivée lorsque la chanson déclare `{key}`, et sinon une table fixe (majeurs Db Eb F# Ab Bb ; mineurs C#m Ebm F#m G#m Bbm). **BREAKING** : l'ancienne règle « bémol d'origine conservé, sinon dièse » est remplacée.
- **Migration** : `songs/o-clemens-maria.cho` est converti en notation américaine, la basse `(fa)` devenant `/F`.

Hors périmètre : l'éditeur en ligne (changement `edition-auth`), la saisie d'accords en français dans l'éditeur, les notations de basse chiffrée ou de polyaccords (`C6/9`).

## Capabilities

### New Capabilities
- `notation-accords` : la notation canonique des accords dans les fichiers, sa validation, le silence `N.C.`, le traitement des accords invalides, la traduction vers l'écriture française et le choix de la notation d'affichage par le lecteur.

### Modified Capabilities
- `transposition` : suppression de la détection de notation et de la notation française propre à la transposition, nouvelle règle dièses/bémols, accords non reconnus réduits à `N.C.` et aux accords invalides, exemples précisés par rapport à la notation choisie.
- `affichage-partition` : le capo et la tonalité s'affichent dans la notation choisie par le lecteur.

## Impact

- `internal/web/static/transpose.js` est réécrit (analyse unique de la notation américaine, transposition, traduction) et `internal/web/static/song.js` reçoit le sélecteur de notation et la mémorisation du choix.
- `internal/chordpro` ou `internal/catalog` valide la grammaire des accords au chargement et journalise les accords invalides. Les templates marquent les accords invalides.
- `songs/o-clemens-maria.cho` est migré. Les trois autres chansons sont déjà en notation américaine.
- Tests Go et `node --test` mis à jour.
