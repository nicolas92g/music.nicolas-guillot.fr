# Partitions

Petit site web pour consulter des partitions de guitare (paroles + accords). Il est conçu pour tourner sur un Raspberry Pi 3 : un seul binaire Go, sans base de données ni dépendance d'exécution.

- Accords affichés au-dessus des paroles, y compris sur téléphone
- Transposition par demi-tons dans le navigateur, avec le capo affiché à titre informatif
- Accords affichés au choix en notation française (Do, Ré, Mi…) ou américaine (C, D, E…)
- Navigation par artiste et par style
- Création, modification et suppression des partitions depuis le site, réservées à l'administrateur

## Format des partitions

Chaque chanson est un fichier texte [ChordPro](https://www.chordpro.org/) d'extension `.cho`, placé dans le dossier `songs/`. Le nom du fichier donne l'URL : `songs/le-vent-du-nord.cho` est servi à `/chanson/le-vent-du-nord`.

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

- **Validation** : une chanson sans titre, avec un accord ou une tonalité invalide (notation américaine obligatoire dans les fichiers) n'est pas enregistrée.
- **Conflits** : si le fichier a changé depuis l'ouverture de l'éditeur, l'enregistrement est refusé ; on peut recharger ou forcer.
- **Identifiant** : il est dérivé du titre à la création (`Été indien` → `ete-indien`) puis ne change plus.
- **Corbeille** : une chanson supprimée est déplacée dans `songs/.corbeille/`, sous un nom horodaté. Pour la restaurer, replacez le fichier dans `songs/` (sans l'horodatage si vous voulez retrouver la même adresse) : elle réapparaît aussitôt.
- **Sécurité** : 5 échecs de connexion en 15 minutes bloquent l'adresse IP pendant 15 minutes. Derrière Caddy, l'adresse du client est lue dans `X-Forwarded-For`, que Caddy renseigne par défaut.

## Tests

```sh
go test ./...     # parseur, catalogue, authentification, écriture, pages
node --test       # transposition (JavaScript), Node 22 ou plus récent
```

## Déploiement sur Raspberry Pi

### 1. Compiler pour le Pi

Depuis votre ordinateur, choisissez la commande selon l'OS du Pi (`uname -m` sur le Pi affiche `aarch64` pour un OS 64 bits, `armv7l` pour un OS 32 bits) :

```sh
GOOS=linux GOARCH=arm64 go build -o partitions ./cmd/partitions          # OS 64 bits
GOOS=linux GOARCH=arm GOARM=7 go build -o partitions ./cmd/partitions    # OS 32 bits
```

Les templates, le CSS et le JavaScript sont inclus dans le binaire.

### 2. Copier sur le Pi

```sh
ssh pi@raspberrypi 'sudo mkdir -p /opt/partitions && sudo chown pi: /opt/partitions'
scp -r partitions songs pi@raspberrypi:/opt/partitions/
```

Pour activer l'édition, copiez votre `.env` à côté du binaire (le service est lancé depuis `/opt/partitions`), lisible par vous seul :

```sh
scp .env pi@raspberrypi:/opt/partitions/.env
ssh pi@raspberrypi chmod 600 /opt/partitions/.env
```

### 3. Service systemd

`/etc/systemd/system/partitions.service` :

```ini
[Unit]
Description=Site de partitions
After=network.target

[Service]
User=pi
WorkingDirectory=/opt/partitions
ExecStart=/opt/partitions/partitions -addr 127.0.0.1:8080 -songs /opt/partitions/songs
Restart=on-failure
NoNewPrivileges=true
ProtectSystem=strict
ReadOnlyPaths=/opt/partitions
# L'édition en ligne écrit dans le dossier des partitions (et sa corbeille).
ReadWritePaths=/opt/partitions/songs

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now partitions
sudo systemctl restart partitions    # après une mise à jour du binaire
journalctl -u partitions -f          # journal (fichiers ignorés, connexions, enregistrements)
```

### 4. HTTPS

Le serveur écoute uniquement en local. Pour l'exposer sur Internet, placez un reverse proxy HTTPS devant, par exemple [Caddy](https://caddyserver.com/), qui obtient le certificat automatiquement. Exemple de `Caddyfile` :

```
partitions.example.org {
    encode gzip
    reverse_proxy 127.0.0.1:8080
}
```

## Organisation du code

```
cmd/partitions/      point d'entrée (options, démarrage, arrêt propre)
internal/chordpro/   parseur ChordPro et modèle de chanson
internal/catalog/    chargement du dossier, tri, regroupements artiste/style
internal/auth/       mot de passe, sessions, limitation des tentatives
internal/store/      écriture atomique, conflits, création, corbeille
internal/web/        routes, templates/ et static/ (embarqués dans le binaire)
internal/web/jstest/ tests de la transposition
songs/               partitions
```
