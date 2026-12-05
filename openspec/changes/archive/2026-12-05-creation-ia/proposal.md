# Proposal

## Why

Ajouter une chanson demande aujourd'hui de tout recopier à la main en ChordPro : les paroles, chaque accord à sa place, les métadonnées. Or la chanson existe souvent déjà ailleurs : sur une partition papier (avec le solfège, les accords et les paroles), dans un PDF, ou sur une page web de partition.

Un agent d'IA peut lire ces sources, en produire une partition ChordPro propre et compléter ce qui manque : les accords des couplets non annotés, l'artiste, la tonalité, le style. Il ne reste alors qu'à relire le résultat dans l'éditeur visuel.

## What Changes

- Une nouvelle page d'administration, **« Créer avec l'IA »** (`/ia`), est accessible depuis le menu de l'administrateur. Elle est utilisable sur téléphone comme sur ordinateur.
- **Sources acceptées**, combinables dans une même demande :
  - des **photos**, prises directement depuis la page avec l'appareil photo du téléphone, une ou plusieurs pages, dans l'ordre choisi ;
  - des **fichiers** : images, PDF, texte ou `.cho` ;
  - un **lien** vers une page web, par exemple une page de partition en ligne ;
  - du **texte collé** ;
  - une **consigne libre** (« mets un capo 2 », « le refrain n'est écrit qu'une fois »…).
- **Un agent** analyse les sources et produit une partition ChordPro :
  - il lit les accords et les paroles ;
  - il reconnaît couplets, refrains et ponts ;
  - il **complète les accords** des couplets qui n'en ont pas, à partir du premier couplet ;
  - il peut **lire des pages web** et **faire des recherches sur internet** pour compléter les métadonnées (artiste, tonalité, style, capo).
- **Solfège** : par défaut, l'agent garde seulement les accords et les paroles écrits sur la partition. Une case « Déduire les accords de la mélodie » lui demande d'harmoniser la mélodie quand des accords manquent.
- La génération prend du temps (jusqu'à quelques minutes). La page affiche donc les **étapes en cours** (lecture des photos, lecture de la page, recherche…), et on peut annuler.
- **Résultat** : la partition s'ouvre dans l'**éditeur visuel**, comme une nouvelle chanson non enregistrée. Les remarques de l'agent sont affichées au-dessus : ce qu'il a déduit, ses incertitudes et les sources consultées. L'administrateur relit, corrige, puis enregistre par le chemin habituel.
- **Configuration** :
  - la clé `OPENROUTER_API_KEY` est lue dans le `.env`, comme le mot de passe, et n'est jamais envoyée au navigateur ;
  - le modèle est `deepseek/deepseek-v4.1-flash` par défaut (lit les images, appelle des outils, très bon marché) et peut être changé par `OPENROUTER_MODEL` ;
  - sans clé, la page et son lien sont absents.
- Le nom de dossier d'artiste `ia` devient réservé, pour ne pas masquer la nouvelle page.

## Capabilities

### New Capabilities
- `creation-ia` : la création d'une partition par un agent d'IA. Elle couvre les sources acceptées (photos prises sur la page, fichiers, lien, texte, consigne), la production d'un ChordPro valide, la complétion des accords et des métadonnées, la lecture de pages et la recherche sur internet, le suivi et l'annulation, l'ouverture du résultat dans l'éditeur, la configuration et les protections (clé, limites, pages web autorisées).

### Modified Capabilities
- `format-partition` : l'exigence « Dossier d'artiste » ajoute `ia` aux noms réservés.

## Impact

- **Code Go** :
  - nouveau paquet `internal/ia` : client OpenRouter, boucle de l'agent et outils, lecture de pages web, tâches en cours ;
  - dans `internal/web` : routes `/ia`, ouverture de `/nouvelle` pré-remplie par le résultat, lien dans le menu ;
  - `cmd/partitions` : lecture de la clé et du modèle ;
  - `catalog.ArtistDir` : nom réservé `ia`.
- **Interface** : nouveau gabarit `ia.html` et module `static/ia.js` (photos, réduction des images dans le navigateur, suivi), plus des styles. L'éditeur visuel affiche les remarques de l'agent.
- **Une nouvelle dépendance Go** : `golang.org/x/net/html`, pour lire les pages web. Elle vient du même projet que `golang.org/x/crypto`, déjà utilisé. Le reste (HTTP, JSON) vient de la bibliothèque standard.
- **Services externes** : les sources (photos comprises) sont envoyées à OpenRouter et au fournisseur du modèle. Chaque génération est payante : moins d'un centime avec le modèle par défaut, plus quelques centimes par recherche sur internet. La clé actuelle a un plafond de 50 $.
- **Déploiement** : la clé doit être ajoutée au `.env` du Pi, que le script de déploiement ne modifie pas.
- **Contenu** : les paroles importées d'un site ou d'une partition restent soumises au droit d'auteur, et le site est public. C'est à l'administrateur de juger de ce qu'il publie.
