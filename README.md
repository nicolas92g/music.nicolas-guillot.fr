# Partitions

Petit site web pour consulter des partitions de guitare (paroles + accords). Il est conçu pour tourner sur un Raspberry Pi 3 : un seul binaire Go, sans base de données ni dépendance d'exécution.

- Accords affichés au-dessus des paroles, y compris sur téléphone
- Transposition par demi-tons dans le navigateur, avec le capo affiché à titre informatif
- Navigation par artiste et par style

## Format des partitions

Chaque chanson est un fichier texte [ChordPro](https://www.chordpro.org/) d'extension `.cho`, placé dans le dossier `songs/`. Le nom du fichier donne l'URL : `songs/le-vent-du-nord.cho` est servi à `/chanson/le-vent-du-nord`.

```
{title: Le vent du nord}          obligatoire ({t: ...} accepté)
{artist: Artiste Exemple}
{meta: style folk}                un style par ligne, plusieurs possibles
{capo: 2}                         affiché « Capo 2 », ne modifie pas les accords
{key: A}                          tonalité affichée, suit la transposition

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
- Les accords s'écrivent en notation anglo-saxonne (`[Gm]`, `[Bb]`, `[C/G]`) ou française (`[Solm]`, `[Sib]`, `[Dom(sol)]`, `[Do/Mi]`). La notation est détectée pour toute la chanson, et la transposition la conserve : `Solm` +2 donne `Lam`.
- Les directives inconnues sont ignorées. Un fichier sans titre est ignoré et signalé dans le journal du serveur.
- Les chansons sans artiste sont rangées sous « Artiste inconnu », celles sans style sous « Sans style ».
- Un fichier ajouté ou modifié à la main n'est pris en compte qu'après un redémarrage du serveur.

Le dossier `songs/` contient trois chansons d'exemple.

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

## Tests

```sh
go test ./...     # parseur, catalogue, pages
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

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now partitions
sudo systemctl restart partitions    # après ajout ou modification de partitions
journalctl -u partitions -f          # journal (fichiers ignorés, erreurs)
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
internal/web/        routes, templates/ et static/ (embarqués dans le binaire)
internal/web/jstest/ tests de la transposition
songs/               partitions
```
