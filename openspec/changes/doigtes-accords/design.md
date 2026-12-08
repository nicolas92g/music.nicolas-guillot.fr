# Design

## Context

- **Accords dans la page** : chaque accord valide est rendu `<span class="c" data-chord="Am">`, `N.C.` compris ; les accords invalides ont la classe `invalid`, sans `data-chord`. Cela vaut pour les lignes de paroles et les grilles.
- **Transposition et notation** : `song.js` réécrit le texte de chaque accord en enchaînant `transposeChord` puis `translateChord` (module `transpose.js`). La transposition n'existe que dans le navigateur.
- **Inventaire des 258 partitions** :
  - suffixes les plus fréquents : `""`, `7`, `m`, `m7`, `m6`, `maj7`, `sus4`, `6`, `m7b5`, `sus2`, `7sus4`, `9`, `+`/`aug`/`5+`, `13`, `9sus4`, `dim7`, `add9`, `M7`/`7M`, `7b9`, `7#9`, `m(maj7)`… ;
  - écriture française des altérations : `-` pour diminué (27× `D#-`, accord de passage entre deux A) et `7-` pour septième diminuée (`D#7-`), `+` pour augmenté ;
  - écritures ambiguës : `4-3`, `3`, `m2`, `m4` ;
  - basses : `Ebm/Bb`, `Bm/A`, `D6/F#`… ;
  - capo de 1 à 3.
- **CSP** `default-src 'self'` : pas de script ni d'attribut `style` en ligne. Un SVG construit avec `createElementNS` et des attributs de présentation est autorisé.
- **Prototype** (hors dépôt) de la recherche décrite plus bas : 216 accords (12 notes × 18 types) calculés en 1,4 ms par accord. Les doigtés usuels arrivent en tête pour la plupart (Am, C, D, E, G, Em, A, E7, A7, D7, G7, B7, C7, Am7, Em7, Dm7, Cmaj7, Dm). Il reste à ajuster F, B, Bm et `C/E`.

## Goals / Non-Goals

**Goals:**
- Un seul calcul, pur et déterministe, testé par `node --test`, qui fait office de banque d'accords.
- Des doigtés jouables et naturels, les doigtés usuels en premier.
- Une bulle légère, utilisable au doigt et à la souris, qui ne gêne ni la lecture ni la séance de défilement partagé.

**Non-Goals:**
- Gaucher, accordages ouverts, ukulélé, capo calculé.
- Doigtés imposés par le fichier (`{define}`).
- Page « dictionnaire ».
- Son de l'accord.
- Navigation au clavier d'accord en accord : des centaines d'arrêts de tabulation par chanson gêneraient plus qu'ils n'aident.

## Decisions

### 1. Calcul dans le navigateur, à la demande, plutôt qu'une banque stockée
La banque est l'algorithme et la table des types d'accords. Les doigtés d'un accord sont calculés au premier affichage (≈ 1 à 2 ms), puis gardés en mémoire.

Alternatives écartées :
- **Fichier JSON généré par un outil Go et embarqué** : il faudrait 12 × 12 basses en plus pour les accords à basse. La transposition est déjà côté client, il faudrait donc aussi charger ce fichier. Et deux copies de la logique (Go pour générer, JS pour choisir) finiraient par diverger.
- **Banque saisie à la main** : contraire à la demande, et impossible à rendre complète.

Pour relire la banque, un script `node internal/web/jstest/banque.mjs` l'écrit en texte : chaque accord avec ses doigtés, barrés, doigts et notes.

### 2. Types d'accords : table fermée de formules
Chaque suffixe normalisé donne des intervalles **indispensables** et **facultatifs**, en demi-tons depuis la fondamentale.

**Normalisation** avant la recherche dans la table : parenthèses et virgules retirées. Ainsi `7(b9)` devient `7b9`, `m7(b5)` devient `m7b5`, `m(maj7)` devient `mmaj7` et `add(9)` devient `add9`.

La table couvre les suffixes des partitions du site. Elle est complétée par les types d'accords courants des répertoires pop, folk, chanson et jazz qui manquent encore aux partitions : `madd9`, `add11`, `7sus2`, `69`, `m69`, `maj7#11`, `7#11`, et les écritures françaises `7M`, `m7M`, `-5`, `+5`. La plupart des chansons tiennent dans quelques types : majeur, mineur, puissance (5), puis septièmes, suspendus et notes ajoutées.

