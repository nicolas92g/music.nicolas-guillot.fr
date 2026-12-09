## MODIFIED Requirements

### Requirement: Interface selon la connexion
Les liens « Nouvelle chanson », « Modifier », « Supprimer », « Séance » et « Déconnexion » SHALL n'être affichés qu'à l'administrateur connecté. Pour un visiteur, le site MUST rester identique à la version en lecture seule, à deux exceptions près :
- un lien discret « Connexion » à droite de l'en-tête lorsque l'édition est activée ;
- l'indicateur de séance (et « Rejoindre le pilote ») sur les pages de lecture, pour un visiteur qui a rejoint une séance de défilement partagé.

#### Scenario: Visiteur
- **WHEN** un visiteur non connecté, qui ne participe à aucune séance, ouvre une chanson
- **THEN** aucun lien de modification ni indicateur de séance n'est affiché

#### Scenario: Administrateur
- **WHEN** l'administrateur connecté ouvre une chanson
- **THEN** les liens « Modifier » et « Supprimer » sont affichés sur la page de la chanson, et « Nouvelle chanson », « Séance » et « Déconnexion » dans l'en-tête

#### Scenario: Participant d'une séance
- **WHEN** un visiteur qui a rejoint une séance ouvre une chanson
- **THEN** il voit l'indicateur de séance, mais aucun lien de modification
