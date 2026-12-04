# Design

## Context

`catalog.Load` lit `songs/*.cho` une fois au démarrage ; `Put` et `Remove` mettent l'index à jour à chaud (utilisés par l'éditeur en ligne). Le site vise quelques milliers de chansons au plus, toutes en mémoire (~15 Ko par chanson analysée). Le serveur tourne sur un Raspberry Pi 3 (Linux) et en développement sur Linux.

## Goals / Non-Goals

**Goals:**
- Refléter automatiquement le dossier des partitions, en quelques secondes au plus.
- Coût négligeable : aucun travail au repos sous Linux, aucune lecture de fichier inchangé.
- Un seul chemin de code pour le chargement initial et les mises à jour.

**Non-Goals:**
- Surveiller les sous-dossiers (une arborescence de partitions n'est pas prévue).
- Rafraîchir automatiquement une page déjà ouverte dans le navigateur.
- Recharger les templates, le CSS ou le JavaScript (embarqués dans le binaire).

## Decisions

### D1. Une synchronisation incrémentale, déclenchée par des événements
`Catalog.Sync()` liste le dossier et compare chaque fichier `.cho` (date de modification et taille) à l'état mémorisé lors du passage précédent. Seuls les fichiers nouveaux ou modifiés sont relus ; les fichiers disparus sont retirés. Les changements sont appliqués en une seule fois, sous verrou, avec un seul recalcul des index (sinon le chargement initial de N fichiers coûterait N recalculs). `Load` devient « catalogue vide + `Sync` ».

Les notifications ne servent qu'à **déclencher** `Sync` : on n'interprète pas les événements un par un. Lister quelques milliers d'entrées et lire leurs métadonnées prend de l'ordre de la milliseconde (informations en cache dans le noyau), et cette approche résiste naturellement aux renommages, aux enregistrements atomiques des éditeurs (fichier temporaire puis renommage) et aux événements perdus.
- *Alternative* : traiter chaque événement inotify (créé, modifié, déplacé…), rejetée car plus fragile (ordre des événements, débordement de file) pour un gain nul à cette échelle.

### D2. inotify sous Linux, vérification périodique sinon
Sous Linux, `Watch` ouvre un descripteur inotify (`golang.org/x/sys/unix`) sur le dossier (création, suppression, écriture terminée, déplacement, attributs). Après un événement, il attend 200 ms sans nouvel événement (les éditeurs en produisent plusieurs par enregistrement), puis appelle `Sync`. Un débordement de la file d'événements déclenche simplement un `Sync`.

Si inotify est indisponible (autre système, limite atteinte, système de fichiers non pris en charge) ou si le dossier surveillé est supprimé ou déplacé, `Watch` passe à une vérification toutes les 5 secondes et le journalise.
- *Alternative* : `fsnotify`, rejetée pour éviter une dépendance supplémentaire ; l'usage ici (un seul dossier) tient en quelques dizaines de lignes.
- *Alternative* : vérification périodique seule, plus simple mais avec du travail permanent et jusqu'à 5 s de délai.

### D3. Fichier devenu invalide : dernière version valide conservée
Si un fichier déjà chargé ne s'analyse plus (titre effacé, fichier illisible), la chanson en mémoire est conservée et un avertissement est journalisé une seule fois par version du fichier (l'état mémorisé est mis à jour pour ne pas répéter l'avertissement à chaque `Sync`). Un fichier nouveau et invalide est ignoré, comme au chargement initial.

### D4. Cohabitation avec l'éditeur en ligne
L'éditeur écrit le fichier puis appelle `Put`. La notification qui suit relit le même contenu : le résultat est identique. `Sync` et les écritures de l'éditeur sont indépendants ; `Sync` est sérialisé par son propre verrou.

### D5. Arrêt
`Watch(ctx)` s'arrête quand le contexte du serveur est annulé (arrêt propre). La boucle inotify attend avec `poll` et un délai d'une seconde pour vérifier le contexte, sans lecture bloquante impossible à interrompre.

## Risks / Trade-offs

- [Date de modification et taille identiques après une modification] → possible seulement pour deux enregistrements dans la même fraction de seconde avec la même taille ; le suivant sera pris en compte. Négligeable.
- [Dossier sur un partage réseau monté sur le Pi (NFS, SMB)] → inotify n'y voit pas les modifications faites depuis une autre machine ; non détecté automatiquement. Le README le signale ; c'est rare, les fichiers étant normalement sur la carte SD du Pi.
- [Version affichée différente du fichier pendant une erreur] → assumé (D3) : préférable à la disparition d'une chanson à cause d'une faute de frappe.

## Migration Plan

Déploiement du nouveau binaire, sans autre changement. Retour arrière : redéployer l'ancien binaire.

## Open Questions

Aucune.