| Suffixes | Indispensables | Facultatifs |
|---|---|---|
| `""` | 0 4 | 7 |
| `m` `min` | 0 3 | 7 |
| `7` | 0 4 10 | 7 |
| `m7` `min7` | 0 3 10 | 7 |
| `maj7` `M7` `7M` | 0 4 11 | 7 |
| `mmaj7` `mM7` `m7M` (et `m(maj7)`) | 0 3 11 | 7 |
| `6` | 0 4 9 | 7 |
| `m6` | 0 3 9 | 7 |
| `69` | 0 4 9 2 | 7 |
| `m69` | 0 3 9 2 | 7 |
| `sus4` `sus` `4` `4-3` | 0 5 7 | — |
| `sus2` `2` | 0 2 7 | — |
| `7sus4` | 0 5 10 | 7 |
| `7sus2` | 0 2 10 | 7 |
| `9sus4` | 0 5 10 2 | 7 |
| `add9` `add2` | 0 4 2 | 7 |
| `madd9` `madd2` | 0 3 2 | 7 |
| `add11` `add4` | 0 4 5 | 7 |
| `9` | 0 4 10 2 | 7 |
| `m9` | 0 3 10 2 | 7 |
| `maj9` `M9` | 0 4 11 2 | 7 |
| `11` | 0 10 5 | 7 2 |
| `m11` | 0 3 10 5 | 7 2 |
| `13` | 0 4 10 9 | 7 2 |
| `7b9` `7-9` | 0 4 10 1 | 7 |
| `7#9` `7+9` | 0 4 10 3 | 7 |
| `7#11` | 0 4 10 6 | 7 2 |
| `maj7#11` | 0 4 11 6 | 7 2 |
| `7b5` `7-5` | 0 4 6 10 | — |
| `7#5` `7+5` `7+` `aug7` `+7` | 0 4 8 10 | — |
| `dim` `°` `-` | 0 3 6 | — |
| `dim7` `°7` `7-` | 0 3 6 9 | — |
| `m7b5` `m7-5` `ø` `ø7` | 0 3 6 10 | — |
| `aug` `+` `5+` | 0 4 8 | — |
| `5` | 0 7 | — |

- **Écriture française** : `-` signifie diminué et `+` augmenté, y compris devant un intervalle : `-5` est la quinte diminuée (`m7-5` = `m7b5`), `+5` la quinte augmentée, `-9` et `+9` les neuvièmes altérées.
- **Jazz** : en grille de jazz, `C-7` veut dire Cm7. Le site suit l'écriture française de ses partitions ; `-7` n'est donc pas dans la table et donne « Doigté non disponible », plutôt qu'un doigté faux. `D#-` est donc ré# diminué et `D#7-` ré# septième diminuée (D#dim7), comme le confirment les partitions (accords de passage entre deux A). `-` n'est jamais lu comme mineur.
- `6/9` écrit avec une barre n'est pas un accord valide pour le site : la barre annonce une basse (spec `notation-accords`). On écrit `C69`.
- `4-3` est écrit pour une suspension résolue (quarte puis tierce) : on montre l'accord sus4, joué en premier.
- Les écritures ambiguës (`3`, `m2`, `m4`…) et toute autre écriture absente de la table donnent « Doigté non disponible ». Deviner donnerait un doigté faux, plus gênant qu'aucun doigté.
- Pour la basse `/X` : X devient la note la plus grave, ajoutée aux notes permises si elle n'est pas dans l'accord.

