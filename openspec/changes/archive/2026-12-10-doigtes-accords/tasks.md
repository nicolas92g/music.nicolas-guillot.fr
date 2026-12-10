# Tasks

## 1. Calcul des doigtés (`static/accords.js`, pur, sans DOM)

- [x] 1.1 Lecture d'un accord américain (fondamentale, suffixe, basse) et table des types (design, décision 2). `chordFormula("Am7")` donne les intervalles indispensables et facultatifs ; `null` pour un suffixe absent de la table (`3`, `m2`, `m4`). Tests `node --test` dans `internal/web/jstest/accords.test.js` :
  - chaque alias de la table ;
  - écriture française : `-` lu diminué (jamais mineur), `7-` lu septième diminuée, `+` et `5+` lus augmenté ;
  - `-5`/`+5`/`-9`/`+9` lus comme altérations (`m7-5` = `m7b5`) ;
  - parenthèses et virgules ignorées (`7(b9)`, `m(maj7)`) ;
  - types ajoutés hors partitions : `madd9`, `add11`, `7sus2`, `69`, `m69`, `maj7#11`, `7#11`, `M9`, `m7M` ;
  - `-7` non reconnu (pas de lecture jazz « mineur ») ;
  - `4-3` lu sus4 ;
  - suffixes inconnus ;
  - basse ajoutée aux notes permises ;
  - chaque suffixe présent dans `songs/` est soit reconnu, soit dans la liste des inconnus voulus.
