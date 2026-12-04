## MODIFIED Requirements

### Requirement: Tolérance aux fichiers incorrects
Le système MUST ignorer les directives inconnues sans erreur. Un fichier sans titre ou illisible MUST être exclu du site, et son nom signalé dans les journaux du serveur, sans empêcher le chargement des autres chansons. Si une chanson déjà affichée devient invalide après une modification de son fichier, le système MUST conserver sa dernière version valide et signaler l'erreur dans les journaux, jusqu'à ce que le fichier soit corrigé ou supprimé.

#### Scenario: Directive inconnue
- **WHEN** un fichier contient `{tempo: 120}`
- **THEN** la chanson est chargée normalement et la directive n'a aucun effet

#### Scenario: Fichier sans titre
- **WHEN** un fichier `.cho` ne contient aucune directive de titre
- **THEN** il n'apparaît pas sur le site, un avertissement nommant le fichier est journalisé et les autres chansons restent disponibles

#### Scenario: Chanson devenue invalide
- **WHEN** la directive de titre d'une chanson affichée est effacée par erreur dans son fichier
- **THEN** le site continue d'afficher la dernière version valide de la chanson et un avertissement nommant le fichier est journalisé

#### Scenario: Correction après erreur
- **WHEN** le fichier devenu invalide est corrigé et enregistré
- **THEN** le site affiche la version corrigée
