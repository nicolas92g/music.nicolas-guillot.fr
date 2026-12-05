# Design

## Context

- Le serveur est un binaire Go unique sur un Raspberry Pi, derrière Caddy. Ses délais sont courts : `ReadTimeout` de 15 s et `WriteTimeout` de 30 s (`cmd/partitions/main.go`). Une génération par IA dure de 20 s à quelques minutes, et l'envoi de plusieurs photos depuis un téléphone peut dépasser 15 s.
- La politique de sécurité du site est `default-src 'self'` : modules JavaScript du site seulement, pas de script en ligne, pas de CDN.
- L'administration passe par la session (`s.admin`), le jeton anti-falsification et `s.editing` (404 sans mot de passe configuré).
- Le `.env` est déjà lu pour le mot de passe (`loadPassword`). Il contient maintenant aussi `OPENROUTER_API_KEY`.
- La création manuelle passe par `/nouvelle`, avec l'éditeur visuel (`editor/ui.js`). Celui-ci applique les synchronisations à l'ouverture : avec `{meta: synchro couplets}`, il place les accords des couplets par syllabe, grâce à un algorithme testé.
- La validation fait autorité côté serveur : `chordpro.Check` exige un titre et des accords valides en notation américaine.
- OpenRouter expose une API compatible OpenAI (`/api/v1/chat/completions`) avec les outils (`tools`), les images (`image_url` en `data:`), les fichiers (`file`, avec l'extension `file-parser` pour les PDF) et l'extension de recherche web (`web`). Le modèle par défaut, `deepseek/deepseek-v4.1-flash`, accepte le texte, les images et les outils, mais pas les fichiers bruts.
- Sur les sites de partitions courants, les accords sont des balises vides dans les lignes de paroles : `<span class="chords" data-chords="Gm"></span>`. Une extraction de texte naïve les perdrait.

Vérifié sur l'API réelle avant l'implémentation (tâche 1.1), avec le modèle par défaut :
- une image en `data:` et l'appel de l'outil `rendre_partition` fonctionnent : « Rém » devient bien « Dm » ; environ 0,04 centime ;
- `usage.cost` est bien renvoyé ;
- l'extension `web` renvoie un texte avec ses sources dans `message.annotations` (`url_citation`) ; environ 0,8 centime par recherche ;
- le PDF passe par `file-parser` avec `mistral-ocr` (environ 0,2 centime) ; le texte est lu, mais les colonnes ne sont pas gardées : un accord écrit au-dessus d'une syllabe perd sa position exacte.

## Goals / Non-Goals

**Goals:**
- Une génération longue ne doit dépendre d'aucune requête HTTP longue : les tâches tournent en arrière-plan et la page les suit.
- Un agent simple et fiable, même avec un modèle bon marché. Le serveur fait lui-même tout ce qui est déterministe : lecture du lien donné, validation, complétion des couplets par l'algorithme de l'éditeur.
- Le coût de chaque génération est visible.
- Le module est testable sans réseau, avec un faux service OpenRouter.

**Non-Goals:**
- Plusieurs agents, ou des réglages de l'agent depuis le site : il est fixe.
- Garder un historique des générations au-delà d'une heure, ou après un redémarrage.
- La lecture du solfège sous forme de notes : seuls les accords (écrits ou déduits) et les paroles sont produits.
- L'audio ou la vidéo comme sources.

## Decisions

### 1. Tâches en arrière-plan, suivies par la page
- `POST /ia` vérifie la demande, crée une **tâche** en mémoire et répond aussitôt avec son identifiant (aléatoire, 128 bits).
- La tâche tourne dans une goroutine, avec un `context` annulable et une durée maximale de 4 minutes. Elle publie ses **étapes** (« Lecture de la page exemple.org », « Recherche : Lettre à France Polnareff tonalité »…), puis son résultat ou son erreur.
- `GET /ia/{id}` donne l'état : en HTML (page de suivi qui se rafraîchit seule) ou en JSON (`Accept: application/json`, pour le script).
- `POST /ia/{id}/annuler` annule la tâche.
- Une tâche appartient à la session qui l'a créée : une autre session reçoit 404. Elle expire une heure après sa fin.
- Au plus 2 tâches tournent en même temps ; au-delà, la réponse est 429 « Une génération est déjà en cours ».
- La page `/ia` liste les tâches récentes de la session, en cours ou terminées, pour les retrouver après avoir quitté la page.
- Pour l'envoi des photos, seule la route `POST /ia` repousse son délai de lecture à 2 minutes (`http.ResponseController.SetReadDeadline`), et son délai d'écriture d'autant (le `WriteTimeout` de 30 s court dès la fin des en-têtes : sans cela, la réponse à un envoi lent serait coupée). Les délais globaux du serveur ne changent pas.

Alternative écartée : une requête longue avec une réponse en flux (SSE). Elle est fragile derrière Caddy et sur un téléphone mis en veille, et elle se heurte au `WriteTimeout`.

### 2. Page `/ia` et photos (`static/ia.js`)
- **Formulaire** :
  - un bouton « Prendre une photo » (`<input type="file" accept="image/*" capture="environment">`) ;
  - un bouton « Ajouter des fichiers » (`multiple`, `accept` images, PDF, `.txt`, `.cho`) ;
  - un champ lien, un texte collé, une consigne ;
  - la case « Déduire les accords de la mélodie ».
- **Liste des pièces** : chaque photo ou fichier ajouté a une vignette, ▲▼ pour réordonner et ✕ pour retirer. Le bouton photo peut être réutilisé autant de fois qu'il y a de pages.
- **Vignettes** : affichées depuis des URL `blob:` créées par la page ; la politique de sécurité ajoute `img-src 'self' blob:` (aucune source externe).
- **Réduction dans le navigateur** : chaque image est redimensionnée à 2000 px au plus sur le grand côté et réencodée en JPEG à 85 % (`createImageBitmap` et `canvas`). Cela allège l'envoi depuis le téléphone, limite le coût en jetons et soulage le Pi. L'orientation EXIF est respectée par `createImageBitmap`. Les photos HEIC sont converties par le navigateur ; si une image est illisible, la pièce est signalée.
- **Envoi** : le script construit un `FormData` dans l'ordre affiché et l'envoie par `fetch`, puis interroge `GET /ia/{id}` toutes les 1,5 s. Les étapes s'affichent sous le bouton, et un bouton « Annuler » est disponible. **Le formulaire n'est pas vidé** : en cas d'erreur, il suffit de relancer. À la fin, le script ouvre `/nouvelle?ia={id}`.
- **Sans JavaScript** : le formulaire est envoyé normalement, sans réduction des images, dans la limite de taille. La réponse redirige vers la page de suivi `/ia/{id}`, qui se rafraîchit par `<meta http-equiv="refresh">` (autorisé par la politique de sécurité) et donne un lien vers l'éditeur à la fin.
- **Limites** : 12 pièces au plus, 25 Mio par demande, 20 000 caractères de texte collé.
- **Mise en page** : téléphone d'abord, grands boutons, vignettes en grille qui se replie. Le lien « Créer avec l'IA » est ajouté au menu de l'administrateur, donc au menu burger sur téléphone.

### 3. L'agent (`internal/ia`)
- **Client OpenRouter** :
  - requêtes `chat/completions` avec `tools`, `usage: {include: true}` (coût en dollars dans la réponse) et un délai de 150 s par appel ;
  - paramètre `reasoning` : réflexion `low` quand la demande contient une photo ou un PDF, désactivée sinon (lien, texte) et pour les recherches ; `OPENROUTER_REASONING` (`off`, `low`, `medium`, `high`) l'impose à toutes les demandes. Constaté lors des essais réels : sans réflexion, la transcription d'une photo invente ou duplique des lignes ; avec réflexion, une page web longue prend jusqu'à 2 min 30 (44 000 jetons) contre 10 à 15 s sans, pour un résultat équivalent ;
  - en-têtes `HTTP-Referer` et `X-Title` génériques (« Partitions ») ;
  - l'adresse de base est configurable, pour les tests.
- **Premier message**, construit par le serveur :
  - les consignes système (en français) : sous-ensemble ChordPro accepté par le site, notation américaine, sections, rappels `{chorus}`, complétion des couplets, métadonnées, honnêteté sur les incertitudes, option mélodie ;
  - les sources de l'utilisateur, dans l'ordre affiché : images en `image_url` (`data:image/jpeg;base64,…`), PDF en `file` avec l'extension `file-parser` (moteur `mistral-ocr`, qui lit aussi les PDF scannés), textes en clair ;
  - si un lien est donné, **le serveur lit la page lui-même** avant d'appeler le modèle et joint le texte extrait. Une étape de moins pour l'agent, et un résultat qui ne dépend pas de sa décision d'utiliser l'outil.
- **Outils** proposés à l'agent :
  - `lire_page(url)` : lecture d'une page web, avec les protections de la section 4 ;
  - `rechercher(requete)` : recherche sur internet. C'est un appel séparé au même modèle avec l'extension `web` d'OpenRouter (5 résultats au plus). Il renvoie un résumé et les adresses des sources. Les adresses citées alimentent les remarques ;
  - `rendre_partition(chordpro, remarques[])` : la réponse finale.
- **Boucle** : au plus 10 tours. À chaque `rendre_partition`, le serveur valide avec `chordpro.Check`. S'il y a des problèmes, ils reviennent à l'agent comme résultat de l'outil (« Accord invalide ligne 12 : Rém → utilisez la notation américaine »), 2 corrections au plus. Si le modèle répond en texte sans appeler l'outil, un bloc de code ChordPro dans sa réponse est accepté de la même façon.
- **Échec de validation persistant** : la tâche se termine en erreur, mais le texte obtenu est proposé (« Ouvrir quand même dans l'éditeur ») pour une correction à la main.
- **Coût** : la somme des `usage.cost` de tous les appels, recherches comprises, est affichée avec le résultat (« Coût : 0,3 centime »).
- **Erreurs d'OpenRouter** traduites en messages : 401 « clé refusée », 402 « crédit OpenRouter épuisé », 429 « trop de demandes, réessayez dans un instant », 5xx et délai dépassé « service d'IA indisponible ».

Alternative écartée : un format de réponse JSON imposé (`response_format`) sans outils. Le support varie d'un modèle à l'autre, et on perd la lecture de pages et la recherche. Les outils sont acceptés par tous les modèles visés.

### 4. Lecture des pages web
- **Extraction** avec `golang.org/x/net/html` :
  - les éléments sans contenu utile sont ignorés (`script`, `style`, `noscript`, `svg`, `nav`, `header`, `footer`, `form`, `iframe`) ;
  - les blocs (`div`, `p`, `li`, `tr`, `h1`…`h6`, `br`, `pre`) deviennent des sauts de ligne ;
  - un élément portant `data-chord`, `data-chords` ou `data-display-chords` devient `[Accord]`, à sa place dans la ligne ;
  - les espaces insécables sont gardés, ainsi que les alignements dans `pre` ;
  - le titre de la page et sa description (`meta`) sont placés en tête ;
  - le texte est limité à 60 000 caractères.
- **Protections** :
  - `http` et `https` seulement, 5 redirections au plus, 2 Mio et 15 s au plus ;
  - le client HTTP utilise un `net.Dialer` dont la fonction `Control` refuse les adresses IP de bouclage, privées, de lien local, non spécifiées et de multidiffusion. Le contrôle porte sur l'adresse réellement contactée : il couvre aussi les redirections et les noms DNS qui pointent vers le réseau local ;
  - l'agent ne peut pas forcer un en-tête ni une méthode : `GET` seulement.

### 5. Complétion des couplets
- Les consignes demandent à l'agent d'écrire les accords de tous les couplets.
- **Filet déterministe** : après validation, le serveur analyse la partition (`chordpro.Parse`). Si au moins un couplet n'a aucun accord alors que le premier en a, et que la partition n'a pas déjà la marque, le serveur ajoute `{meta: synchro couplets}` et une remarque (« Accords des couplets 2 et 3 reportés depuis le couplet 1 »). À l'ouverture, l'éditeur visuel place alors ces accords syllabe par syllabe, avec l'algorithme testé ; les lignes douteuses sont signalées. L'administrateur peut décocher l'option après relecture : les accords restent.

Alternative écartée : porter le découpage en syllabes en Go. Ce serait un second algorithme à maintenir et à garder identique à celui de l'éditeur.

### 6. Résultat dans l'éditeur
- `GET /nouvelle?ia={id}` (administrateur, tâche de sa session, terminée) affiche l'éditeur de création, pré-rempli avec la partition. Un encadré au-dessus présente les remarques de l'agent, les sources consultées (liens) et le coût.
- La page porte `data-unsaved` : l'éditeur considère le contenu comme non enregistré et protège la sortie de la page (`beforeunload`), puisque rien n'existe encore sur le disque.
- L'enregistrement passe par `POST /nouvelle`, sans changement.

### 7. Configuration
- `OPENROUTER_API_KEY` et `OPENROUTER_MODEL` sont lus dans la variable d'environnement, sinon dans le fichier `-password-file` (le `.env`). La lecture du `.env` est généralisée à plusieurs clés.
- Le modèle par défaut est `deepseek/deepseek-v4.1-flash`, et le journal indique au démarrage le modèle utilisé (jamais la clé).
- Le journal ne contient ni la clé, ni le contenu des sources, ni la partition. Il note le début et la fin de chaque tâche, sa durée, son coût et le nombre de pièces.
- `catalog.ArtistDir` réserve le nom `ia`. Les routes `/ia/{id}` et `/ia/{id}/annuler` sont déclarées sur le routeur principal, plus précis que celui des chansons.

## Risks / Trade-offs

- **[Le modèle bon marché lit mal une photo de partition]** (écriture serrée, solfège dense, photo de biais) → Les remarques signalent les incertitudes, et le résultat est toujours relu dans l'éditeur. `OPENROUTER_MODEL` permet d'essayer un modèle plus fort. La qualité est vérifiée par un test réel sur des photos avant l'archivage.
- **[Le modèle n'appelle pas les outils comme prévu]** → Le lien donné est lu par le serveur avant l'appel. Une réponse en texte avec un bloc ChordPro est acceptée. La validation et la complétion des couplets sont faites par le serveur.
- **[Coût qui dérive]** (boucle d'outils, recherches répétées) → 10 tours au plus, 3 recherches au plus par génération, coût affiché, et plafond de la clé chez OpenRouter (50 $).
- **[Lecture de pages détournée vers le réseau local]** (SSRF) → Le contrôle porte sur l'adresse IP réellement contactée (section 4), et les tests couvrent les adresses locales, les redirections et les noms DNS locaux.
- **[Photos personnelles envoyées à un tiers]** → La page l'indique sous le bouton d'envoi. Rien n'est conservé sur le Pi au-delà d'une heure, en mémoire seulement.
- **[Mémoire du Pi]** (12 photos de 2 Mio, deux tâches) → Au plus environ 50 Mio en mémoire. Les pièces sont libérées dès la fin de la tâche ; seul le résultat est gardé une heure.
- **[Redémarrage du serveur pendant une génération]** → La tâche est perdue, et la page affiche « génération introuvable, relancez-la ». Le formulaire, encore rempli côté navigateur, permet de relancer.
- **[Mise en page des sites]** Un autre site pourrait marquer les accords autrement. → L'extraction générique garde le texte et les attributs d'accords courants, et l'agent sait aussi lire des accords placés au-dessus des paroles. L'ajout d'autres attributs se fait en une ligne.

## Migration Plan

1. Déployer le binaire avec `deploy/deployer.sh`. Sans clé dans le `.env` du Pi, la fonction reste invisible, sans autre effet.
2. Ajouter `OPENROUTER_API_KEY=…` au `/opt/partitions/.env` du Pi, avec l'accord de l'administrateur, puis redémarrer le service.
3. Retour arrière : le binaire précédent (`partitions.old`) ignore la clé. Aucune donnée n'est modifiée.
