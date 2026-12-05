## MODIFIED Requirements

### Requirement: Accès refusé sans session
Toute page ou action de modification demandée sans session valide SHALL être refusée. Une page d'édition MUST rediriger vers la page de connexion, puis revenir à la page demandée après une connexion réussie. Une action de modification envoyée sans session MUST répondre 403 sans rien modifier.

#### Scenario: Page d'édition sans session
- **WHEN** un visiteur non connecté ouvre `/moi/exemple/modifier`
- **THEN** il est redirigé vers la page de connexion, puis renvoyé vers `/moi/exemple/modifier` une fois connecté

#### Scenario: Enregistrement sans session
- **WHEN** une requête d'enregistrement est envoyée sans cookie de session valide
- **THEN** le serveur répond 403 et le fichier de la chanson n'est pas modifié
