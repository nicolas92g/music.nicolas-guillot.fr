# Design

## Context

Voir proposal.md (Why). État actuel utile pour ce changement :

- Le serveur Go (`net/http`, `html/template`, ressources embarquées) sert un site en lecture seule. `catalog.Load` lit `songs/*.cho` au démarrage, ignore les sous-dossiers et les autres extensions, et `catalog.Put` met déjà l'index à jour à chaud.
- `internal/chordpro` sait valider les accords et la tonalité (`IsChord`, `ValidChord`, `ValidKey`, `Song.InvalidChords`, `Song.KeyInvalid`), en notation américaine uniquement.
- Le site est prévu derrière Caddy, qui termine HTTPS et transmet les requêtes en local à `127.0.0.1:8080`.
- En-têtes déjà posés sur toutes les réponses : CSP `default-src 'self'`, `nosniff`, `Referrer-Policy`.

## Goals / Non-Goals

**Goals:**
- Un circuit d'enregistrement sûr (validation, conflit, écriture atomique, index à jour) que l'éditeur visuel et l'import réutiliseront tels quels.
- Une authentification simple, sans base de données, adaptée à un seul utilisateur, et robuste face à un site exposé sur Internet.
- Aucune régression pour les visiteurs : mêmes pages, mêmes performances.

**Non-Goals:**
- Un éditeur confortable : la zone de texte est provisoire et sera remplacée par `editeur-visuel`.
- Des sessions qui survivent à un redémarrage, plusieurs comptes ou une gestion des droits.
- Le renommage d'une chanson, l'historique des versions et la restauration depuis la corbeille via le site.

## Decisions

### D1. Mot de passe : haché bcrypt dans un fichier, avec une sous-commande pour le générer
L'option `-password-file` (par défaut `.env`, dans le dossier de lancement, ignoré par git) désigne un fichier contenant soit le haché bcrypt (coût 12) seul, soit une ligne `PARTITIONS_PASSWORD_HASH=<haché>` au format .env. La sous-commande `partitions hash-password` lit le mot de passe deux fois sans l'afficher (`golang.org/x/term`), refuse moins de 12 caractères et affiche le haché. Avec un fichier absent, illisible ou avec un haché invalide, l'édition est désactivée et un avertissement est journalisé.
- *Alternatives* : variable d'environnement contenant le haché, rejetée car elle est visible dans `/proc` et dans `systemctl show`. Un mot de passe en clair dans un fichier est rejeté, car une fuite du fichier ne doit pas suffire.
- bcrypt plutôt qu'argon2 : bcrypt est simple à paramétrer, la mémoire du Pi est limitée, et la vérification ne coûte qu'environ 0,3 s sur un Pi 3 au coût 12, ce qui est acceptable pour une connexion rare.

### D2. Sessions en mémoire, jeton CSRF par session
Un nouveau paquet `internal/auth` garde une table `jeton -> {expiration, jetonCSRF}` protégée par un mutex, nettoyée à chaque création de session. Les jetons font 32 octets issus de `crypto/rand`, encodés en base64url. Le cookie `session` est `HttpOnly`, `Secure`, `SameSite=Strict`, `Path=/`, et expire au bout de 30 jours. La comparaison des jetons se fait en temps constant (`subtle.ConstantTimeCompare`).

Chaque formulaire de modification porte un champ caché `csrf`. `SameSite=Strict` bloque déjà l'essentiel des attaques, et le jeton sert de seconde barrière.
- *Alternatives* : un cookie signé sans état côté serveur, rejeté parce qu'il rend la déconnexion réelle (invalidation) impossible sans liste noire. Le stockage des sessions sur disque est rejeté : il imposerait des écritures supplémentaires, alors que se reconnecter après un redémarrage est acceptable.
- Note : les navigateurs acceptent les cookies `Secure` sur `http://localhost`, donc le développement local fonctionne sans HTTPS.

### D3. Limitation des tentatives par adresse IP
`auth.Limiter` mémorise, par adresse IP, les échecs des 15 dernières minutes. Au cinquième, l'adresse est bloquée 15 minutes. Les entrées périmées sont purgées à chaque tentative, et la table est plafonnée à 10 000 adresses.

L'adresse retenue est la **dernière** valeur de `X-Forwarded-For` si `RemoteAddr` est une adresse de bouclage (Caddy en local), et `RemoteAddr` sinon. La dernière valeur est celle ajoutée par notre propre proxy, alors que les précédentes peuvent être forgées par le client.
- *Alternatives* : un blocage global après N échecs, rejeté parce qu'un attaquant pourrait bloquer l'administrateur indéfiniment. fail2ban sur les journaux est possible en complément, mais n'est pas requis.

