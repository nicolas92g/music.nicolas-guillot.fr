#!/usr/bin/env bash
# Sauvegarde des partitions : zip du jour, envoi sur Google Drive avec rclone,
# puis conservation des KEEP zips les plus récents, sur le Pi et sur Drive.
# Les anciennes sauvegardes ne sont supprimées qu'après un envoi réussi.
#
# Réglages (variables d'environnement, valeurs par défaut ci-dessous) :
#   PARTITIONS_BIN  binaire du site
#   SONGS_DIR       dossier des partitions
#   LOCAL_DIR       dossier des zips sur le Pi
#   REMOTE          destination rclone (« remote:dossier »)
#   KEEP            nombre de sauvegardes conservées
set -euo pipefail

PARTITIONS_BIN=${PARTITIONS_BIN:-/opt/partitions/partitions}
SONGS_DIR=${SONGS_DIR:-/opt/partitions/songs}
LOCAL_DIR=${LOCAL_DIR:-/opt/partitions/sauvegardes}
REMOTE=${REMOTE:-gdrive:Partitions/sauvegardes}
KEEP=${KEEP:-7}
RCLONE=${RCLONE:-rclone}

if ! [[ $KEEP =~ ^[1-9][0-9]*$ ]]; then
  echo "KEEP doit être un entier positif (reçu : $KEEP)" >&2
  exit 2
fi

name="partitions-$(date +%F).zip"

# 1. Zip du jour (remplace celui du même jour s'il existe).
mkdir -p "$LOCAL_DIR"
"$PARTITIONS_BIN" sauvegarde -songs "$SONGS_DIR" -out "$LOCAL_DIR/$name"

# 2. Envoi. En cas d'échec, le script s'arrête ici : rien n'est supprimé.
"$RCLONE" copyto "$LOCAL_DIR/$name" "$REMOTE/$name"
echo "envoyé : $REMOTE/$name"

# 3. Conservation : seuls les noms partitions-AAAA-MM-JJ.zip sont concernés ;
#    triés par nom, donc par date, on retire tous sauf les KEEP derniers.
obsolete() {
  { grep -E '^partitions-[0-9]{4}-[0-9]{2}-[0-9]{2}\.zip$' || true; } | sort | head -n -"$KEEP"
}

find "$LOCAL_DIR" -maxdepth 1 -type f -printf '%f\n' | obsolete | while read -r f; do
  rm -f -- "$LOCAL_DIR/$f"
  echo "supprimé du Pi : $f"
done

"$RCLONE" lsf --files-only "$REMOTE" | obsolete | while read -r f; do
  "$RCLONE" deletefile "$REMOTE/$f"
  echo "supprimé de Drive : $f"
done
