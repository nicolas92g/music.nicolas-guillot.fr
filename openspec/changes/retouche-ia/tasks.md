# Tasks

## 1. Numéros de ligne (`static/editor/model.js`, `ui.js`)

- [x] 1.1 `parse(text)` note le numéro de ligne source (`src`, à partir de 1) :
  - sur chaque ligne de section : paroles, commentaire, vide, brute ;
  - sur chaque rangée de grille ;
  - sur chaque élément : en-tête de section, grille, rappel, ligne brute.

  `serialize(model, numbers)` remplit, si un `Map` est fourni, le numéro de chaque ligne produite. Ces champs n'apparaissent jamais dans le texte. Tests `node --test` : numéros exacts sur une chanson avec métadonnées, commentaires `#`, sections, grille, `{chorus}` et lignes inconnues ; l'aller-retour `serialize(parse(t)) === t` des tests existants est inchangé ; numéros après insertion d'une ligne.
- [x] 1.2 Marge numérotée dans l'onglet visuel, en couleur atténuée et `aria-hidden` (design, décision 6). Les numéros viennent de `src` tant que `visualChanged()` est faux, de `serialize` sinon, et sont recalculés à chaque rendu. Dans l'onglet texte, « Ligne N » sous la zone de texte suit le curseur. Vérifié dans Chrome headless à 375 et 1280 px : numéros attendus sur une chanson d'essai, avant et après l'ajout d'une ligne, sans défilement horizontal.

## 2. Différences (`static/editor/diff.js`, pur)

- [x] 2.1 `diffLines(a, b)` donne une liste de blocs `same` / `del` / `add` / `change`, avec les anciens et nouveaux numéros (décision 5). Les retraits et ajouts voisins sont appariés en `change`. `diffTokens(x, y)` découpe en accords `[…]`, mots et espaces, et marque les morceaux retirés ou ajoutés. `fold(blocks)` replie les parties inchangées de plus de 3 lignes, avec 1 ligne de contexte. Tests `node --test` :
  - textes identiques (aucun bloc changé) ;
  - accord retiré d'une ligne (`[Am]` en `del` dans la ligne 12, rien d'autre) ;
  - ligne insérée, ligne supprimée, déplacement ;
  - texte vide ;
  - repli des longues parties inchangées ;
  - caractères accentués et emoji (points de code).

## 3. Serveur (`internal/ia`, `internal/web`)

- [x] 3.1 `ia.Retouch(ctx, client, req)`, avec `req` = texte, consigne, ligne visée et modèle. La fonction :
  - construit les messages : consigne système et chanson numérotée `NN| ` ;
  - applique les lignes modifiées du dernier bloc de code (`15| …`, `15-`, `15+| …`), avec repli sur une chanson entière, et rend `message` à défaut de bloc lisible ;
  - applique le garde-fou des lignes perdues, sauf consigne de suppression ;
  - valide avec `chordpro.Check` en ne comptant que les problèmes nouveaux, et fait une seule relance de correction ;
  - rend texte, message, problèmes, coût, jetons et durée.

  Tests avec un faux service OpenRouter (`httptest`) :
  - réponse avec bloc ;
  - lignes modifiées (remplacement, suppression, ajout, bloc vide), bloc illisible ;
  - préfixes recopiés ;
  - réponse sans bloc (question) ;
  - réponse tronquée refusée ;
  - accord invalide corrigé à la relance ;
  - invalide après relance (problèmes rendus) ;
  - problème déjà présent dans le texte envoyé (pas de relance) ;
  - contenu du message utilisateur : numéros et ligne visée.
- [x] 3.2 Route `POST /ia/retouche`, en `editing(admin(…))`, avec contrôle du jeton (décision 1). Elle applique les limites (taille du texte, consigne de 500 caractères au plus, 2 retouches simultanées, délai de 120 s). Seuls les modèles `openrouter/free` et DeepSeek sont acceptés. Réponse JSON `{texte, message, problemes, cout}` ou `{erreur, sature}`. Le journal ne note que le modèle, la durée, les jetons, le coût et l'issue. Tests `internal/web` :
  - visiteur refusé sans appel au service ;
  - jeton invalide ;
  - modèle hors liste ;
  - consigne vide ou trop longue ;
  - texte trop grand ;
  - succès ;
  - 429 d'un modèle gratuit, avec `sature: true` ;
  - journal sans consigne ni texte, vérifié par un tampon ;
  - annulation par le contexte de la requête.
- [x] 3.3 Gabarit `editor.html` : le champ de retouche n'est rendu que si `iaEnabled()`. Le gabarit fournit au script les deux modèles, avec nom et coût indicatif calculé depuis `Models.List()`. Test : rendu avec et sans clé.

## 4. Interface de retouche (`static/editor/ui.js`, `style.css`)

- [x] 4.1 La barre de retouche, sous les onglets, comprend :
  - un champ d'une ligne, envoyé par Entrée ;
  - le choix du modèle, « Gratuit » par défaut et DeepSeek avec son coût, gardé jusqu'au départ de la page ;
  - la pastille « Ligne N × » de la ligne visée : curseur de l'onglet texte, champ de paroles actif ou accord sélectionné ;
  - le raccourci Ctrl+K / ⌘K.

  Pendant l'attente : indicateur et bouton « Annuler » (`AbortController`). Erreurs affichées sous le champ, avec « Réessayer avec DeepSeek » si `sature`. Vérifié dans Chrome headless avec un faux service d'IA : pastille mise à jour en changeant de ligne, retrait par ×, annulation sans changement.
- [x] 4.2 Le panneau des différences contient :
  - les lignes `−` / `+` numérotées et les morceaux en `<del>` / `<ins>` ;
  - le repli « … n lignes inchangées » ;
  - le résumé de l'IA, le coût et les problèmes éventuels ;
  - « Aucune modification proposée » si les textes sont identiques ;
  - les boutons « Accepter » et « Refuser ».

  « Accepter » remplace le texte, recharge l'onglet visuel et affiche « Modifications non enregistrées ». Il est désactivé avec une mention si `currentText()` a changé depuis la demande. « Refuser » ferme sans rien changer. Styles sans CSS en ligne, passage à la ligne des lignes longues. Vérifié dans Chrome headless à 375 et 1280 px :
  - acceptation puis enregistrement ;
  - refus ;
  - texte modifié pendant l'attente ;
  - réponse-question ;
  - aucun défilement horizontal.

## 5. Essais réels, documentation

- [x] 5.1 Essai réel sur une copie d'une chanson du dépôt, sur un serveur de test local avec la clé du `.env`, sans jamais l'afficher. On envoie, avec le modèle gratuit puis avec DeepSeek :
  - « enlève tous les Lam ligne N » ;
  - « mets le refrain en Ré » ;
  - une consigne avec ligne visée ;
  - une consigne ambiguë.

  À noter dans `design.md` : la durée, le coût, et si des lignes non demandées ont été touchées. On ajuste la consigne système si besoin.
- [x] 5.2 README, section IA : la retouche, le modèle gratuit par défaut et DeepSeek, les numéros de ligne, Ctrl+K, la confidentialité. Vérifié par la relecture et par `openspec validate retouche-ia --strict`.
- [x] 5.3 Non-régression : `go test ./...`, `node --test internal/web/jstest/*.test.js` et les essais e2e existants de l'éditeur et des doigtés passent.

## Workflow follow-up

- Commit sur master et déploiement sur le Pi à la demande de l'utilisateur.
- Archivage du change après validation sur téléphone.