### D4. Redirection après connexion limitée au site
Le paramètre `suivant` de la page de connexion n'est accepté que s'il commence par `/` sans être `//` ou `/\`. Sinon, on redirige vers `/`. Cela empêche une redirection ouverte vers un autre site.

### D5. Paquet `internal/store` pour les fichiers
Toutes les écritures passent par un `Store`, qui sérialise les opérations avec un mutex :
- `Read(id) (texte, version)` : la version est le SHA-256 hexadécimal du contenu du fichier.
- `Save(id, texte, versionAttendue, forcer)` : sous verrou, relit le fichier, compare la version (sauf si `forcer`), écrit dans un temporaire `.<id>.cho.tmp` du même dossier (extension ignorée par `catalog.Load`), appelle `fsync`, renomme, puis synchronise le dossier.
- `Create(texte)` : calcule l'identifiant avec `catalog.Slug(titre)`, ajoute un suffixe `-2`, `-3`… si l'identifiant est pris, et crée le fichier avec `O_EXCL` pour éviter toute course.
- `Trash(id)` : déplace le fichier vers `.corbeille/<id>-AAAAMMJJ-HHMMSS.cho`, en créant le dossier si besoin.

Après chaque opération réussie, le handler met le catalogue à jour : `Put` après analyse du texte, ou le nouveau `Remove(id)`.
- *Alternatives* : écrire directement dans le fichier, rejeté pour le risque de fichier tronqué en cas de coupure (carte SD, panne de courant).

### D6. Validation : réutiliser le parseur et le validateur d'accords
Le texte reçu est analysé par `chordpro.Parse`. Une erreur `ErrNoTitle` donne « Titre manquant ». Ensuite, `InvalidChords()` et `KeyInvalid()` produisent un message par problème. Si un accord invalide commence par Do, Ré, Mi, Fa, Sol, La ou Si, le message ajoute une indication du type « en notation américaine : Gm ». Ce n'est qu'une aide : aucune conversion automatique n'est faite, la conversion relevant de `import-partitions`.

### D7. Routes et handlers

```
GET  /connexion                      formulaire          (404 si édition désactivée)
POST /connexion                      vérification + limitation
POST /deconnexion                    session + csrf
GET  /nouvelle                       éditeur (modèle)    session
POST /nouvelle                       création            session + csrf
GET  /chanson/{id}/modifier          éditeur             session
POST /chanson/{id}/modifier          enregistrement      session + csrf (+ forcer)
GET  /chanson/{id}/supprimer         confirmation        session
POST /chanson/{id}/supprimer         corbeille           session + csrf
```

Un intergiciel `requireAdmin` redirige les `GET` vers `/connexion?suivant=…` et répond 403 aux `POST`. Les corps de requête sont limités par `http.MaxBytesReader` (256 Kio de texte, plus une marge pour le formulaire). Les templates reçoivent un booléen `Admin` (et le jeton CSRF) pour afficher les liens conditionnels. Le lien « Connexion », à droite de l'en-tête, n'apparaît que si l'édition est activée.

L'éditeur est un `<textarea>` en police à chasse fixe, sans JavaScript. En cas de conflit, la page affiche un bouton « Enregistrer quand même » (champ `forcer=1`) et un lien « Recharger la version actuelle ».

### D8. Déploiement
- systemd : remplacer `ReadOnlyPaths=/opt/partitions` par `ReadOnlyPaths=/opt/partitions` **et** `ReadWritePaths=/opt/partitions/songs`.
- Fichier de mot de passe `/opt/partitions/.env` (dossier de lancement du service), en `0600`.
- Le README documente la génération du haché, l'option `-password-file` et le dossier `.corbeille`.

## Risks / Trade-offs

- [Force brute sur le mot de passe] → bcrypt coût 12, 12 caractères minimum, 5 essais par adresse IP toutes les 15 minutes. Un réseau de machines peut contourner la limite par adresse : le coût de bcrypt et la longueur minimale restent la défense principale.
- [Caddy mal configuré : `X-Forwarded-For` ne reflète pas le client] → toutes les tentatives viennent de 127.0.0.1 et partagent un seul compteur. Ça reste sûr (blocage global) mais peut gêner l'administrateur. Le README rappelle la configuration standard de Caddy.
- [Perte des sessions au redémarrage] → c'est assumé : il suffit de se reconnecter.
- [Éditeur texte peu pratique sur téléphone] → c'est assumé et temporaire (`editeur-visuel`).
- [Modification manuelle d'un fichier sur le Pi pendant une édition] → couverte par la détection de conflit basée sur le contenu.
- [La corbeille grossit indéfiniment] → quelques Ko par chanson, négligeable. Elle se vide à la main.

## Migration Plan

1. Générer le haché (`partitions hash-password`), puis l'écrire dans `/opt/partitions/.env`.
2. Mettre à jour l'unité systemd : `ReadWritePaths`.
3. Déployer le nouveau binaire et redémarrer le service.
4. Retour arrière : redéployer l'ancien binaire. Les fichiers `.cho` restent compatibles, et `.corbeille/` est ignoré.

## Open Questions

Aucune.
