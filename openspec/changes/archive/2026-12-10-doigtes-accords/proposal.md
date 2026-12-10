# Proposal

## Why

Les partitions donnent le nom des accords, pas la façon de les jouer. Devant un accord peu courant (Bm7b5, F#m, Cmaj7…), il faut aujourd'hui chercher le doigté ailleurs et lâcher la partition. Un schéma de manche affiché au toucher ou au survol de l'accord évite cette recherche. Il propose aussi d'autres doigtés quand le premier ne convient pas.

## What Changes

- Toucher un accord sur téléphone, ou le survoler à la souris sur ordinateur, ouvre une bulle avec le **schéma du doigté**. C'est le schéma habituel : 6 cordes, cases, cordes à vide (○) et étouffées (×), numéros de doigts, barré, case de départ. Le doigté s'affiche aussi en tablature compacte, par exemple `x02210`.
- **Plusieurs doigtés par accord**, à parcourir avec ‹ et ›. Les plus bas sur le manche passent en premier, à confort comparable : accords ouverts d'abord, puis barrés, puis positions hautes. Le doigté choisi est mémorisé dans le navigateur pour cet accord.
- **Banque d'accords générée par le calcul**, sans saisie manuelle :
  - chaque type d'accord (majeur, mineur, 7, maj7, m7, 6, sus2, sus4, dim, aug, 9, add9, m7b5, 13…) est décrit par ses intervalles : notes indispensables et notes facultatives comme la quinte ;
  - l'algorithme cherche sur le manche, en accordage standard, les doigtés qui contiennent ces notes, avec la fondamentale à la basse (ou la basse demandée, `C/E`) ;
  - il place les doigts et détecte les barrés ;
  - il écarte ce qu'une main ne peut pas jouer : plus de 4 doigts, écart de plus de 4 cases, corde à vide sous un barré, corde étouffée au milieu sans doigt voisin pour l'étouffer (une seule admise, comme dans `8x887x`).
- La bulle suit la **transposition** et la **notation** (FR/US) choisies : c'est le doigté de l'accord affiché.
- **Écriture française** des types d'accords : `-` signifie diminué (`D#-`, et `D#7-` pour la septième diminuée) et `+` augmenté (`D+`, `D5+`).
- Un accord dont le type n'est pas reconnu, ou sans doigté jouable, affiche « Doigté non disponible ». Rien ne s'ouvre sur `N.C.`, les accords invalides et les accords masqués.
- Une commande permet de produire la banque complète en texte (12 notes × tous les types) pour la relire.

## Capabilities

### New Capabilities
- `doigtes-accords` : schéma de doigté d'un accord à la demande, banque générée à partir des intervalles, règles de jouabilité, classement et choix des doigtés.

### Modified Capabilities
<!-- Aucune : l'affichage, la transposition et la notation des accords restent inchangés ; la bulle s'ajoute par-dessus. -->

## Impact

- **Client seulement** :
  - nouveau module de calcul pur `static/accords.js` (types d'accords, recherche, doigts, barré, classement), testé avec `node --test` ;
  - nouveau module d'affichage `static/doigte.js` (bulle et schéma SVG) ;
  - `song.js` expose l'accord transposé de chaque accord affiché ;
  - styles de la bulle, masquée à l'impression.
- **Serveur** : aucun changement de route ni de format de fichier ; la page chanson charge un script de plus.
- **Séance de défilement partagé** : toucher un accord ou la bulle ne déclenche aucune pause du suivi.
- **Aucune dépendance** ajoutée. Pour les tests seulement, un extrait d'une base de doigtés libre (licence MIT) sert de référence indépendante : les doigtés calculés sont comparés à ceux qu'utilisent les guitaristes, avec des seuils chiffrés.
- **Hors périmètre** : gaucher, autres accordages, ukulélé, doigtés imposés par la partition (`{define}` de ChordPro), page « dictionnaire d'accords ».
