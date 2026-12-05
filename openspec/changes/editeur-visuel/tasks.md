# Tasks

## 1. Logique pure (node --test)

- [x] 1.1 `transpose.js` : `toUS` (saisie française ou américaine → accord américain ou `null`), cas ajoutés à `testdata/chords.json` et vérifiés aussi côté Go
- [x] 1.2 `editor/model.js` : `parse` / `serialize` (métadonnées, options de synchronisation, sections, lignes, positions en points de code, grilles, rappels `{chorus}`, lignes brutes conservées) ; tests d'aller-retour et d'idempotence
- [x] 1.3 Conversion des 142 partitions : script Node qui écrit les textes reconvertis ; test Go qui compare le rendu (`chordpro.Parse`) avant et après (sauté sans `songs/`)
- [x] 1.4 Report des accords lors d'une modification des paroles (préfixe et suffixe communs) ; tests
- [x] 1.5 `editor/syllables.js` : découpage en syllabes chantées (noyaux, consonnes, groupes inséparables, `ou` + voyelle, `e` muet) ; tests, dont les couplets réels d'O clemens Maria
- [x] 1.6 `editor/sync.js` : couplets (report par rang de syllabe, lignes signalées, corrections déduites et conservées, rapprochement des accords par plus longue sous-suite commune) et refrains (activation, rappels après chaque couplet, refrains différents détectés) ; tests

## 2. Interface

- [x] 2.1 `editor.html` : onglets Visuel / Texte .cho, textarea conservée sans JavaScript, envoi qui sérialise ; protection contre le départ avec des modifications non enregistrées
- [x] 2.2 Formulaire des métadonnées (titre requis, artiste, styles multiples, capo, tonalité) et cases des options de synchronisation
- [x] 2.3 Sections : rendu, libellé, ajout de couplet, refrain ou pont, suppression, ▲▼ ; cartes de rappel du refrain
- [x] 2.4 Mode Accords : lettres par syllabe, barre d'outils (ajout avec suggestions, renommage, ◀▶ lettre et syllabe, suppression), clavier, glisser-déposer à la souris, accords invalides surlignés, notation d'affichage FR/US
- [x] 2.5 Mode Paroles : champ par ligne avec report des accords, ajout et suppression de lignes
- [x] 2.6 Grilles : rangées, mesures, temps, annotation
- [x] 2.7 Synchronisation branchée dans l'interface : report immédiat, confirmations, marques des corrections et lignes signalées
- [x] 2.8 Styles (téléphone d'abord, aucun défilement horizontal à 375 px), page de création `/nouvelle` incluse

## 3. Vérification

- [x] 3.1 Go : marqueurs `{meta: synchro …}` invisibles sur la page chanson ; page d'édition (onglets, scripts versionnés) ; `go test ./...`
- [x] 3.2 Chrome sans affichage, à 375 px et 1280 px : ajouter, renommer, déplacer, supprimer un accord ; modifier des paroles ; ajouter et réordonner une section ; grille ; métadonnées ; refrains et couplets synchronisés avec une correction conservée ; aller-retour Visuel / Texte ; enregistrement et affichage de la chanson ; sans JavaScript
- [x] 3.3 Test réel sur une copie de `songs/` : ouvrir et enregistrer O clemens Maria sans modification (affichage identique), puis activer les deux synchronisations

## Workflow follow-up

- Archiver le changement après relecture (`/openspec-archive-change`), puis déployer.
