#!/usr/bin/env bash
# Déploie le site sur le Raspberry Pi, depuis l'ordinateur de développement.
#
#   deploy/deployer.sh [options] [utilisateur@hôte]     (défaut : pi@raspberrypi)
#
#   --installer        première installation (ou mise à jour des unités systemd) :
#                      dossiers, service du site, minuteur de sauvegarde, règle sudo,
#                      copie du .env local s'il manque sur le Pi
#   --avec-partitions  copie aussi le dossier songs/ local, seulement si celui du Pi est vide
#   --sans-tests       ne lance pas « go test -short ./... » avant de compiler
#
# Les partitions, la corbeille, les sauvegardes et le .env du Pi ne sont jamais
# modifiés. Si la nouvelle version ne répond pas, l'ancienne est remise en place.
set -euo pipefail

SSH=${SSH:-ssh}
SCP=${SCP:-scp}
PREFIX=${PREFIX:-/opt/partitions}
PORT=${PORT:-8080}
SUDO=${SUDO-sudo}
SYSTEMCTL=${SYSTEMCTL:-systemctl}
JOURNALCTL=${JOURNALCTL:-journalctl}
VISUDO=${VISUDO:-/usr/sbin/visudo}
UNIT_DIR=${UNIT_DIR:-/etc/systemd/system}
SUDOERS_DIR=${SUDOERS_DIR:-/etc/sudoers.d}

installer=0 avec_partitions=0 tests=1 host=${DEPLOY_HOST:-pi@raspberrypi}
for arg in "$@"; do
  case $arg in
    --installer) installer=1 ;;
    --avec-partitions) avec_partitions=1 ;;
    --sans-tests) tests=0 ;;
    -h|--help) sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    -*) echo "option inconnue : $arg" >&2; exit 2 ;;
    *) host=$arg ;;
  esac
done

cd "$(dirname "$0")/.."
etape() { printf '\n==> %s\n' "$*"; }
q() { printf '%q' "$1"; }
tty=(); [[ -t 0 && -t 1 ]] && tty=(-t)   # permet à sudo de demander un mot de passe

etape "Connexion à $host"
arch=$($SSH "$host" uname -m) || { echo "Connexion SSH impossible à $host (voir README : ssh-copy-id)." >&2; exit 1; }
case $arch in
  aarch64|arm64) goarch=arm64 goarm= ;;
  armv7l) goarch=arm goarm=7 ;;
  armv6l) goarch=arm goarm=6 ;;
  x86_64) goarch=amd64 goarm= ;;
  *) echo "Architecture non prise en charge : $arch" >&2; exit 1 ;;
esac
echo "architecture : $arch"
if ((!installer)) && ! $SSH "$host" "test -d $(q "$PREFIX")"; then
  echo "$PREFIX n'existe pas sur le Pi : lancez d'abord avec --installer." >&2
  exit 1
fi

if ((tests)); then
  etape "Tests"
  go test -short ./...   # -short : sans les tests du déploiement lui-même (lents)
fi

etape "Compilation"
version=${VERSION:-$(git describe --always --dirty 2>/dev/null || echo dev)}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
CGO_ENABLED=0 GOOS=linux GOARCH=$goarch GOARM=$goarm \
  go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$tmp/partitions" ./cmd/partitions
echo "version : $version ($goarch)"

