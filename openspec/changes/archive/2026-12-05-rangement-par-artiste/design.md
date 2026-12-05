# Design

## Context

- Le catalogue (`internal/catalog`) lit les `.cho` de la racine de `songs/` avec `os.ReadDir`. L'identifiant d'une chanson est son nom de fichier.
- Le magasin (`internal/store`) écrit les fichiers et gère la corbeille. Il valide les identifiants pour refuser `/`, `\` et les noms cachés.
- La surveillance passe par inotify, qui ne suit qu'un seul dossier et n'est pas récursif. Elle n'a qu'un rôle : déclencher `Sync`, qui relit tout le dossier. Si inotify est indisponible, une vérification périodique prend le relais.
- Les routes sont déclarées avec le `ServeMux` de Go 1.22. Un motif `GET /{artiste}/{titre}` entre en conflit avec `GET /static/` : le routeur refuse de démarrer, c'est vérifié.
- `catalog.Slug` produit déjà les adresses des pages d'artiste (`/artiste/<slug>`). Le slug spécial `_inconnu` désigne « Artiste inconnu ».

## Goals / Non-Goals

**Goals :**
- `songs/<dossier-artiste>/<nom>.cho` devient la seule organisation exposée. Les fichiers mal placés sont rangés automatiquement, sans perte et sans changer leur contenu.
- Les anciennes URL restent utilisables grâce à la redirection.

**Non-Goals :**
- Renommer le fichier quand le titre change (exigence « Identifiant stable » conservée).
- Plus d'un niveau de sous-dossiers, ou des dossiers par style.
- Prendre en charge plusieurs artistes par chanson : la directive `artist` reste unique.

## Decisions

### Identifiant `dossier/nom`
`Song.ID` devient `"<dossier>/<nom>"`, par exemple `guillaume-de-machaut/amours-me-fait-desirer`. L'URL est simplement `"/" + ID`, et les templates remplacent `/chanson/{{.ID}}` par `/{{.ID}}`.

Une alternative aurait été de garder l'ID = nom et de recalculer le dossier à chaque fois. Elle a été écartée : deux artistes peuvent avoir une chanson de même nom, et l'identifiant doit rester unique.

Le magasin valide un identifiant qui a exactement deux segments, chacun non vide, ne commençant pas par `.` et sans `\` ni NUL. Le chemin est alors `filepath.Join(dir, dossier, nom+".cho")`.

### Nom de dossier : `catalog.ArtistDir(artiste)`
- Le nom vient de `Slug(artiste)`, ou `_inconnu` si l'artiste est vide.
- Il reçoit `-2` s'il vaut `artiste`, `style`, `chanson` ou `static`.

Le même slug que celui des pages d'artiste garantit que toutes les variantes d'écriture d'un artiste (casse, accents) qui sont fusionnées dans la navigation partagent aussi le même dossier.

### Routage : un second `ServeMux` pour les chansons
Le routeur principal garde ses routes fixes : `/static/`, `/artiste/{slug}`, `/style/{slug}`, `/connexion`, `/nouvelle`… Sa route de repli `/` délègue à un second `ServeMux`, qui porte :
- `GET /{artiste}/{titre}`
- `GET|POST /{artiste}/{titre}/modifier`
- `GET|POST /{artiste}/{titre}/supprimer`
- `POST /{artiste}/{titre}/favori`
- `/`, qui renvoie la page 404.

Les handlers lisent `id = artiste + "/" + titre`. Le premier segment, réservé ou non, est ainsi tranché par les routes fixes, d'où les noms de dossier réservés.

Une alternative aurait été d'analyser le chemin à la main dans le handler de repli. Elle a été écartée : elle est plus fragile et perd le filtrage par méthode du routeur.

`GET /chanson/{id}` reste une route du routeur principal. Elle cherche les chansons dont le nom de fichier vaut `id` et répond 301 s'il y en a exactement une, 404 sinon.

### Rangement : `store.Tidy()`
`Tidy` parcourt la racine et chaque sous-dossier visible. Pour chaque `.cho`, il lit l'artiste avec `chordpro.Parse`, puis compare le dossier courant à `ArtistDir(artiste)`.

Un fichier mal placé est déplacé avec `os.Link` vers un nom libre (`nom`, puis `nom-2`…), suivi de `os.Remove` de l'original. C'est le même procédé que `Create` : l'opération est atomique et n'écrase jamais rien. Après les déplacements, les sous-dossiers devenus vides sont supprimés avec `os.Remove`, qui échoue sans dommage s'ils ne le sont pas.

Un fichier illisible ou sans titre reste en place. `Tidy` renvoie la liste des fichiers déplacés et des fichiers ignorés, et l'appelant les journalise. `Tidy` prend le verrou du magasin et ne peut donc pas s'exécuter pendant un enregistrement.

Branchements :
- **Démarrage** : `main` appelle `store.Tidy()` avant `catalog.Load`.
- **À chaud** : le catalogue reçoit une fonction optionnelle `BeforeSync` qui reçoit `store.Tidy`. Le catalogue ne peut pas importer le magasin, puisque le magasin importe déjà le catalogue. `Sync` l'appelle en premier. Les déplacements génèrent des événements inotify, donc une seconde synchronisation, qui ne trouve plus rien à déplacer.

### Enregistrement avec changement d'artiste
`Store.Save` renvoie désormais le nouvel identifiant. Après le remplacement atomique en place, si `ArtistDir(artiste du texte)` diffère du dossier courant, le fichier est déplacé comme dans `Tidy`.

Le handler retire l'ancien identifiant du catalogue, ajoute le nouveau et redirige vers `/` + nouvel ID. Si le déplacement échoue, le fichier reste enregistré à l'ancien endroit : il n'y a pas de perte, l'erreur est journalisée et le prochain `Tidy` réessaiera.

`Create(titre, texte)` crée le fichier dans `ArtistDir(artiste)`, en créant le dossier au besoin.

### Catalogue : parcours à deux niveaux
`Sync` lit la racine, puis chaque sous-dossier non caché. Seuls les `.cho` des sous-dossiers deviennent des chansons. Les fichiers restés à la racine, parce qu'invalides, ne sont pas exposés. La carte `files` est indexée par identifiant `dossier/nom`, et le reste de la logique (relecture des fichiers modifiés seulement) ne change pas.

### inotify : une surveillance par sous-dossier
- Le dossier racine est surveillé avec le masque actuel.
- Après chaque `Sync`, la surveillance s'étend à chaque sous-dossier visible. `InotifyAddWatch` sur un dossier déjà suivi renvoie le même descripteur : l'appel est idempotent.
- Seuls `DELETE_SELF`, `MOVE_SELF` et `IGNORED` reçus sur le descripteur de la racine déclenchent le repli. Ceux d'un sous-dossier supprimé sont ignorés.
- Un fichier écrit dans un sous-dossier tout juste créé, avant que sa surveillance soit posée, est quand même vu. La création du dossier génère un événement sur la racine, donc un `Sync` après 200 ms, et `Sync` relit tous les sous-dossiers.

### Corbeille par artiste
`Trash` déplace vers `.corbeille/<dossier>/<nom>-<AAAAMMJJ-HHMMSS>.cho`. Un fichier remis à la racine de `songs/` est rangé par `Tidy` dans le dossier de son artiste, et garde l'horodatage dans son nom, comme aujourd'hui.

## Risks / Trade-offs

- **[Le rangement déplace un fichier ouvert dans un éditeur externe]** Si l'artiste est modifié à la main, l'éditeur peut recréer le fichier à l'ancien endroit à la sauvegarde suivante. → Ce comportement est demandé et décrit dans les specs. `Tidy` gère un doublon par un suffixe `-2`, il n'y a donc aucune perte.
- **[Migration massive au premier démarrage]** 142 fichiers sont déplacés d'un coup sur le Pi. → Il n'y a que des liens et des suppressions de noms, et le contenu n'est jamais réécrit. Une sauvegarde nocturne existe et le zip contient les deux formes. Avant de déployer, faire une sauvegarde manuelle (`partitions sauvegarde`).
- **[Retour arrière du déploiement]** L'ancienne version, remise par le rollback de `deployer.sh`, ne lit que la racine et verrait un site vide. → Pour revenir en arrière, remettre les fichiers à plat (`find songs -mindepth 2 -name '*.cho' -exec mv -n {} songs/ \;`), ce qui sera documenté dans le README. Le contrôle de santé du déploiement ne teste que `/` : un retour arrière automatique n'arrive qu'en cas de vrai plantage.
- **[Liens enregistrés ambigus]** `/chanson/x` répond 404 quand deux artistes ont un `x`. → C'est rare : aujourd'hui, un seul artiste a 141 chansons sur 142.
- **[Titre et artiste sur des réservés]** Un artiste nommé « Static » obtient le dossier `static-2`. C'est acceptable.

## Migration Plan

1. En local : au démarrage de la nouvelle version, `songs/` est rangé automatiquement. Vérifier le site.
2. Sur le Pi : faire une sauvegarde manuelle, puis lancer `deploy/deployer.sh nicolas@nicolas-guillot.fr`. Le redémarrage range `/opt/partitions/songs`.
3. Retour arrière : remettre les fichiers à plat (voir Risks), puis réinstaller `partitions.old`.
