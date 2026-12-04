# Proposal

## Why

Le serveur lit le dossier des partitions une seule fois, au démarrage. Un fichier `.cho` ajouté, modifié ou supprimé à la main (éditeur de texte, copie par `scp`, restauration depuis la corbeille) n'apparaît donc qu'après un redémarrage. L'objectif est que le site suive le dossier tout seul, de façon très légère pour un Raspberry Pi. Le répertoire visé reste de quelques milliers de chansons au plus : elles restent toutes en mémoire.

## What Changes

- Le serveur surveille le dossier des partitions et met le site à jour automatiquement, sans redémarrage, quand un fichier `.cho` est ajouté, modifié, renommé ou supprimé.
- Sous Linux, la surveillance repose sur les notifications du noyau (inotify) : aucun travail quand rien ne change, mise à jour en moins d'une seconde. Si elles sont indisponibles, le serveur vérifie le dossier toutes les 5 secondes.
- Seuls les fichiers modifiés sont relus. Les chansons restent en mémoire, comme aujourd'hui.
- Un fichier modifié qui devient invalide (sans titre, illisible) ne fait pas disparaître la chanson : la dernière version valide reste affichée et l'erreur est journalisée.
- Le sous-dossier `.corbeille/` et les fichiers temporaires restent ignorés.

## Capabilities

### New Capabilities

Aucune.

### Modified Capabilities
- `navigation` : « Prise en compte des fichiers ajoutés » devient une mise à jour automatique, sans redémarrage, pour les ajouts, modifications, renommages et suppressions.
- `format-partition` : « Tolérance aux fichiers incorrects » précise qu'un fichier déjà chargé qui devient invalide garde sa dernière version valide.

## Impact

- `internal/catalog` : synchronisation incrémentale du dossier (remplace le chargement unique), surveillance inotify sous Linux avec repli sur une vérification périodique.
- `cmd/partitions` : démarrage et arrêt de la surveillance avec le serveur.
- Aucune nouvelle dépendance (`golang.org/x/sys` est déjà présent, via `golang.org/x/term`).
- README : plus besoin de redémarrer après une modification manuelle ou une restauration depuis la corbeille.
