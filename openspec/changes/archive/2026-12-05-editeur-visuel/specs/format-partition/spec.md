## ADDED Requirements

### Requirement: Marqueurs de synchronisation
Le système SHALL reconnaître les métadonnées `{meta: synchro refrains}` et `{meta: synchro couplets}`, qui mémorisent les options de l'éditeur (voir `synchronisation-sections`). Elles MUST NOT être affichées sur la page de la chanson, et un fichier qui en contient reste valide pour toute version du site.

#### Scenario: Marqueur invisible
- **WHEN** un fichier contient `{meta: synchro couplets}`
- **THEN** la page de la chanson s'affiche comme sans ce marqueur
