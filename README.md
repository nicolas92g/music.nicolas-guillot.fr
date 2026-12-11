# Partitions

Petit site web pour consulter des partitions de guitare (paroles + accords). Il est conçu pour tourner sur un Raspberry Pi 3 : un seul binaire Go, sans base de données ni dépendance d'exécution.

- Accords affichés au-dessus des paroles, y compris sur téléphone
- Transposition par demi-tons dans le navigateur, avec le capo affiché à titre informatif
- Accords affichés au choix en notation française (Do, Ré, Mi…) ou américaine (C, D, E…)
- Taille de la partition réglable (A− / A+, de 60 % à 160 %, mémorisée), police plus compacte sur téléphone
- Accueil avec une sélection au hasard (chansons, artistes), les styles et un bouton « Une chanson au hasard » (`/hasard`), puis la liste complète
- Navigation par artiste (les plus fournis en tête) et par style
- Création, modification et suppression des partitions depuis le site, réservées à l'administrateur
- Séance de défilement partagé : une personne fait défiler la partition sur son téléphone, celui du guitariste suit

## Format des partitions

Chaque chanson est un fichier texte [ChordPro](https://www.chordpro.org/) d'extension `.cho`, rangé dans le dossier `songs/` par artiste : `songs/<artiste>/<titre>.cho`. Le chemin donne l'URL : `songs/gilles-vigneault/le-vent-du-nord.cho` est servi à `/gilles-vigneault/le-vent-du-nord`. Les anciennes adresses `/chanson/<titre>` redirigent vers la nouvelle.

Le rangement est **automatique** : au démarrage et dès qu'un fichier change, tout `.cho` mal placé (posé à la racine de `songs/`, ou dans le dossier d'un autre artiste) est déplacé dans le dossier de son artiste, sans que son contenu ni son nom changent (`-2`, `-3`… si le nom est déjà pris). Le nom du dossier est celui de l'adresse de la page de l'artiste (minuscules, sans accents, tirets) ; les chansons sans artiste vont dans `_inconnu/`. Il suffit donc de copier un fichier dans `songs/` : il se range tout seul. Changer l'artiste d'une chanson (dans l'éditeur du site ou à la main) déplace son fichier ; changer son titre ne renomme rien. Un fichier illisible ou sans titre reste à la racine, avec un avertissement dans le journal. Les noms `artiste`, `style`, `chanson`, `static`, `ia` et `seance` sont réservés aux pages du site : un artiste qui porte l'un d'eux est rangé dans `<nom>-2`.

```
{title: Le vent du nord}          obligatoire ({t: ...} accepté)
{artist: Artiste Exemple}
{meta: style folk}                un style par ligne, plusieurs possibles
{meta: favori}                    chanson favorite : étoile jaune, en tête des listes
{capo: 2}                         affiché « Capo 2 », ne modifie pas les accords
{key: A}                          tonalité (« Am » pour mineur), suit la transposition ;
                                  la déclarer améliore le choix dièses/bémols

{start_of_grid: Intro}            accords seuls ; « . » prolonge l'accord
| G . . . | Em . . . | x2
{end_of_grid}

{start_of_verse: Couplet 1}       aussi : start_of_chorus, start_of_bridge
[G]Le vent du nord em[Em]porte nos chansons
{end_of_verse}                    (abréviations sov/eov, soc/eoc, sob/eob, sog/eog)

{start_of_chorus: Refrain}
[C]Souffle, souffle, [G]vent du nord
{end_of_chorus}

{chorus}                          reprend le dernier refrain
{comment: Finir en arpèges}       indication affichée ({c: ...} accepté)
# ligne ignorée (note privée)
```

- Un accord `[X]` tombe sur la lettre qui le suit. Une ligne sans crochets contient des paroles seules.
- **Les accords s'écrivent toujours en notation américaine** dans les fichiers : `[Gm]`, `[Bb]`, `[F#m7]`, `[C/E]` (basse après une barre oblique). Le français n'est qu'un affichage : bouton **FR / US** sur la page chanson, français par défaut, choix mémorisé dans le navigateur. Sans JavaScript, les accords s'affichent en américain.
- Un accord = une note (`A` à `G`, avec `#` ou `b`) + un suffixe + une basse facultative. Le suffixe est limité à `m`, `min`, `maj`, `M`, `dim`, `aug`, `sus`, `add`, `+`, `-`, `°`, `ø`, des chiffres, `#`, `b`, des parenthèses et des virgules (`Gm7b5`, `Csus4`, `Bb4-3`, `A7(b9,#11)`). `[N.C.]` (silence) est le seul contenu accepté qui ne soit pas un accord ; il n'est jamais transposé.
- Tout autre contenu est un **accord invalide** (`[Solm]`, `[Fa]`, `[C6/9]`, `[Gm(f)]`…) : la chanson reste affichée, l'accord apparaît en rouge, inchangé, et le serveur écrit un avertissement (fichier + accord) dans son journal.
- Transposition : l'accord est d'abord transposé, puis traduit. Les notes altérées suivent la tonalité d'arrivée si `{key}` est déclarée (bémols pour F, Bb, Eb, Ab, Db et D, G, C, F, Bb, Eb mineurs ; dièses sinon). Sans `{key}`, une table fixe s'applique : majeurs Db Eb F# Ab Bb, mineurs C#m Ebm F#m G#m Bbm (A +1 donne donc Bb, Dm +1 donne Ebm). Le capo n'est jamais modifié.
- Les directives inconnues sont ignorées. Un fichier sans titre est ignoré et signalé dans le journal du serveur.
- Les chansons sans artiste sont rangées sous « Artiste inconnu », celles sans style sous « Sans style ».
- Dans toutes les listes (accueil, artiste, style), les chansons favorites viennent en tête, puis les autres, chaque groupe par ordre alphabétique. Connecté, l'administrateur pose ou retire un favori d'un clic sur l'étoile, à droite de chaque chanson dans les listes et à droite du titre sur la page de la chanson : seule l'étoile change, sans rechargement (la liste est réordonnée au prochain affichage). Cela ajoute ou retire `{meta: favori}` dans le fichier. Les visiteurs voient une étoile jaune à droite des favorites.
- **Mise en retrait**, l'inverse d'un favori : la flèche « ↓ » à gauche de l'étoile (administrateur) ajoute ou retire `{meta: retrait}`. Une chanson en retrait n'est jamais tirée au hasard (accueil, « Une chanson au hasard ») et vient en dernier dans les listes, repliée sous « En retrait (N) ». Favori et retrait s'excluent ; l'éditeur propose aussi la case « En retrait ».
- Un fichier ajouté, modifié, renommé ou supprimé à la main est pris en compte automatiquement, en moins d'une seconde, sans redémarrage. Si le fichier modifié devient invalide (titre effacé par exemple), le site garde sa dernière version valide et l'erreur est signalée dans le journal.
- Toutes les chansons sont gardées en mémoire (environ 15 Ko chacune) : prévu pour quelques milliers de chansons, soit quelques dizaines de Mo sur un Raspberry Pi 3.
- Le dossier est surveillé grâce aux notifications du noyau Linux (aucun travail tant que rien ne change), avec repli sur une vérification toutes les 5 secondes. Exception : sur un partage réseau (NFS, SMB) monté sur le serveur, les modifications faites depuis une autre machine ne sont pas toujours signalées ; redémarrez alors le service.

Le dossier `songs/` n'est pas suivi par git : il contient vos propres partitions, pensez à le sauvegarder (y compris `songs/.corbeille/`).

## Lancer en local

Il faut Go 1.22 ou plus récent.

```sh
go run ./cmd/partitions                 # http://127.0.0.1:8080
go run ./cmd/partitions -addr :8080 -songs /chemin/vers/songs
```

| Option   | Défaut           | Rôle                                   |
|----------|------------------|----------------------------------------|
| `-addr`  | `127.0.0.1:8080` | adresse d'écoute (locale, derrière le reverse proxy) |
| `-songs` | `./songs`        | dossier des fichiers `.cho`            |
| `-password-file` | `.env`   | fichier contenant le haché du mot de passe administrateur ; s'il est absent, l'édition est désactivée |

## Édition en ligne

L'édition est réservée à un seul administrateur, identifié par un mot de passe (12 caractères au minimum). Seul son haché bcrypt est stocké. Pour l'activer :

```sh
go run ./cmd/partitions hash-password    # saisie masquée, deux fois ; affiche le haché
```

Placez le haché dans un fichier `.env`, dans le dossier d'où le serveur est lancé (lu par défaut, ignoré par git), puis lancez simplement `go run ./cmd/partitions` :

```sh
PARTITIONS_PASSWORD_HASH='<haché>'
```

Les apostrophes sont conseillées : le haché contient des `$`. L'option `-password-file` permet d'utiliser un autre fichier, au format `.env` ou ne contenant que le haché.

Le lien « Connexion » apparaît alors à droite de l'en-tête. Une fois connecté (session de 30 jours, perdue au redémarrage du serveur), les liens « Nouvelle chanson », « Modifier » et « Supprimer » apparaissent. En local, le navigateur accepte le cookie de session sur `http://127.0.0.1` ; sur Internet, le site doit être servi en HTTPS.

- **Éditeur visuel** : la page de modification s'ouvre sur l'onglet « Visuel ». En mode « Accords », on touche une lettre pour y poser un accord (saisie française ou américaine) ou un accord pour le renommer, le déplacer (boutons, flèches du clavier, Maj pour une syllabe, ou glisser-déposer) ou le supprimer. En mode « Paroles », chaque ligne est un champ et les accords suivent leurs lettres. On y ajoute, supprime et réordonne aussi les sections, et on modifie les grilles et les métadonnées. L'onglet « Texte .cho » donne le texte brut ; sans JavaScript, la page reste un simple éditeur de texte. Un fichier ouvert puis enregistré sans modification n'est pas reformaté.
- **Synchronisation** (options de l'éditeur visuel, mémorisées dans le fichier par `{meta: synchro refrains}` et `{meta: synchro couplets}`) :
  - les refrains : le premier refrain est rappelé (`{chorus}`) après chaque couplet ;
  - les accords des couplets : ceux du couplet 1 sont reportés sur les autres, syllabe chantée par syllabe. Un « e » écrit est chanté ; une élision s'écrit avec une apostrophe (« terr’ sainte »). Un accord déplacé à la main dans un autre couplet reste à sa place (souligné en pointillés), sauf si l'accord correspondant du couplet 1 est renommé ou supprimé. Les lignes douteuses sont signalées.
- **Validation** : une chanson sans titre, avec un accord ou une tonalité invalide (notation américaine obligatoire dans les fichiers) n'est pas enregistrée.
- **Conflits** : si le fichier a changé depuis l'ouverture de l'éditeur, l'enregistrement est refusé ; on peut recharger ou forcer.
- **Retour arrière** : un formulaire validé (enregistrement, création, suppression) quitte l'historique du navigateur. Après « Enregistrer », on revient sur la chanson, rechargée dans sa version enregistrée, et Retour mène à la page d'avant, sans repasser par l'éditeur ; après une création (à la main ou par l'IA), il mène à la page d'où l'on était parti, jamais au formulaire déjà envoyé, ce qui évite les doublons. « Annuler » revient en arrière plutôt que d'ajouter une page. Sans JavaScript, ou en cas d'erreur (texte invalide, conflit), les formulaires fonctionnent comme avant (`static/navigation.js`).
- **Identifiant** : il est dérivé du titre à la création (`Été indien` → `ete-indien`) puis ne change plus.
- **Corbeille** : une chanson supprimée est déplacée dans `songs/.corbeille/<artiste>/`, sous un nom horodaté. Pour la restaurer, replacez le fichier dans `songs/` (sans l'horodatage si vous voulez retrouver la même adresse) : il est rangé et réapparaît aussitôt.
- **Sécurité** : 5 échecs de connexion en 15 minutes bloquent l'adresse IP pendant 15 minutes. Derrière Caddy, l'adresse du client est lue dans `X-Forwarded-For`, que Caddy renseigne par défaut.

## Création avec l'IA

La page « Créer avec l'IA » (menu de l'administrateur) tire une partition de sources existantes : photos d'une partition papier prises depuis la page (appareil photo du téléphone), images, PDF, fichiers texte ou ChordPro, lien vers une page web de partition, texte collé, et une consigne libre. Un agent d'IA, joint par [OpenRouter](https://openrouter.ai), lit les sources et rend une partition ChordPro valide :

- les accords sont convertis en notation américaine (Rém → Dm) ;
- s'ils ne sont écrits que sur le premier couplet, ils sont reportés sur les autres (à défaut, l'option de synchronisation des couplets est activée et l'éditeur les place à l'ouverture) ;
- l'artiste, le style ou la tonalité absents sont cherchés sur internet, avec leurs sources ;
- le style est choisi en priorité parmi ceux déjà utilisés sur le site (même orthographe) ;
- les accords viennent uniquement des sources : les recherches ne servent jamais à en trouver d'autres, sauf si les sources n'en contiennent aucun ; les remarques le disent alors, avec la page reprise ;
- aucun accord n'est déduit d'une portée musicale : une partie sans accord écrit reste sans accords, et les remarques le signalent.

Sur ordinateur, une capture d'écran se colle directement dans la page avec **Ctrl+V** (⌘V sur Mac), hors d'un champ de texte, ou avec le bouton « Coller une capture » quand le navigateur l'autorise ; des fichiers peuvent aussi être glissés sur la zone des photos. Les photos sont réduites dans le navigateur (2000 pixels, JPEG) et envoyées dans l'ordre de la liste (▲▼ pour réordonner, ✕ pour retirer). La génération tourne en arrière-plan, 8 minutes au plus. La page affiche les étapes (lectures, recherches), le nombre de jetons consommés et le coût, mis à jour après chaque appel au modèle. Si l'IA part dans une mauvaise direction, **« Arrêter l'IA »** l'interrompt : le formulaire reste rempli (photos comprises), il suffit de préciser la consigne et de relancer ; sans JavaScript, « Préciser la consigne et relancer » reprend les champs de texte. À la fin, la partition s'ouvre dans l'éditeur, avec les remarques de l'IA, les sources consultées et le coût. **Rien n'est enregistré avant « Enregistrer »**. Les générations récentes de la session restent accessibles une heure depuis la page.

**Modèle** : une liste déroulante propose un modèle gratuit et quelques modèles bon marché, retenus après essai sur une partition photographiée, avec leur prix par million de jetons (lus / produits). Les prix sont relus chez OpenRouter toutes les 12 heures. Le dernier modèle choisi est mémorisé dans le navigateur ; seuls les modèles de la liste sont acceptés par le serveur.

| Modèle | Essai (2 photos) | Usage |
|---|---|---|
| Modèle gratuit (`openrouter/free`) | 40 s, gratuit, une erreur d'accord | OpenRouter choisit un modèle gratuit disponible ; parfois saturé |
| DeepSeek V4.1 Flash (par défaut) | 20 s, 0,01 $ (avec une recherche) | le moins cher des payants |
| Gemini 3.1 Flash Lite | 6 s, 0,004 $ | photos et PDF, le plus rapide |
| Gemini 3.8 Flash | 8 s, 0,007 $ | le plus précis |
| Claude Haiku 5.5 | 45 s, 0,018 $ | très fiable, plus lent |
| GPT Luna (`~openai/gpt-luna-latest`) | non essayé | petit modèle d'OpenAI, dernière version |
| Claude Sonnet 5.5 | non essayé | plus puissant, environ 20 fois le prix de DeepSeek |
| GPT Sol (`~openai/gpt-sol-latest`) | non essayé | plus puissant, environ 20 fois le prix de DeepSeek |

Configuration, dans le même `.env` que le mot de passe (une variable d'environnement du même nom est prioritaire) :

```sh
OPENROUTER_API_KEY='sk-or-…'                     # obligatoire : sans clé, la page explique comment l'activer
OPENROUTER_MODEL='deepseek/deepseek-v4.1-flash'   # facultatif : modèle choisi par défaut (ajouté à la liste s'il n'y est pas)
OPENROUTER_REASONING=''                           # facultatif : off, low, medium ou high
```

- **Réflexion** : par défaut, le modèle réfléchit (`low`) quand la demande contient une photo ou un PDF (sans cela, il invente des lignes), et répond directement pour un lien ou un texte, déjà structurés.
- **Coûts** constatés : voir le tableau ; une recherche sur internet coûte environ 0,008 $, même avec le modèle gratuit (6 au plus par génération, et 8 pages lues). Une limite de dépense peut être fixée sur la clé, dans OpenRouter.
- **PDF** : son texte est extrait par OpenRouter, qui perd l'alignement des accords au-dessus des paroles : leur position est approximative. Une photo ou une capture des pages donne un meilleur placement.
- **Limites** : 12 photos ou fichiers et 25 Mio par demande, 20 000 caractères de texte collé, 2 générations simultanées.
- **Confidentialité** : les sources sont envoyées à OpenRouter et au fournisseur du modèle. La clé n'est jamais envoyée au navigateur ni écrite dans le journal, qui ne contient pas non plus le contenu des sources : seulement la durée, le coût et le nombre d'appels de chaque génération.
- **Pages lues** : seulement des adresses publiques en `http` ou `https` (jamais le serveur lui-même ni le réseau local), 2 Mio et 15 secondes au plus.
- Une partition tirée d'un site ou d'un recueil reste soumise au droit d'auteur : elle est pour un usage personnel.

## Retouche par l'IA dans l'éditeur

Dans l'éditeur d'une chanson (modification comme création), le champ **« Retouche IA »** reçoit une consigne d'une ligne : « enlève tous les Lam ligne 12 », « mets le refrain en Ré », « ajoute {chorus} après le couplet 2 ». Entrée envoie, **Ctrl+K** (⌘K sur Mac) place le curseur dans le champ. Le champ n'apparaît qu'avec une clé `OPENROUTER_API_KEY`.

- **Images** : le bouton 📷 joint une photo (sur téléphone : appareil photo ou galerie) ou une image ; une capture d'écran se colle avec Ctrl+V dans le champ ou hors de tout champ de texte. Jusqu'à 4 images, réduites dans le navigateur (2000 pixels, JPEG), ✕ pour en retirer une. Elles servent de référence à la consigne : « corrige les accords d'après la photo », « ajoute le couplet de l'image ». Avec une image, la consigne est facultative : l'IA met la chanson en accord avec l'image.

- **Numéros de ligne** : chaque ligne de l'éditeur visuel porte dans la marge son numéro dans le texte ChordPro. L'onglet « Texte .cho » indique la ligne du curseur (« Ligne 12 »).
- **Ligne visée** : la ligne du curseur, ou de l'accord sélectionné, est jointe à la demande (pastille « Ligne 12 × », × pour la retirer). « Enlève les Lam ici » suffit donc.
- **Fonctionnement** : l'IA reçoit la chanson telle qu'elle est dans l'éditeur, modifications non enregistrées comprises, avec ses numéros de ligne. Elle rend seulement les lignes à remplacer, supprimer ou ajouter. Le serveur les applique et laisse les autres lignes intactes, puis vérifie la partition ; une proposition invalide est renvoyée une fois à l'IA pour correction. Elle n'a ni outil ni recherche sur internet.
- **Différences** : la proposition s'affiche avant d'être appliquée. Les lignes retirées (−) et ajoutées (+) sont numérotées, les accords et mots changés sont mis en évidence, les parties inchangées sont repliées. **« Accepter »** met le texte dans l'éditeur, sans enregistrer ; **« Refuser »** ne change rien. Si la chanson a été modifiée pendant l'attente, seul « Refuser » reste possible. Tant que la proposition attend une décision, « Enregistrer » est retenu (sinon l'ancien texte serait enregistré sans elle) ; les deux boutons restent collés au bas de l'écran pendant la lecture d'une longue différence. Une consigne trop vague reçoit une question en retour.
- **Modèle** : le modèle gratuit d'OpenRouter par défaut, à chaque ouverture de l'éditeur ; DeepSeek V4.1 Flash, GPT Luna et GPT Sol (`~openai/gpt-luna-latest`, `~openai/gpt-sol-latest`, dernières versions d'OpenAI) en option. S'il est saturé, « Réessayer avec DeepSeek » renvoie la même consigne.

Essai sur *Brave Margot* (82 lignes), décembre 2026 (avec une photo de la ligne 9 aux accords changés : DeepSeek et GPT Sol exacts, GPT Luna bons accords mais le premier mal placé) :

| Modèle | Durée | Coût | Qualité |
|---|---|---|---|
| Gratuit (`openrouter/free`) | 0,6 à 3,5 s | gratuit | bon sur les consignes simples (accords d'une ligne) ; transposition fausse : relire les différences |
| DeepSeek V4.1 Flash | 0,6 à 1,5 s | 0,01 à 0,06 centime | exact sur tous les essais, transposition comprise |
| GPT Luna | 8 à 10 s | 0,03 à 0,04 centime | a supprimé un mot des paroles avec l'accord et perdu un 7 en transposant : relire les différences |
| GPT Sol | 1,4 à 3,5 s | 0,5 à 0,7 centime | exact sur tous les essais, transposition comprise ; demande une précision sur une consigne vague |

- **Limites** : 64 Kio de texte, consigne de 500 caractères, 4 images (8 Mio chacune, 20 Mio par demande), 2 retouches simultanées, 2 minutes au plus.
- **Confidentialité** : la chanson, la consigne et les images sont envoyées à OpenRouter et au fournisseur du modèle, qui peut les conserver dans le cas du modèle gratuit. Le journal note seulement le modèle, la durée, les jetons, le coût et l'issue : jamais la consigne, le texte ni la clé.

## Séance de défilement partagé

Pour jouer sans lâcher la guitare : une autre personne fait défiler la partition sur son téléphone, et le vôtre suit, au même endroit du texte.

- **Ouvrir** : menu de l'administrateur → « Séance », choisir son rôle (**suiveur** : mon écran suit ; **pilote** : je fais défiler), puis « Ouvrir la séance ». Une seule séance à la fois : en ouvrir une nouvelle termine l'ancienne.
- **Inviter** : la page affiche un QR code et le lien (« Partager le lien » sur téléphone). La personne scanne le QR code, choisit son rôle (l'inverse du vôtre par défaut) et touche « Rejoindre » : elle arrive sur la chanson que vous avez ouverte. Pas de compte à créer ; 10 participants au plus.
- **Synchronisation par chanson** : chacun navigue librement ; le défilement se synchronise entre les participants qui ont la même chanson ouverte. En arrivant sur une chanson suivie, on est placé à la position en cours. La position est une ligne de la partition, pas des pixels : elle est juste quels que soient l'écran, la taille de police, la notation, la transposition ou l'affichage des accords de chacun.
- **Rôles** : tout le monde peut piloter. Une pastille en bas de l'écran (sur les chansons, l'accueil et les listes) donne le rôle et le nombre de présents ; la toucher permet de changer de rôle ou de quitter la séance. Avec plusieurs pilotes, le dernier qui fait défiler l'emporte.
- **Rejoindre le pilote** : un suiveur qui n'est pas sur la chanson du pilote (autre chanson, accueil, listes) voit un bouton « Rejoindre le pilote » avec le titre de sa chanson ; il suit le pilote s'il change de chanson.
- **Pause** : un suiveur qui fait défiler lui-même met le suivi en pause ; « Reprendre le suivi » le replace à la position en cours.
- **Écran allumé** : pendant la séance, la page demande au téléphone de ne pas se mettre en veille (si le navigateur le permet ; sinon, la pastille le signale).
- **Fin** : « Terminer la séance » sur la page « Séance ». Une séance se termine aussi seule après 2 heures sans activité, au plus tard 12 heures après son ouverture, et à chaque redémarrage du serveur (déploiement compris) : elle n'existe qu'en mémoire.

Sécurité : le code d'invitation (128 bits aléatoires) est placé après `#` dans le lien, la partie d'une adresse que le navigateur n'envoie jamais au serveur : il n'apparaît dans aucun journal. La page « Rejoindre » le transmet dans une requête, puis le serveur pose un cookie de participant (`HttpOnly`, `SameSite=Strict`). Les envois d'un autre site sont refusés, les positions sont vérifiées (chanson existante, ligne dans les limites), un suiveur ne peut rien envoyer, le débit est limité, et 5 codes faux en 15 minutes bloquent l'adresse IP pendant 15 minutes. Les positions arrivent par un flux d'événements (SSE) qui reste ouvert : il doit traverser le reverse proxy sans être retenu (voir HTTPS).

## Doigtés des accords

Sur une chanson, toucher un accord (ou le survoler à la souris) ouvre une bulle avec le schéma du doigté : cordes à vide (○) et étouffées (×), numéros de doigts (1 index … 4 auriculaire), barré, case de départ (« 5 fr »), et la tablature (`x02210`). ‹ et › parcourent jusqu'à 8 doigtés ; le dernier choisi est mémorisé dans le navigateur pour cet accord. Le doigté suit la transposition et la notation affichées. Échap, ou toucher ailleurs, ferme la bulle ; rien ne s'ouvre sur `N.C.`.

Les doigtés ne sont pas saisis à la main : `static/accords.js` les calcule dans le navigateur.

- **Types d'accords** : 35, décrits par leurs intervalles (notes indispensables, notes facultatives comme la quinte) : majeur, `m`, `5`, `7`, `m7`, `maj7`, `mmaj7`, `6`, `m6`, `69`, `m69`, `sus2`, `sus4`, `7sus4`, `7sus2`, `9sus4`, `add9`, `madd9`, `add11`, `9`, `m9`, `maj9`, `11`, `m11`, `13`, `7b9`, `7#9`, `7#11`, `maj7#11`, `7b5`, `7#5`, `dim`, `dim7`, `m7b5`, `aug`, avec leurs autres écritures (`M7`, `min`, `ø`, `°`…). Écriture française : `-` veut dire diminué (`D#-`, `D#7-` pour la septième diminuée, `Bm7-5`), `+` augmenté (`D+`, `D5+`). Un type inconnu ou ambigu (`m4`, `7m`…) affiche « Doigté non disponible ».
- **Recherche** : en accordage standard, par fenêtres de 4 cases jusqu'à la 15e, les doigtés qui contiennent toutes les notes indispensables, et rien d'autre que les notes de l'accord, avec la fondamentale à la basse (ou la basse demandée, `C/E`).
- **Jouabilité** : 4 doigts au plus (le barré de l'index compte pour un), écart de 3 cases au plus entre cases appuyées, et de 2 entre deux doigts voisins ou entre l'index et l'annulaire (Gmaj7 `xx5477` écarté), pas de corde à vide sous un barré, pas de doigts croisés ni coincés (Gmaj7 `354433` écarté) ; une seule corde étouffée au milieu, et seulement si le doigt de la corde plus grave peut l'étouffer (`8x887x`).
- **Classement** : les doigtés qui étouffent 3 cordes ou plus passent après tous les autres ; un barré long à peu de doigts est favorisé (Gm7 `353333` en premier) ; puis un coût par doigté (position sur le manche, nombre de doigts, écart, cordes étouffées, cordes à vide en position haute, notes facultatives absentes…), les positions basses d'abord ; puis des doigtés répartis sur le manche, sans variantes qui ne diffèrent que d'une corde.

Pour relire la banque complète (12 notes × 35 types) ou quelques accords :

```sh
node internal/web/jstest/banque.mjs
node internal/web/jstest/banque.mjs Am F Bm7b5 D/F#
```

**Validation** : les doigtés calculés sont comparés à une base de doigtés libre, indépendante, utilisée seulement par les tests : [chords-db](https://github.com/tombatossals/chords-db) (version 0.5.1, licence MIT, © 2016 David Rubert ; texte de la licence dans `internal/web/jstest/testdata/doigtes-reference.json`). Sur 396 accords : même premier doigté pour 55 % (66 % des accords courants), premier doigté de la base dans nos 3 premiers pour 72 %, et 63 % des doigtés de la base qui respectent nos règles se retrouvent dans nos 8. Les écarts sont surtout des alternatives aussi valables (`Em7` : 020000 ou 022030) ; les doigtés de la base à basse autre que la fondamentale sont écartés par choix, et nos règles de main en écartent d'autres (maj7 barrés « en mi » comme `F#maj7` 243322, extensions de 3 cases entre index et annulaire). Les doigtés usuels (`Am` x02210, `C` x32010, `F` 133211, `Bm` x24432…) sont exigés un par un. Le rapport :

```sh
node internal/web/jstest/comparer.mjs [--details]
```

## Tests

```sh
go test ./...     # parseur, catalogue, authentification, écriture, pages, scripts de sauvegarde et de déploiement
node --test       # transposition, éditeur visuel, doigtés (JavaScript), Node 22 ou plus récent
```

## Déploiement sur Raspberry Pi

Tout se fait depuis votre ordinateur avec `deploy/deployer.sh` : il compile pour le Pi, envoie, redémarre et vérifie. Go n'est pas nécessaire sur le Pi.

### 1. Préparer l'accès SSH (une fois)

Raspberry Pi OS avec SSH activé, puis, depuis votre ordinateur :

```sh
ssh-copy-id pi@raspberrypi      # connexion par clé, sans mot de passe
```

Remplacez `pi@raspberrypi` par votre utilisateur et le nom (ou l'adresse IP) de votre Pi, ici comme dans toutes les commandes suivantes. Pour ne pas le retaper : `export DEPLOY_HOST=moi@192.168.1.20`.

### 2. Première installation

```sh
deploy/deployer.sh --installer --avec-partitions pi@raspberrypi
```

Le script demande une fois le mot de passe `sudo` du Pi, puis :

- crée `/opt/partitions` (avec `songs/` et `sauvegardes/`), appartenant à votre utilisateur ;
- installe et active le service du site et le minuteur de sauvegarde, adaptés à votre utilisateur ;
- installe une règle `sudo` (`/etc/sudoers.d/partitions`) qui autorise **uniquement** le redémarrage du service sans mot de passe : les déploiements suivants n'en demandent plus ;
- copie votre `.env` si le Pi n'en a pas (sinon le site est en lecture seule ; il contient aussi la clé OpenRouter s'il y en a une) ;
- avec `--avec-partitions`, copie votre dossier `songs/`, **seulement si celui du Pi est vide** : il refuse d'écraser des partitions existantes.

Relancer `--installer` plus tard est sans danger : il met à jour les unités systemd, sans toucher aux partitions ni au `.env`.

### 3. Mettre à jour le site

```sh
deploy/deployer.sh pi@raspberrypi
```

Le script :

1. détecte l'architecture du Pi (64 ou 32 bits) ;
2. lance les tests (`go test -short ./...`) et s'arrête s'ils échouent (`--sans-tests` pour les sauter) ;
3. compile le binaire, avec sa version (identifiant git, suivi de `-dirty` s'il y a des modifications non commitées) ;
4. l'envoie avec le script de sauvegarde, garde l'ancien binaire en `partitions.old` et redémarre le service (environ une seconde de coupure) ;
5. vérifie pendant 15 secondes que le site répond. Sinon, il **remet l'ancienne version** en ligne et affiche la fin du journal.

Les partitions, la corbeille, les sauvegardes et le `.env` du Pi ne sont jamais modifiés par le déploiement (le serveur, lui, range au démarrage les fichiers mal placés, voir « Format des partitions »).

**Revenir à une version d'avant le rangement par artiste** : les anciennes versions ne lisent que les fichiers à la racine de `songs/` et afficheraient un site vide. Remettez d'abord les fichiers à plat, puis l'ancien binaire :

```sh
cd /opt/partitions
find songs -mindepth 2 -maxdepth 2 -name '*.cho' -not -path 'songs/.*' -exec mv -n {} songs/ \;
mv partitions.old partitions && sudo systemctl restart partitions
```

Sur le Pi :

```sh
/opt/partitions/partitions version   # version en ligne
journalctl -u partitions -f          # journal (fichiers ignorés, connexions, enregistrements)
```

**Activer la création avec l'IA sur un Pi déjà installé** : ajoutez la clé au `.env` du Pi, puis redémarrez le service :

```sh
ssh pi@raspberrypi
nano /opt/partitions/.env        # ajouter la ligne OPENROUTER_API_KEY='sk-or-…'
sudo systemctl restart partitions
journalctl -u partitions -n 5    # « création par IA activée » (modèle affiché, jamais la clé)
```

Les fichiers installés sont dans `deploy/` : `partitions.service` (site), `partitions-sauvegarde.service` et `.timer` (sauvegarde), `sauvegarde.sh`.

### 4. HTTPS

Le serveur écoute uniquement en local. Pour l'exposer sur Internet, placez un reverse proxy HTTPS devant, par exemple [Caddy](https://caddyserver.com/), qui obtient le certificat automatiquement. Exemple de `Caddyfile` :

```
partitions.example.org {
    encode gzip
    reverse_proxy 127.0.0.1:8080
}
```

Le flux de la séance de défilement partagé (`/seance/flux`) est envoyé avec `Cache-Control: no-cache, no-transform` pour que le proxy ne le compresse ni ne le retienne. Caddy 2.6 le transmet tel quel (vérifié sur le Pi). Si, avec une autre version, les positions arrivent par paquets, excluez-le de la compression :

```
partitions.example.org {
    @compressible not path /seance/flux
    encode @compressible gzip
    reverse_proxy 127.0.0.1:8080
}
```

**Depuis le réseau local.** Si le routeur ne sait pas renvoyer vers le Pi les connexions faites à son propre nom de domaine depuis la maison, le site est aussi servi en HTTP simple à l'adresse IP du Pi (et à son nom `raspberrypi.local`) :

```
http://192.168.1.100, http://raspberrypi.local {
    encode gzip
    reverse_proxy 127.0.0.1:8080
}
```

Caddy indique le schéma au site (`X-Forwarded-Proto: http`) : les cookies de connexion et de séance n'y sont alors pas marqués `Secure`, sans quoi le navigateur les refuserait ; ils le restent en HTTPS. En HTTP, le mot de passe passe en clair sur le réseau local, et le navigateur n'autorise ni le maintien de l'écran allumé pendant une séance ni la copie automatique du lien d'invitation (il est sélectionné pour une copie à la main). Réservez l'adresse IP du Pi dans le routeur (bail DHCP fixe) pour qu'elle ne change pas.

### 5. Sauvegarde sur Google Drive

Chaque nuit (vers 3 h 30), `deploy/sauvegarde.sh` crée un zip daté du dossier des partitions, corbeille comprise (`partitions-AAAA-MM-JJ.zip`), le garde dans `/opt/partitions/sauvegardes` et l'envoie sur Google Drive avec [rclone](https://rclone.org/). Seuls les **7 zips les plus récents** sont conservés, sur le Pi comme sur Drive, et les anciens ne sont supprimés qu'après un envoi réussi. Si le Pi était éteint à l'heure prévue, la sauvegarde est faite à son prochain démarrage. Les fichiers ne sont pas chiffrés.

**1. Installer rclone sur le Pi**

```sh
sudo apt install rclone
```

**2. Créer votre identifiant Google** (une seule fois, gratuit). L'identifiant partagé fourni par défaut avec rclone est en cours de retrait et cesse de fonctionner en 2026 : sans identifiant propre, les envois finiraient par échouer.

1. Sur [console.cloud.google.com](https://console.cloud.google.com/), créez un projet (par exemple « partitions »).
2. *API et services → Bibliothèque* : activez **Google Drive API**.
3. *API et services → Écran de consentement OAuth* : type **Externe**, nom de l'application, votre adresse ; ajoutez votre compte dans **Utilisateurs test** ; puis **Publier l'application** (sinon le jeton expire au bout de 7 jours).
4. *API et services → Identifiants → Créer des identifiants → ID client OAuth* : type **Application de bureau**. Notez l'**ID client** et le **code secret**.

**3. Relier rclone à votre Google Drive** (une seule fois, en tant que `pi`) :

```sh
rclone config
#  n) New remote   → nom : gdrive
#  Storage         → drive (Google Drive)
#  client_id / client_secret → ceux de l'étape 2
#  scope           → 3 (drive.file : rclone ne voit que les fichiers qu'il crée)
#  Use web browser to automatically authenticate? → n (le Pi n'a pas de navigateur)
```

rclone affiche alors une commande `rclone authorize "drive" "…"`. Lancez-la sur votre ordinateur, où rclone doit aussi être installé : un navigateur s'ouvre pour vous connecter à Google. Recopiez ensuite le jeton affiché dans le terminal du Pi, puis répondez `n` à « Configure this as a Shared Drive » et `y` pour enregistrer. Le jeton reste dans `~/.config/rclone/rclone.conf` sur le Pi, jamais dans le dépôt.

Vérifiez l'accès : `rclone about gdrive:` (aucun avertissement sur un « shared client_id » ne doit s'afficher).

**4. Activer le minuteur**

Le script et le minuteur sont installés par `deploy/deployer.sh --installer` (voir plus haut). Vérifiez qu'il est actif : `systemctl list-timers partitions-sauvegarde`.

Le dossier Drive par défaut est `Partitions/sauvegardes`. Pour en changer, ou pour garder un autre nombre de zips, décommentez les lignes `Environment=REMOTE=…` et `Environment=KEEP=…` de `deploy/partitions-sauvegarde.service`, puis relancez `deploy/deployer.sh --installer`.

**5. Tester et surveiller**

```sh
sudo systemctl start partitions-sauvegarde     # sauvegarde immédiate
journalctl -u partitions-sauvegarde -n 20       # résultat (envoyé, supprimés, erreurs)
systemctl list-timers partitions-sauvegarde     # prochaine exécution
rclone lsf gdrive:Partitions/sauvegardes        # zips présents sur Drive
```

Si l'envoi échoue (réseau, jeton expiré ou révoqué), l'erreur apparaît dans le journal et les zips restent sur le Pi. Pour un jeton expiré, relancez `rclone config reconnect gdrive:`.

**Restaurer**

```sh
rclone copy gdrive:Partitions/sauvegardes/partitions-2026-12-04.zip /tmp/   # ou un zip de /opt/partitions/sauvegardes
unzip /tmp/partitions-2026-12-04.zip -d /tmp/restauration
cp -a /tmp/restauration/. /opt/partitions/songs/    # le site se met à jour tout seul
```

Pour ne récupérer qu'une chanson, copiez seulement son fichier `.cho`. Le zip se crée aussi à la main : `partitions sauvegarde -songs songs -out partitions.zip`.

## Organisation du code

```
cmd/partitions/      point d'entrée (options, démarrage, arrêt propre)
internal/chordpro/   parseur ChordPro et modèle de chanson
internal/catalog/    chargement du dossier, tri, regroupements artiste/style
internal/auth/       mot de passe, sessions, limitation des tentatives
internal/store/      écriture atomique, conflits, création, rangement par artiste, corbeille
internal/ia/         création par IA : agent OpenRouter, lecture protégée des pages web, tâches en arrière-plan ; retouche d'une chanson dans l'éditeur
internal/seance/     séance de défilement partagé : participants, relais des positions, limites, expiration
internal/envfile/    lecture de la configuration (.env et variables d'environnement)
internal/web/        routes, templates/ et static/ (embarqués dans le binaire)
internal/web/jstest/ tests JavaScript (transposition, éditeur, séance, doigtés) et outils de la banque d'accords
deploy/              déploiement et sauvegarde : scripts, unités systemd, tests
songs/               partitions (hors du dépôt)
```
