# Design

## Context

- **Création par IA** : `internal/ia` gère déjà la création de partitions par IA.
  - Un client OpenRouter (`Client.Complete`), un catalogue de modèles (`catalog`, dont `openrouter/free` et `deepseek/deepseek-v4.1-flash`) et des messages d'erreur en français. Le 429 des modèles gratuits est déjà traduit.
  - Un agent à outils, lancé en tâche de fond et suivi par la page `/ia`.
  - Pour une retouche, l'agent et les tâches de fond sont trop lourds : une consigne courte, une chanson d'une centaine de lignes et une réponse attendue en quelques secondes.
- **Éditeur** :
  - `static/editor/ui.js` affiche un onglet visuel construit depuis la zone de texte, et un onglet « Texte .cho ». La zone de texte est la seule donnée envoyée à l'enregistrement.
  - Le texte n'est réécrit par `serialize(model)` que si l'éditeur visuel a été modifié (`visualChanged()`). Sinon, c'est le texte d'origine, mise en forme comprise.
  - Les pages d'édition sont réservées à l'administrateur. Le jeton anti-falsification est dans le formulaire (`input[name=csrf]`).
- **Contraintes** :
  - la CSP interdit les styles en ligne ;
  - les modules purs sont testés par `node --test` ;
  - le texte des sources n'est jamais écrit dans le journal.

## Goals / Non-Goals

**Goals:**
- Un aller-retour simple : une requête HTTP, une réponse JSON, sans tâche de fond ni page de suivi.
- Une différence lisible sur téléphone, calculée dans le navigateur.
- Des numéros de ligne exacts, c'est-à-dire ceux du texte qui serait enregistré, dans les deux onglets.

**Non-Goals:**
- Historique des retouches ou annulation en plusieurs étapes. Après « Accepter », on revient en arrière par « Annuler » de l'éditeur, qui abandonne toutes les modifications, ou par une nouvelle retouche.
- Acceptation partielle, bloc par bloc.
- Retouche de plusieurs chansons, ou depuis la page chanson hors éditeur.
- Recherche sur internet ou lecture de pages pendant une retouche.
- Réponse en flux (streaming).

## Decisions

### 1. Une route synchrone `POST /ia/retouche`

**Requête et réponse**
- Le formulaire est encodé en `application/x-www-form-urlencoded`, avec les champs `csrf`, `texte`, `consigne`, `ligne` (numéro, facultatif) et `modele`.
- La réponse JSON est `{ texte, message, problemes, cout }` ou `{ erreur, sature }`.
- Le navigateur envoie la requête avec `fetch`. Il annule par `AbortController` : le contexte de la requête est alors annulé côté serveur, ce qui interrompt l'appel à OpenRouter.

**Protections**
- La route est enveloppée comme les autres (`editing(admin(…))`), avec le même contrôle `auth.SameToken` du jeton.
- Le corps est limité par `http.MaxBytesReader`, à la taille maximale d'une chanson plus une marge.
- La consigne est limitée à 500 caractères.
- Un sémaphore de 2 retouches simultanées répond 429 au-delà.
- Un délai de 120 s couvre la lenteur constatée du modèle gratuit.

**Alternative écartée** : réutiliser les tâches de `/ia` (jobs, suivi, reprise). Elles ajoutent une page, un état serveur et une scrutation, pour une opération de quelques secondes qui n'a pas à survivre à un départ de la page.

### 2. Modèles : gratuit par défaut, DeepSeek en option

- **Liste** : le serveur n'accepte que deux identifiants, `openrouter/free` et `deepseek/deepseek-v4.1-flash`, tirés du catalogue existant. Leurs prix sont relus par `Models.List()`.
- **Défaut** : le gratuit, quel que soit `OPENROUTER_MODEL`, comme demandé.
- **Choix et coût** :
  - le choix est gardé en mémoire de page, sans `localStorage`, pour que chaque ouverture reparte du gratuit ;
  - le coût indicatif de DeepSeek est affiché dans le choix, calculé à partir du prix au million de jetons pour une chanson typique, environ 2 000 jetons lus et 400 produits ;
  - une note signale que le texte peut être conservé par le fournisseur du modèle gratuit, déjà notée au catalogue.