### 3. Recherche sur le manche
- **Accordage** : E2 A2 D3 G3 B3 E4.
- **Fenêtres** : pour chaque fenêtre de 4 cases, de la case 1 à la case 12 (cases 1–4, 2–5…), chaque corde est étouffée, à vide ou appuyée dans la fenêtre.
- **Élagage** : seules les cordes qui font sonner une note permise sont retenues. C'est ce qui ramène le calcul de 120 ms à environ 1 ms.
- **Doigté retenu si**, dans l'ordre (rejets bon marché d'abord) :
  1. les cordes étouffées sont aux bords, côté grave ou côté aigu (Cm7b5 `x3434x`, Bm7b5 `x2323x`), plus au plus **une corde étouffée au milieu**, juste au-dessus d'une corde appuyée dont le doigt la touche pour l'étouffer (Cm7b5 `8x887x`) ;
  2. au moins 3 cordes sonnent (2 pour `5`) ;
  3. la note la plus grave est la fondamentale ou la basse (pour dim7 et aug, accords symétriques, toute note de l'accord) ;
  4. toutes les notes indispensables sont présentes ;
  5. les cases appuyées tiennent dans 4 cases ;
  6. le placement des doigts réussit (décision 4).
- **Doublons et sous-ensembles** : les fenêtres se chevauchent, donc les doublons sont retirés. On retire aussi un doigté identique à un autre avec des cordes en moins, **quand l'autre coûte au plus autant** (décision 5). `xxx220` et `x3x010` disparaissent devant `x02220` et `x32010`. En revanche `x3434x` reste, car le doigté plus complet `x34346` demande un barré. Retirer tout sous-ensemble sans condition, comme dans un premier brouillon, faisait disparaître `xx0232`, `x02220` et `x3434x`.

### 4. Placement des doigts et barré
- Les cases appuyées sont triées par case puis de la corde grave à l'aiguë ; les doigts 1 à 4 leur sont donnés dans cet ordre. Cela redonne le doigté usuel de C, G, Am, D et E.
- Plus de 4 cases appuyées : un **barré de l'index** est tenté sur la case la plus basse. Il couvre de la corde la plus grave appuyée à cette case jusqu'au mi aigu, sans corde à vide ni étouffée sous lui. Les autres cases reçoivent les doigts 2 à 4.
- Plusieurs notes sur la case la plus basse, dont le mi aigu, sans corde à vide entre elles : **petit barré** de l'index (F `xx3211` : index sur si et mi en case 1).
- **Second petit barré** : des notes voisines sur une même case plus haute peuvent être tenues par un seul doigt (annulaire ou auriculaire), comme dans le barré en forme de la (Bb `x13331` : index en barré case 1, annulaire sur ré, sol et si case 3). Les détecteurs de jouabilité qui ignorent ce cas rejettent à tort des doigtés usuels.
- Plus de 4 doigts malgré les barrés : le doigté est rejeté.
- Écart : au plus 4 cases (max − min ≤ 3). C'est plus prudent que le seuil courant de non-jouabilité, à partir de 5 cases, et les positions hautes s'arrêtent à la case 15, rarement utilisées en accompagnement.

Alternative écartée : un modèle de main complet (écarts entre doigts, ordre des doigts selon les cordes). Il serait plus juste mais bien plus lourd. Les règles simples plus le classement suffisent pour les doigtés usuels, et les tests de référence le vérifient.

Écart et position des doigts : les doigts sont numérotés dans l'ordre des cases, en sautant un doigt quand c'est plus naturel (cases 4, 5, 7 : index, majeur, auriculaire). Écart au plus de 2 cases entre deux doigts voisins et entre l'index et l'annulaire, 3 entre l'index et l'auriculaire (Gmaj7 `xx5477` écarté). Un doigt d'une case haute coincé entre une case plus basse côté grave et deux doigts une case plus bas côté aigu est écarté (Gmaj7 `354433`, `3544xx`) ; sans rien côté grave, la main tourne et le doigté reste (C6 `x32210`). Règles ajoutées après essai : un retour d'utilisation a jugé ces Gmaj7 injouables.

### 5. Classement
Chaque doigté reçoit un coût ; le plus faible vient en premier. Le coût additionne :
- **position** : la case appuyée la plus basse × 2 ; c'est le terme dominant, qui fait passer les positions basses d'abord ;
- **barré** : + 2,5 ;
- **doigts** : nombre × 0,5 ;
- **écart** : (écart en cases)² × 0,5, pour que les grands écarts coûtent vite cher (`x50232` passe après `xx0232`) ;
- **cordes à vide hors première position** : + 1 par corde à vide quand la case appuyée la plus basse dépasse la 3ᵉ (le mélange cordes à vide et cases hautes est rarement le doigté usuel) ;
- **cordes** : + 1 par corde qui ne sonne pas, + 0,5 de plus si elle est côté aigu (plus délicate à étouffer), + 1,5 de plus pour une corde étouffée au milieu ;
- **notes facultatives** : + 1 par note facultative absente.

Les poids sont réglés sur une **liste de référence** de doigtés usuels, qui sert de test de non-régression :
- Am `x02210`, C `x32010`, D `xx0232`, E `022100`, G `320003`, A `x02220`, Em `022000`, Dm `xx0231` ;
- E7 `020100`, A7 `x02020`, D7 `xx0212`, G7 `320001`, B7 `x21202`, C7 `x32310` ;
- Am7 `x02010`, Em7 `020000`, Dm7 `xx0211`, Cmaj7 `x32000` ;
- F `133211`, Bm `x24432`, Bb `x13331`, B `x24442`, `C/E` `032010` ;
- Cm7b5 `x3434x`, Bm7b5 `x2323x` ou `x20201`.

Le brouillon a montré que les cordes étouffées côté aigu et au milieu sont nécessaires. Sans elles, le premier doigté de Cm7b5 est `x31312`, peu naturel, et ni `x3434x` ni `8x887x` n'existent. Avec ces règles, le brouillon propose pour Cm7b5 `x31312`, `x3434x`, `x3x342`, `x34346`, `868x7x` et `8x887x`, en 2,0 ms par accord. Il reste à régler l'ordre (`x3434x` en tête) et F (`10321x` passe avant `133211`).

Un tri d'égalité stable (tablature compacte) rend le résultat déterministe. On garde 8 doigtés au plus, dont 3 au plus par position de départ, pour en proposer aussi plus haut sur le manche.

Cordes jouées : un doigté de 3 cordes étouffées ou plus vient après tous les doigtés plus pleins, quel que soit son coût (sauf accord de puissance), et chaque corde étouffée coûte 2. Demande d'utilisation : préférer les doigtés qui font sonner le plus de cordes.

Barrés : un barré de l'index sur 4 cordes ou plus est un avantage (coût négatif), et le coût par doigt reste. Sont pénalisés : un petit barré de 2 ou 3 cordes qui ne finit pas sur la corde aiguë jouée (Am7 `5322x3`), une case d'écart de trop entre deux doigts voisins (Cm `x31013`), une main de 4 doigts sans barré avec des cordes à vide entre ses cases (Gm `310033`), des cordes à vide avec la corde aiguë étouffée (Gm `31003x`). Demande d'utilisation : Gm7 donnait `310031`, injouable, et le barré `353333` n'était pas proposé. C7 commence désormais par le barré `x35353`, l'ouvert `x32310` reste dans les 3 premiers.

### 6. Validation contre une base de doigtés de référence
La liste de référence écrite à la main ne suffit pas : elle vérifie surtout ce que l'on croit déjà. Le calcul est donc comparé à une base indépendante, établie par des guitaristes.

**Base retenue** : `chords-db` (https://github.com/tombatossals/chords-db, licence MIT).
- 2 069 doigtés de guitare, sur 12 notes et une quarantaine de types d'accords ;
- environ 4 doigtés par accord, avec les doigts et les barrés ;
- le doigté usuel en tête.

**Écartée** : la base UCI « Guitar Chords finger positions » (CC BY 4.0) ne donne que les numéros de doigts, sans les cases.

**Fichier de comparaison** : un extrait est versionné dans `internal/web/jstest/testdata/doigtes-reference.json`, avec la mention de licence MIT. Il garde, pour chaque accord dont le type est dans notre table, les doigtés en tablature compacte, dans l'ordre de la base. Le test reste ainsi hors ligne et reproductible ; un script refait l'extrait depuis la base publiée.

**Mesures**, écrites en rapport par `node internal/web/jstest/comparer.mjs` :
- **accord en tête** : part des accords dont le premier doigté de la base est notre premier ; part où il est dans nos 3 premiers ;
- **rappel** : part des doigtés de la base qui respectent nos règles (notes, basse, jouabilité) et figurent dans nos 8 ;
- **rejets expliqués** : pour chaque doigté de la base absent de nos propositions, la règle qui l'écarte (basse qui n'est pas la fondamentale, écart, nombre de doigts, corde étouffée…) ou « classé trop loin ». Un rejet par une règle de jouabilité signale une règle trop stricte.

**Seuils imposés par le test** :
- premier doigté identique pour au moins 70 % des accords ;
- dans nos 3 premiers pour au moins 90 % ;
- rappel d'au moins 80 %.

Chaque écart restant figure dans le rapport, avec sa raison.

**Première mesure, sur le brouillon et 17 types (204 accords)** :
- 37 % de premiers doigtés identiques, 56 % dans nos 3 premiers, rappel de 26 % sur nos 8 propositions ;
- causes relevées :
  - cordes à vide mélangées à des cases hautes (C#m7 : `x42100` au lieu de `x46454`). Les cordes à vide ne doivent être un avantage qu'en première position. Ailleurs, une forme fermée qu'on peut déplacer est préférée ;
  - renversements de la base (Cmaj7 `332000`, C9 `032030`), écartés par notre règle de basse : c'est un choix, compté à part ;
  - accords symétriques (Cdim7 `xx1212`), d'où l'exception de basse pour dim7 et aug.

Les poids du coût (décision 5) se règlent sur cette mesure, sans viser 100 %. Un doigté que la base classe premier peut rester second chez nous si le rapport l'explique.

### 7. Bulle et schéma
- **Script** : module `doigte.js`, chargé par la page chanson.
- **Délégation d'événements** sur `article.song`, pour ne pas poser un écouteur sur chaque accord :
  - `pointerenter`/`pointerleave` pour le survol, seulement à la souris (`pointerType === "mouse"`, ce qui couvre l'ordinateur à écran tactile), avec 250 ms avant l'ouverture et 300 ms de grâce à la fermeture ;
  - `click` pour toucher, ou pour fixer la bulle à la souris ;
  - Échap et un toucher ailleurs ferment la bulle.
- **Nom joué** : `song.js` écrit l'accord transposé, en notation américaine, dans `data-joue`. `doigte.js` le lit, sans dupliquer l'état de transposition, et prend le texte affiché comme titre de la bulle.
- **Position de la bulle** : elle est en position absolue dans le document, sous l'accord, ou au-dessus s'il n'y a pas la place, et recalée dans la largeur de l'écran. Elle défile avec le texte.
- **Contenu de la bulle** :
  - titre ;
  - schéma SVG d'environ 120 × 150 px, aux couleurs `currentColor` et variables CSS pour suivre le thème ;
  - tablature compacte ;
  - ‹ n/N ›.
  - Le SVG a un `aria-label` qui décrit le doigté corde par corde, et la bulle `role="dialog"`.
- **Mémorisation du choix** : dans `localStorage["partitions.doigtes"]`, objet `{ "Am": "x02210", … }` indexé par l'accord américain normalisé. Un doigté mémorisé qui n'est plus proposé est ignoré.
- **Séance** : `seance.js` ignore déjà les `pointerdown` dans la pastille. Il ignore aussi ceux dans `.doigte` et sur les accords, pour que toucher un accord ne compte jamais comme un geste de défilement.

## Risks / Trade-offs

- **[Doigtés jouables mais inhabituels en tête]** → La liste de référence en test bloque toute régression. La commande `banque.mjs` permet de relire la banque entière ; un doigté jugé mauvais devient un cas de test, puis on ajuste les poids.
- **[Cordes étouffées au milieu qui envahissent les accords simples (`x3x010` pour C)]** → Coût supplémentaire, et retrait quand un doigté plus complet est au moins aussi facile. La liste de référence vérifie que les doigtés ouverts usuels restent en tête.
- **[Petit barré et doigts : règles simplifiées]** → Quelques doigtés peuvent afficher des numéros de doigts discutables. Les notes et les cases restent justes : c'est ce que les tests imposent.
- **[Survol gênant à la lecture sur ordinateur]** → Délai de 250 ms avant l'ouverture, fermeture dès qu'on quitte l'accord.
- **[Bulle qui couvre la ligne suivante]** → Elle s'ouvre sous l'accord, ou au-dessus près du bas de l'écran, et se ferme d'un toucher ailleurs.
- **[Écritures ambiguës des partitions (`m2`, `m4`, `3`)]** → « Doigté non disponible » plutôt qu'un doigté deviné. `-` et `+` suivent l'écriture française (diminué, augmenté).
- **[Le site lit `-` comme diminué]** → Cela ne vaut que pour les doigtés. L'affichage et la transposition ne touchent pas au suffixe (spec `notation-accords`).

## Migration Plan

Fonction purement côté client, sans donnée stockée sur le serveur : un déploiement normal suffit. Pour revenir en arrière, il suffit de redéployer la version précédente ; la clé `partitions.doigtes` restée dans les navigateurs ne gêne rien.
