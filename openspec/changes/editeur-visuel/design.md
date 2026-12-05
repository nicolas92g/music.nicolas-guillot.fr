# Design

## Context

- L'éditeur actuel (`editor.html`) est un formulaire `POST` avec un champ `texte`, une `version` qui sert à détecter les conflits, et un jeton CSRF. Le serveur valide le texte avec `chordpro.Check`, l'écrit de façon atomique et déplace le fichier si l'artiste a changé. Tout cela reste inchangé : l'éditeur visuel produit simplement le champ `texte`.
- La politique de sécurité n'autorise que les scripts du site (`default-src 'self'`) : ni CDN, ni script en ligne, ni `eval`. Le front existant est fait de modules ES sans dépendance (`song.js`, `transpose.js`), testés avec `node --test`.
- Le parseur Go reconnaît déjà `{chorus}` (rappel du dernier refrain) et ignore les métadonnées inconnues. `{meta: synchro …}` est donc déjà invisible sur la page.
- `transpose.js` sait analyser un accord américain et le traduire en français, mais pas l'inverse. Le Go dispose déjà de `FrenchToUS`.
- Les vrais fichiers montrent la pratique actuelle : l'administrateur coupe les lignes des couplets suivants pour que les syllabes tombent sous les mêmes accords que dans le couplet 1 (`O clemens Maria`). C'est exactement ce que l'algorithme reproduit, ligne par ligne.

## Goals / Non-Goals

**Goals :**
- Tout faire au toucher, sur un téléphone de 375 px de large.
- Ne jamais perdre de contenu : ce que l'éditeur ne comprend pas est recopié tel quel.
- La logique (modèle, conversion, syllabes, synchronisation) est pure et testée par `node --test`, séparée de l'interface.

**Non-Goals :**
- Préserver la mise en forme exacte du fichier. Après un passage par l'éditeur visuel :
  - les métadonnées sont regroupées en tête ;
  - les abréviations (`{soc}`) sont écrites en entier ;
  - les lignes vides en trop sont retirées.

  L'affichage, lui, est identique. Le mode texte reste là pour qui tient à une mise en forme précise.
- Annuler et refaire (on peut toujours quitter sans enregistrer).
- Synchroniser les ponts, ou plusieurs refrains différents (un seul refrain de référence : le premier).
- Les métadonnées hors du formulaire : elles restent éditables en mode texte.

## Decisions

### 1. Modèle et conversion sans perte (`editor/model.js`)
`parse(texte)` produit :

```
{ meta: { title, artist, styles[], capo, key, favorite, syncChorus, syncVerses },
  extraHead: [lignes brutes],   // # commentaires et directives inconnues de l'en-tête
  items: [ Section | Grid | ChorusRecall | Raw ] }

Section = { kind: "verse"|"chorus"|"bridge"|"none", label, lines: [Line] }
Line    = { type: "lyrics", text, chords: [{ pos, name }] }
        | { type: "comment", text } | { type: "empty" } | { type: "raw", text }
Grid    = { label, rows: [{ measures: [[beat]], note }] }
```

`serialize(model)` écrit dans cet ordre :
- les métadonnées connues, dans un ordre fixe ;
- `extraHead` ;
- les éléments.

`pos` est un indice en **points de code** dans `text`, ce qui évite les erreurs sur les accents et les emojis. Un accord en fin de ligne a `pos = longueur`.

Les lignes `#` et les directives inconnues deviennent des `Raw`, à leur place.

Garantie, testée : `serialize(parse(serialize(parse(t))))` donne le même texte que `serialize(parse(t))`, et `parse(serialize(m))` équivaut à `m`.

Une alternative aurait été d'éditer le texte directement, avec des positions dans le fichier. Elle a été écartée : la synchronisation et le réordonnancement des sections deviennent ingérables.

### 2. Notation des accords
`transpose.js` gagne `toUS(saisie)`, qui accepte « G », « Sol », « Rém7 », « Sib/Ré »… en reprenant la grammaire du Go (`FrenchToUS`). Elle renvoie l'accord américain, ou `null` s'il est invalide. Les cas sont ajoutés à `testdata/chords.json`, partagé avec le Go.

L'éditeur affiche les accords dans la notation choisie par le visiteur (`partitions.notation`), et le fichier reste en notation américaine.