# Script exécuté sur le Pi : réglages substitués ici, corps fixe ci-dessous.
{
  echo "set -euo pipefail"
  echo "P=$(q "$PREFIX") PORT=$(q "$PORT") SUDO=$(q "$SUDO") SYSTEMCTL=$(q "$SYSTEMCTL")"
  echo "JOURNALCTL=$(q "$JOURNALCTL") VISUDO=$(q "$VISUDO") UNIT_DIR=$(q "$UNIT_DIR") SUDOERS_DIR=$(q "$SUDOERS_DIR")"
  echo "INSTALLER=$installer AVEC_PARTITIONS=$avec_partitions"
  cat <<'DISTANT'
D=$P/.deploiement
trap 'rm -rf "$D"' EXIT

# Vérifications, avant toute modification.
"$D/partitions" version >/dev/null || { echo "Le nouveau binaire ne s'exécute pas sur le Pi." >&2; exit 1; }
if ((AVEC_PARTITIONS)) && [[ -n $(ls -A "$P/songs" 2>/dev/null) ]]; then
  echo "Refus : $P/songs contient déjà des partitions, rien n'est copié ni écrasé." >&2
  exit 1
fi

sc=$(command -v systemctl || echo /usr/bin/systemctl)
if ((INSTALLER)); then
  echo "--- installation"
  moi=$(id -un)
  mkdir -p "$P/songs" "$P/sauvegardes" "$HOME/.config/rclone" "$HOME/.cache/rclone"
  if ((AVEC_PARTITIONS)); then
    tar -xzf "$D/songs.tgz" -C "$P/songs"
    echo "partitions copiées : $(find "$P/songs" -maxdepth 2 -path "$P/songs/.*" -prune -o -name '*.cho' -print | wc -l)"
  fi
  if [[ -f $P/.env ]]; then
    echo ".env déjà présent : conservé"
  elif [[ -f $D/env ]]; then
    install -m 600 "$D/env" "$P/.env"
    echo ".env copié depuis l'ordinateur"
  else
    echo "attention : pas de .env, le site sera en lecture seule (voir README, « Édition en ligne »)"
  fi
  for u in partitions.service partitions-sauvegarde.service partitions-sauvegarde.timer; do
    sed -e "s#^User=pi\$#User=$moi#" -e "s#/home/pi#$HOME#g" -e "s#/opt/partitions#$P#g" -e "s#127.0.0.1:8080#127.0.0.1:$PORT#" "$D/$u" > "$D/$u.adapte"
    $SUDO install -m 644 "$D/$u.adapte" "$UNIT_DIR/$u"
  done
  echo "$moi ALL=(root) NOPASSWD: $sc restart partitions, $sc is-active partitions" > "$D/sudoers"
  $VISUDO -cqf "$D/sudoers"
  $SUDO install -m 440 "$D/sudoers" "$SUDOERS_DIR/partitions"
  $SUDO $SYSTEMCTL daemon-reload
  $SUDO $SYSTEMCTL enable partitions
  $SUDO $SYSTEMCTL enable --now partitions-sauvegarde.timer
  echo "unités systemd et règle sudo installées"
fi

echo "--- activation"
if [[ -n $SUDO && ! -t 0 ]] && ! $SUDO -n -l "$sc" restart partitions >/dev/null 2>&1; then
  echo "sudo demande un mot de passe pour redémarrer le service : lancez une fois avec --installer." >&2
  exit 1
fi
install -m 755 "$D/sauvegarde.sh" "$P/sauvegarde.sh"
ancien=0
if [[ -f $P/partitions ]]; then
  cp -p "$P/partitions" "$P/partitions.old"
  ancien=1
fi
chmod 755 "$D/partitions"
mv -f "$D/partitions" "$P/partitions"   # renommage atomique

repond() {
  local url=http://127.0.0.1:$PORT/
  if command -v curl >/dev/null; then curl -fsS -o /dev/null --max-time 2 "$url"
  else wget -q -O /dev/null -T 2 "$url"; fi
}
en_ligne() {
  $SUDO $SYSTEMCTL restart partitions || return 1
  local i
  for ((i = 0; i < 30; i++)); do   # 15 secondes
    if repond 2>/dev/null; then
      sleep 1   # encore là une seconde plus tard ?
      $SYSTEMCTL is-active partitions >/dev/null && repond && return 0
      return 1
    fi
    sleep 0.5
  done
  return 1
}

if en_ligne; then
  echo "en ligne : version $("$P/partitions" version)"
  exit 0
fi
echo "ÉCHEC : la nouvelle version ne répond pas." >&2
$JOURNALCTL -u partitions -n 20 --no-pager >&2 || true
if ((ancien)); then
  mv -f "$P/partitions.old" "$P/partitions"
  if en_ligne; then
    echo "retour arrière : version $("$P/partitions" version) remise en ligne" >&2
  else
    echo "retour arrière : l'ancienne version ne répond pas non plus !" >&2
  fi
fi
exit 1
DISTANT
} > "$tmp/activer.sh"

fichiers=("$tmp/partitions" "$tmp/activer.sh" deploy/sauvegarde.sh)
if ((installer)); then
  fichiers+=(deploy/partitions.service deploy/partitions-sauvegarde.service deploy/partitions-sauvegarde.timer)
  if [[ -f .env ]]; then cp .env "$tmp/env"; fichiers+=("$tmp/env"); fi
fi
if ((avec_partitions)); then
  [[ -d songs ]] || { echo "Pas de dossier songs/ local à copier." >&2; exit 1; }
  tar -C songs -czf "$tmp/songs.tgz" .
  fichiers+=("$tmp/songs.tgz")
fi

etape "Envoi"
P=$(q "$PREFIX")
if ((installer)); then
  # Le dossier de l'application appartient à l'utilisateur SSH : la suite se passe de root.
  $SSH "${tty[@]}" "$host" "$SUDO install -d -o \$(id -un) -g \$(id -gn) $P"
fi
$SSH "$host" "rm -rf $P/.deploiement && mkdir -p $P/.deploiement"
$SCP -q "${fichiers[@]}" "$host:$PREFIX/.deploiement/"

etape "Activation"
$SSH "${tty[@]}" "$host" "bash $P/.deploiement/activer.sh"