- **Saturation** : le 429 d'un modèle gratuit devient `{ erreur, sature: true }`, et le navigateur propose « Réessayer avec DeepSeek ».
- **Réflexion** : celle d'une demande sans image (`reasoningParam(false)`, désactivée par défaut), pour la rapidité.

### 3. Format d'échange : chanson numérotée, lignes modifiées seulement

**Ce que l'IA reçoit**
- La consigne système, en français, reprend les règles ChordPro du site : notation américaine, sections, `{chorus}` pour rappeler un refrain. Elle impose :
  - de ne changer que ce que demande la consigne ;
  - de rendre, après une phrase qui résume, **uniquement les lignes à changer** dans un bloc ```` ```modifs ````. « `15| texte` » remplace la ligne 15, « `15-` » la supprime, « `15+| texte` » ajoute une ligne après elle (« `0+|` » au début). Les numéros sont ceux de la chanson reçue ;
  - d'interpréter les consignes courtes au plus simple, et de ne répondre par une question, sans bloc, que si la consigne est incompréhensible.
- Le message utilisateur contient la chanson, chaque ligne préfixée `NN| `, puis, s'il y en a une, « Ligne visée : 12 » suivie de la ligne, puis la consigne.

**Lecture de la réponse**
- Le serveur applique les modifications du dernier bloc de code à la chanson envoyée. Les lignes non désignées restent exactement celles envoyées.
- Un bloc vide signifie « aucune modification ».
- Repli : un bloc qui est une chanson entière (avec `{title`) la remplace ; une chanson entière numérotée revient à remplacer chaque ligne.
- Un bloc illisible (numéro hors de la chanson, ligne étrangère au format) n'est pas appliqué : son contenu est montré comme message.
- Sans bloc, le texte de la réponse devient `message`, sauf s'il est lui-même une liste de modifications ou une chanson.
- **Garde-fou** : sur une chanson de plus de 10 lignes, une réponse qui garde moins de la moitié des lignes d'origine est refusée (« réponse incomplète »), sauf si la consigne parle de supprimer.

**Pourquoi ce format plutôt que la chanson complète.** La première version demandait la chanson complète, comme prévu au départ. L'essai réel (tâche 5.1) l'a écartée.
- Le modèle gratuit abîmait des lignes non demandées. Exemples : coquilles (« ordinair' » → « ordinar' »), accords changés ailleurs, crochets retirés sur la moitié de la chanson.
- Il mettait aussi environ 10 s.

Avec les lignes modifiées seulement, mesuré sur *Brave Margot* (82 lignes), décembre 2026 :
- **Modèle gratuit** : 0,6 à 3,5 s. Les lignes non désignées sont intactes par construction. Erreurs restantes, toutes visibles dans les différences :
  - transposition fausse ;
  - [Am] remplacé par N.C. au lieu d'être retiré.
- **DeepSeek** : 0,6 à 1,5 s, environ 0,01 à 0,06 centime. Résultats exacts sur tous les essais : retrait d'accords sur une ligne désignée ou visée, transposition du refrain en Ré, question pour une consigne vague.

### 4. Validation : une correction, puis affichage des problèmes

- La proposition passe par `chordpro.Check`.
- Seuls les problèmes absents du texte envoyé comptent. Une chanson déjà invalide dans l'éditeur ne doit pas bloquer une retouche sans rapport.
- S'il en reste, ils sont renvoyés une fois à l'IA dans la même conversation. Le second résultat est rendu avec `problemes` éventuels. L'acceptation reste possible, et l'enregistrement validera de toute façon.

### 5. Différences calculées dans le navigateur (`static/editor/diff.js`)

**Calcul**
- Module pur, testé par `node --test`.
- Différence par lignes, par plus longue sous-suite commune. Avec une centaine de lignes, O(n·m) suffit et reste simple.
- Les lignes retirées et ajoutées voisines sont appariées en lignes modifiées.
- Pour une ligne modifiée, une seconde différence est calculée sur des jetons : accords `[…]`, mots, espaces. Elle marque les morceaux retirés ou ajoutés.
- Les parties inchangées de plus de 3 lignes sont repliées en « … n lignes inchangées », avec 1 ligne de contexte de chaque côté.

**Rendu**
- Lignes `−` et `+` numérotées : ancien numéro pour les retirées, nouveau pour les ajoutées.
- Fonds de couleur plus symboles. Les morceaux changés sont en `<del>` et `<ins>`, lisibles par les lecteurs d'écran.
- Passage à la ligne des lignes longues (`white-space: pre-wrap`).
- Le panneau est construit avec `createElement` (CSP), sous le champ de retouche.

**Alternative écartée** : calculer la différence côté serveur. Le navigateur a déjà les deux textes, et le module se teste comme les autres modules de l'éditeur.

### 6. Numéros de ligne

**Calcul**
- `parse(text)` note sur chaque ligne et chaque élément du modèle son numéro dans le texte source (`src`).
- `serialize(model, numbers)` remplit, s'il est fourni, un `Map` élément → numéro de ligne produite.
- Au rendu :
  - si `visualChanged()`, les numéros viennent de `serialize`, car c'est le texte qui sera envoyé ;
  - sinon, ils viennent de `src`, pour correspondre au texte d'origine.
- Ces champs sont ignorés par la sérialisation, donc il n'y a pas de perte à l'aller-retour. Le test existant d'aller-retour le vérifie.

**Affichage**
- Dans l'onglet visuel, une petite marge porte le numéro à gauche de chaque ligne de paroles, de commentaire et de grille, en couleur atténuée, avec `aria-hidden`.
- Dans l'onglet texte, sous la zone de texte, « Ligne N » est mis à jour sur `selectionchange`, `keyup` et `click`. On garde la zone de texte simple, sans marge synchronisée : sur téléphone, les lignes passent à la ligne et une marge serait fausse.

### 7. Texte envoyé, ligne visée, acceptation

**Envoi**
- Le texte envoyé est `currentText()` : `serialize(model)` si l'onglet visuel a changé, sinon la zone de texte. C'est la même règle que pour l'enregistrement.
- Le navigateur garde ce texte comme `base` de la proposition.

**Ligne visée**
- Dans l'onglet texte, la ligne du curseur.
- Dans l'onglet visuel, celle du champ de paroles qui a le focus (mode Paroles) ou de l'accord sélectionné (mode Accords).
- Une pastille « Ligne 12 × » la montre. Le × la retire jusqu'au prochain déplacement du curseur.

**Accepter**
- Si `currentText() !== base`, le bouton est désactivé avec la mention « La chanson a changé depuis la demande ».
- Sinon, la zone de texte reçoit la proposition. Dans l'onglet visuel, le modèle est rechargé (`load()`). La mention « Modifications non enregistrées » s'affiche par la règle existante (`textarea.value !== initialText`).

**Raccourci**
- Ctrl+K ou ⌘K donne le focus au champ, sauf dans un champ de saisie d'accord ouvert.

### 8. Journal

Une ligne par retouche : modèle, durée, jetons, coût, issue (proposition, message, invalide, erreur). Jamais la consigne, le texte ni la clé.

## Risks / Trade-offs

- [Le modèle gratuit change d'une demande à l'autre et se trompe sur les consignes difficiles, comme une transposition.] → Seules les lignes qu'il désigne changent. La différence les montre avant application, et le refus est en un geste. DeepSeek, exact aux essais, est à un choix près.
- [Les modèles gratuits sont lents ou saturés.] → Indicateur d'attente, « Annuler », délai de 120 s, et « Réessayer avec DeepSeek » en un geste.
- [Le modèle désigne une mauvaise ligne (erreur de comptage).] → Les numéros sont écrits devant chaque ligne reçue, sans calcul à faire. La différence montre la ligne touchée.
- [La numérotation est fausse si l'élément est mal associé à sa ligne.] → Tests sur `parse` et `serialize` avec lignes brutes, grilles, commentaires et `{chorus}`.
- [Le texte de l'éditeur part chez un fournisseur tiers.] → C'est le cas déjà accepté pour la création par IA. La note du modèle gratuit le rappelle.

## Migration Plan

Aucune donnée ni configuration à migrer : un déploiement normal suffit. Sans clé d'IA, le champ n'apparaît pas. Retour arrière : redéployer la version précédente.