### 3. Paroles modifiées : report des accords
Quand le texte d'une ligne change, on calcule le préfixe commun et le suffixe commun entre l'ancien et le nouveau texte :
- un accord dans le préfixe garde sa position ;
- un accord dans le suffixe est décalé de la différence de longueur ;
- un accord dans la zone remplacée va au début du texte inséré, ou à la lettre suivante si rien n'est inséré.

Cette méthode est simple, prévisible, et couvre l'insertion et la suppression d'un mot.

### 4. Syllabes (`editor/syllables.js`)
`syllables(text)` renvoie les positions de début de chaque syllabe chantée.

**Découpage d'un mot** (les lettres, apostrophes et traits d'union séparent les mots) :
- Les noyaux sont des groupes de voyelles (`aeiouyàâäéèêëîïôöùûüœæ`), avec quelques exceptions :
  - `ou` suivi d'une voyelle est coupé (« ré-jou-is », « jou-er ») ;
  - `oy` / `ay` + voyelle aussi (« pay-er »).
- Les consonnes entre deux noyaux :
  - une seule consonne va avec la syllabe suivante ;
  - avec deux consonnes, la coupure tombe entre elles, sauf pour les groupes inséparables (`ch ph th gn` et consonne + `l`/`r` : « ta-bleau », « ou-vrir »).
- Un « e » écrit est chanté, même devant une voyelle (« sain-te où ») et en fin de ligne (« tem-pê-tes » porte le dernier accord). Les élisions s'écrivent avec une apostrophe (« terr’ sainte ») : une apostrophe suivie d'une lettre colle l'élision au mot suivant (« l'a-mour »), suivie d'autre chose elle termine le mot. *Révisé à l'implémentation* : la règle initiale (« e » muet devant une voyelle et en fin de ligne) donnait de moins bons résultats sur les couplets alignés à la main.
- Une syllabe commence à sa première lettre, consonnes d'attaque comprises : c'est là que l'accord est ancré.

**Vérification** : des tests sur les couplets réels d'*O clemens Maria*. Sur 18 lignes comparables des couplets 2 à 4, 14 retrouvent exactement l'alignement fait à la main. Les 4 autres sont des licences du chanteur, documentées dans le test : « mi-ne » chanté en une syllabe, diérèse « mi-li-eu », « Vier-ge é- » élidé sans apostrophe, « t’ai-me ô ».

### 5. Synchronisation des couplets (`editor/sync.js`)
- Les couplets sont les sections de type `verse`, dans l'ordre du fichier. Le premier est la référence.
- Pour un couplet k ≥ 2, ligne i, le j-ième accord de la ligne i du couplet 1 est placé sur la syllabe de même rang de la ligne i du couplet k, ou sur la dernière syllabe si la ligne est trop courte. Les lignes de paroles sont comptées sans les commentaires ni les lignes vides.
- **Corrections** : un accord du couplet k est une correction quand sa position diffère de celle qu'aurait calculée l'algorithme. Rien d'autre n'est stocké : l'état se déduit à l'ouverture, ce qui satisfait la réouverture sans format supplémentaire.
- **Report d'un changement du couplet 1**, pour chaque accord j :
  - si une correction existe pour (i, j) et que le nom de l'accord j du couplet 1 n'a pas changé, la position corrigée est gardée ;
  - sinon, l'accord est replacé automatiquement.

  Un accord ajouté ou supprimé dans le couplet 1 décale les rangs j : les corrections sont rapprochées par nom et par ordre (plus longue sous-suite commune).
- **Lignes signalées** : celles qui sont trop courtes, et celles en plus par rapport au couplet 1. Une ligne en plus ne reçoit aucun accord.
- Modifier les paroles d'un couplet k replace ses accords automatiques et garde ses corrections, reportées comme au point 3.

L'alternative était de stocker les corrections dans le fichier (par exemple `{meta: correction …}`). Elle a été écartée : la déduction suffit, et le fichier reste du ChordPro ordinaire.

### 6. Synchronisation des refrains
Le refrain de référence est la première section `chorus`. À l'activation :
- les autres sections `chorus` sont remplacées par des `ChorusRecall`, après confirmation si leur texte diffère ;
- un `ChorusRecall` est inséré après chaque couplet qui n'est pas déjà suivi d'un refrain ou d'un rappel.

À chaque ajout de couplet, la même règle s'applique. Comme le rappel `{chorus}` affiche par construction le refrain courant, il n'y a rien à propager.

