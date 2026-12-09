## MODIFIED Requirements

### Requirement: Dossier d'artiste
Le nom du dossier d'une chanson SHALL être dérivé de son artiste comme l'adresse de la page de l'artiste (minuscules, sans accents, mots séparés par des tirets). Une chanson sans artiste MUST être rangée dans `_inconnu`. Si le nom obtenu est `artiste`, `style`, `chanson`, `static`, `ia` ou `seance`, `-2` lui est ajouté pour ne pas masquer une page du site.

#### Scenario: Artiste accentué
- **WHEN** une chanson a pour artiste « Guillaume de Machaut »
- **THEN** son fichier est rangé dans le dossier `guillaume-de-machaut`

#### Scenario: Sans artiste
- **WHEN** une chanson n'a pas de directive `artist`
- **THEN** son fichier est rangé dans le dossier `_inconnu`

#### Scenario: Nom réservé
- **WHEN** une chanson a pour artiste « Style »
- **THEN** son fichier est rangé dans le dossier `style-2`

#### Scenario: Nom réservé par la création par l'IA
- **WHEN** une chanson a pour artiste « IA »
- **THEN** son fichier est rangé dans le dossier `ia-2`

#### Scenario: Nom réservé par la séance
- **WHEN** une chanson a pour artiste « Séance »
- **THEN** son fichier est rangé dans le dossier `seance-2`