- [x] 1.2 Recherche sur le manche (décision 3) : fenêtres de 4 cases jusqu'à la case 12, élagage des notes hors accord, règles de jouabilité, fondamentale ou basse au grave, notes indispensables présentes, retrait des doublons et des sous-ensembles. Tests de propriétés sur 12 notes × tous les types :
  - chaque doigté ne fait sonner que des notes permises ;
  - il contient les notes indispensables ;
  - la note la plus grave est la bonne (toute note de l'accord pour dim7 et aug) ;
  - écart ≤ 3 ;
  - cordes étouffées admises aux deux bords (`x3434x`), et au plus une au milieu, juste au-dessus d'une corde appuyée (`8x887x` proposé, `x0x210` refusé) ;
  - au moins 3 cordes jouées (2 pour `5`) ;
  - un doigté inclus dans un autre au moins aussi facile est retiré (`xxx220` absent de A, `x3x010` absent de C), mais `xx0232` (D) et `x3434x` (Cm7b5) restent ;
  - le résultat est déterministe.
- [x] 1.3 Placement des doigts et barré (décision 4) : doigts 1 à 4 par case puis par corde, barré de l'index, petit barré, rejet au-delà de 4 doigts, aucune corde à vide ni étouffée sous un barré. Tests :
  - doigts de C `x32010` (3 2 · 1 ·), Am `x02210`, G `320003` ;
  - barré de F `133211` et de Bb `x13331` ;
  - petit barré de F `xx3211` ;
  - second petit barré à l'annulaire (Bb `x13331` : annulaire seul sur les 3 notes de la case 3, 2 doigts en tout) ;
  - rejet d'un doigté à 5 doigts et d'un écart de 5 cases.
- [x] 1.4 Classement (décision 5) : coût, tri stable, 8 doigtés au plus, 3 au plus par position de départ. Test de la liste de référence : le premier doigté de Am, C, D, E, G, A, Em, Dm, E7, A7, D7, G7, B7, C7, Am7, Em7, Dm7 et Cmaj7 est le doigté usuel ; F `133211`, Bm `x24432`, Bb `x13331`, B `x24442`, `C/E` `032010`, Cm7b5 `x3434x` et Bm7b5 `x2323x` sont parmi les trois premiers, et Cm7b5 `8x887x` parmi les 8 proposés ; `577555` vient après les doigtés de première position de Am. Mesurer le temps de calcul des 12 × tous les types (moins de 5 ms par accord en moyenne dans le test).
- [ ] 1.5 Comparaison à la base de référence (design, décision 6) :
  - script `internal/web/jstest/extraire-reference.mjs` qui produit `testdata/doigtes-reference.json` depuis la base `chords-db` publiée (licence MIT, mention conservée dans le fichier) ;
  - script `internal/web/jstest/comparer.mjs` qui écrit le rapport : accord en tête, 3 premiers, rappel, et pour chaque doigté absent la règle qui l'écarte ou « classé trop loin » ;
  - test `node --test` qui impose les seuils : 70 % de premiers doigtés identiques, 90 % dans nos 3 premiers, 80 % de rappel sur les doigtés conformes à nos règles ;
  - régler les poids du coût jusqu'à atteindre les seuils, puis relire le rapport. Un rejet par une règle de jouabilité conduit soit à corriger la règle, soit à noter la raison dans le rapport.
- [x] 1.6 Script `internal/web/jstest/banque.mjs` qui écrit la banque complète en texte : accord, doigtés, barré, doigts, notes. Vérifier qu'il s'exécute avec `node`, puis relire sa sortie pour repérer les doigtés inhabituels en tête. Chacun devient un cas de la liste de référence, et les poids sont ajustés.

## 2. Bulle et schéma (`static/doigte.js`, `song.js`, styles)

- [x] 2.1 `song.js` écrit l'accord transposé, en notation américaine, dans `data-joue` de chaque accord à chaque rendu (transposition, notation). Test `node` de la fonction de rendu, ou essai dans le navigateur : `data-joue="Bm"` après +2 sur `Am`.
- [x] 2.2 Schéma SVG construit avec `createElementNS` (aucun style en ligne, CSP) :
  - 6 cordes, 5 cases, sillet épais en première position, sinon « 5 fr » ;
  - ○ et × au-dessus des cordes ;
  - pastilles numérotées par doigt, barré arrondi ;
  - `aria-label` qui décrit le doigté.

  Test `node` de la description et des coordonnées (fonction pure qui produit la liste des éléments), puis vérification visuelle.
- [x] 2.3 Bulle :
  - délégation sur `article.song` : survol à la souris (`pointerType === "mouse"`) (250 ms à l'ouverture, 300 ms de grâce), clic ou toucher, Échap, toucher ailleurs ;
  - titre affiché, ‹ n/N › ;
  - placement sous ou au-dessus de l'accord, dans la largeur de l'écran ;
  - « Doigté non disponible » ;
  - rien sur `N.C.`, les accords invalides et les accords masqués ;
  - fonctionne aussi dans les grilles.
- [x] 2.4 Mémorisation du choix dans `localStorage["partitions.doigtes"]` par accord américain normalisé ; un choix qui n'est plus proposé est ignoré. Vérifier qu'il est repris sur une autre chanson.
- [x] 2.5 Styles de la bulle : thème du site, lisibilité à 375 px, aucun défilement horizontal, masquée à l'impression, au-dessus de la pastille de séance.
- [x] 2.6 `seance.js` : un `pointerdown` sur un accord ou dans la bulle n'est pas un geste de défilement. Vérification dans l'essai de bout en bout de la séance : toucher un accord chez un suiveur ne met pas le suivi en pause.
- [x] 2.7 README : la bulle de doigté (toucher, survol, choix mémorisé, « Doigté non disponible »), les commandes `banque.mjs` et `comparer.mjs` avec les derniers chiffres du rapport, et la source de la base de référence avec sa licence MIT.

## 3. Vérification d'ensemble

- [x] 3.1 `GOTOOLCHAIN=local go test -race ./...`, `node --test internal/web/jstest/*.test.js` et `openspec validate doigtes-accords` passent
- [x] 3.2 Essai de bout en bout dans Chrome sans affichage, à 375 px (toucher) et à 1280 px (survol). À vérifier :
  - le schéma de Am (`x02210`) ;
  - la transposition +2 qui donne « Sim » en notation française ;
  - le parcours ‹ › et le choix repris sur une autre chanson ;
  - « Doigté non disponible » sur un type inconnu ;
  - rien sur `N.C.` ;
  - la bulle dans l'écran près des bords ;
  - aucune erreur JavaScript et aucun défilement horizontal ;
  - le parcours de séance existant passe toujours.

## Workflow follow-up

- Commiter et déployer à la demande de l'utilisateur.
- Archiver le change une fois la fonctionnalité validée sur téléphone.