Dans l'éditeur, un rappel apparaît comme une carte « Refrain (repris) » en lecture seule, qu'on peut déplacer ou supprimer.

### 7. Interface (`editor/ui.js`, `editor.html`, `style.css`)
- **Structure de la page** :
  - la page garde le `<form>` et la `<textarea name="texte">`. Sans JavaScript, rien ne change ;
  - avec JavaScript, des onglets « Visuel » et « Texte .cho » apparaissent ;
  - l'onglet Visuel construit l'interface depuis le texte, et `serialize` remplit la textarea à chaque changement d'onglet et à l'envoi ;
  - aucun nouveau point d'entrée côté serveur.
- **Deux sous-modes**, « Accords » et « Paroles », pour ne pas confondre toucher une lettre et éditer un texte :
  - **Accords** : chaque ligne est affichée lettre par lettre (boutons regroupés par syllabe). Toucher une lettre ouvre une barre d'outils ancrée en bas de l'écran (pratique sur téléphone), avec un champ accord et des suggestions : les accords déjà utilisés dans la chanson.
  - Toucher un accord ouvre la même barre avec : nom, ◀ syllabe, ◀ lettre, lettre ▶, syllabe ▶, Supprimer. Au clavier : flèches (Maj pour la syllabe), Suppr. À la souris : glisser-déposer avec les événements pointeur.
  - **Paroles** : chaque ligne est un champ texte, avec ses accords affichés au-dessus, et des boutons pour ajouter une ligne en dessous ou supprimer la ligne.
- **Sections** : en-tête avec type, libellé modifiable, ▲ ▼ et suppression ; boutons « + Couplet / + Refrain / + Pont » entre les sections.
- **Grilles** : une ligne par rangée ; une mesure est un petit champ « G . . . » ; on peut ajouter ou supprimer des mesures et des rangées, et saisir l'annotation.
- **Options** : deux cases « Synchroniser les refrains » et « Synchroniser les accords des couplets ». Les lignes signalées sont surlignées, et les accords corrigés portent une marque discrète.
- **Modifications non enregistrées** : un indicateur « modifié » est mis à jour, et `beforeunload` demande confirmation tant que rien n'est enregistré. L'envoi du formulaire lève cette protection.
- **Validation côté navigateur** : accords invalides surlignés, titre requis. Le serveur reste l'arbitre : ses messages s'affichent comme aujourd'hui, et l'éditeur visuel se reconstruit à partir du texte renvoyé.

Alternative écartée : un framework (Preact…) ou un éditeur riche. C'est trop lourd pour un Raspberry Pi et un projet sans étape de compilation, et la politique de sécurité interdit les CDN.

### 8. Go
- Ajout d'un test : `{meta: synchro …}` n'apparaît pas sur la page chanson.
- `editor.html` charge `editor/ui.js` (module), et `asset` versionne les nouveaux fichiers. `staticVersion` les inclut déjà, puisqu'il parcourt tout `static/`.

## Risks / Trade-offs

- **[Le découpage en syllabes se trompe]** C'est le français chanté, avec diérèses, élisions et licences. → Les corrections manuelles sont conservées, les lignes douteuses sont signalées, et des tests portent sur des couplets réels.
- **[Le fichier est reformaté]** Le premier enregistrement depuis l'éditeur visuel produit un diff de mise en forme. → C'est documenté. L'affichage est identique, ce qui est vérifié par un test qui convertit les 142 partitions et compare le rendu Go avant et après (fichiers générés par Node, puis comparés par un test Go).
- **[Interface lourde en JavaScript sans framework]** → Un rendu simple, qui reconstruit la section touchée, et des modules séparés : logique pure et DOM.
- **[Le mode texte et le mode visuel divergent]** Le passage par le texte est la seule source de vérité au changement d'onglet. → L'aller-retour est testé.
- **[Le refrain de référence est supprimé alors que des rappels existent]** → Les rappels n'affichent plus rien, comme le comportement actuel du parseur. L'éditeur prévient et propose de promouvoir le rappel suivant en refrain complet.

## Migration Plan

Aucune migration : les fichiers existants s'ouvrent tels quels, et les marqueurs n'apparaissent qu'à l'activation d'une option. Le déploiement suit la procédure habituelle (`deploy/deployer.sh`).

## Open Questions

- Le détail des couleurs et des icônes de la barre d'outils sera ajusté sur captures d'écran pendant l'implémentation.
