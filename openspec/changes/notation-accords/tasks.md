# Tasks

## 1. Jeu de cas commun et migration du fichier français

- [x] 1.1 Créer `testdata/chords.json` listant des accords valides (`Gm7b5`, `Bb4-3`, `C/E`, `F#m7`, `Csus4`, `Fadd9`…) et invalides (`Solm`, `Fa`, `Do`, `Dom`, `Gm(f)`, `C6/9`, `Gx#`), plus `N.C.` ; vérifier que le fichier est du JSON valide (`python3 -m json.tool`)
- [x] 1.2 Vérifier que la version d'origine de `songs/o-clemens-maria.cho` est commitée dans git (`git log -- songs/o-clemens-maria.cho` non vide et `git status --short songs/` sans modification ; sinon demander à l'utilisateur de la committer, sans committer à sa place), puis convertir le fichier en notation américaine (Solm→Gm, Rém→Dm, Dom→Cm, Fa4-3→F4-3, basse `(fa)`→`/F`, y compris les accords cités dans les commentaires d'en-tête) ; vérifier que `grep -o '\[[^]]*\]'` ne liste plus aucun accord français ni parenthèse et que la relecture de `git diff songs/o-clemens-maria.cho` est correcte

## 2. Validation côté serveur (`notation-accords`)

- [x] 2.1 Écrire dans `internal/chordpro` la grammaire d'accord (note, suffixe en vocabulaire fermé, basse `/note`, silence `N.C.`) et la validation de la tonalité (note + `m` facultatif) ; vérifier avec un test Go qui lit `testdata/chords.json`
- [x] 2.2 Marquer chaque accord et chaque tonalité de la chanson comme valide ou invalide dans le modèle et journaliser un avertissement (fichier + accord) au chargement du catalogue ; vérifier avec un test du catalogue qui charge un fichier contenant `[Gx#]` et `[Solm]` et constate la chanson conservée et deux avertissements
- [x] 2.3 Adapter le template : un accord invalide reçoit la classe `invalid` et pas de `data-chord`, la tonalité invalide pareil ; ajouter le style rouge ; vérifier avec un test `httptest` sur la page d'une chanson contenant un accord invalide et dans le navigateur (rouge, inchangé quand on transpose)

## 3. Analyse, transposition et traduction côté navigateur (`transposition`, `notation-accords`)

- [x] 3.1 Réécrire `internal/web/static/transpose.js` : analyseur d'accord américain unique (sans détection de notation), transposition par hauteurs, tables de tonalités à bémols et de la table fixe sans tonalité, décalage nul sans réécriture ; vérifier avec `node --test` sur les scénarios de la spec (G+1 avec `{key: G}` → Ab, C+6 avec `{key: C}` → F#, A+1 → Bb, Dm+1 → Ebm, Am/C+1 → Bbm/Db, Gm7b5+2 → Am7b5, `A#` à décalage nul)
- [x] 3.2 Ajouter la traduction française (Do, Ré, Mi, Fa, Sol, La, Si, `m` collé, suffixe conservé, basse `/Sol`) dans le même module ; vérifier avec `node --test` : Dm→Rém, Cm→Dom, Cm/G→Dom/Sol, Bb→Sib, C#→Do#, N.C. inchangé
- [x] 3.3 Faire lire à `node --test` le jeu de cas `testdata/chords.json` pour confirmer que l'analyseur JS accepte et rejette exactement les mêmes accords que Go ; vérifier que `node --test` passe
- [x] 3.4 Supprimer l'ancien code de détection et de notation française (`detectNotation`, `FRENCH_ONLY`, basse entre parenthèses) et ses tests ; vérifier que `grep -rn detectNotation internal/` ne renvoie rien

## 4. Page chanson : choix de la notation (`notation-accords`, `affichage-partition`)

- [x] 4.1 Ajouter à la page les boutons FR / US, mémoriser le choix dans `localStorage` (français par défaut, repli en mémoire si indisponible) et appliquer le pipeline analyser → transposer → traduire à tous les accords, grilles et à la tonalité, depuis `data-chord` / `data-key` ; vérifier dans le navigateur : français par défaut, changement sans rechargement, choix conservé sur une autre chanson
- [x] 4.2 Vérifier dans le navigateur les cas de la spec : capo inchangé quand on transpose ou change de notation, tonalité `{key: Am}` +1 → Sibm en français, réinitialiser revient aux accords du fichier, rechargement remet le décalage à zéro
- [x] 4.3 Vérifier que, JavaScript désactivé, la page affiche les accords en notation américaine et que le bloc de contrôle reste masqué

## 5. Documentation et vérification d'ensemble

- [x] 5.1 Mettre à jour `README.md` (notation américaine obligatoire dans les fichiers, grammaire des suffixes, `N.C.`, accords invalides en rouge, choix FR / US, règle dièses/bémols et conseil de déclarer `{key}`) ; vérifier que le README ne cite plus `Solm` ni la détection de notation dans le format des fichiers
- [x] 5.2 Vérification d'ensemble : lancer le serveur sur `songs/`, vérifier qu'aucun avertissement d'accord invalide n'apparaît dans les journaux, parcourir chaque chanson en transposant de -11 à +11 dans les deux notations, et confirmer que `go test ./...` et `node --test` passent

## Workflow follow-up

- Archiver le changement (`/openspec-archive-change`) après relecture ; les specs `transposition` et `affichage-partition` seront modifiées et `notation-accords` créée.
- Committer la migration de `songs/o-clemens-maria.cho` dans un commit à part, pour pouvoir la revenir en arrière facilement.
