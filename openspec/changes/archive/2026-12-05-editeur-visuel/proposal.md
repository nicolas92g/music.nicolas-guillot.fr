# Proposal

## Why

Aujourd'hui, modifier une partition demande d'écrire du ChordPro à la main dans une zone de texte. Il faut placer des `[G]` au bon caractère, recopier les refrains, et réaligner les accords de chaque couplet syllabe par syllabe. C'est lent et source d'erreurs, surtout sur téléphone.

Un éditeur visuel permettrait de manipuler directement les accords, les paroles et les sections. Il automatiserait aussi les tâches répétitives : reprendre le refrain entre les couplets et reporter les accords du premier couplet sur les suivants.

## What Changes

- La page d'édition (`/<artiste>/<titre>/modifier`) et la page de création (`/nouvelle`) affichent d'abord un **éditeur visuel**. Un onglet « Texte .cho » donne toujours accès au texte brut, et on passe de l'un à l'autre sans perdre de modification. Sans JavaScript, seul le texte brut est proposé, comme aujourd'hui.
- **Accords** : ajouter un accord sur une lettre des paroles, en modifier le nom, le supprimer, le déplacer d'une syllabe ou d'une lettre. La saisie accepte la notation française (« Sol ») ou américaine (« G »). Le fichier reste en notation américaine.
- **Paroles** : modifier le texte d'une ligne sans perdre les accords, ajouter ou supprimer une ligne.
- **Sections** : ajouter, supprimer et réordonner les couplets, refrains et ponts, et changer leur libellé.
- **Métadonnées** dans un formulaire : titre, artiste, styles, capo, tonalité.
- **Grilles d'accords** : ajouter ou supprimer des lignes et des mesures, modifier les temps et l'annotation.
- **Synchronisation des refrains** (option) : le refrain est écrit une seule fois, et un rappel `{chorus}` est placé après chaque couplet. Modifier le refrain met donc à jour toutes ses reprises.
- **Synchronisation des accords des couplets** (option) :
  - les accords du premier couplet sont reportés sur les autres couplets, ligne par ligne, à la même syllabe chantée ;
  - les corrections manuelles sont conservées, sauf si l'accord correspondant du premier couplet est changé ou supprimé.
- Les deux options sont enregistrées dans le fichier, par `{meta: synchro refrains}` et `{meta: synchro couplets}`, et retrouvées à la réouverture.
- L'enregistrement passe par le même chemin qu'aujourd'hui : même validation, même détection des conflits, même écriture atomique. Les lignes que l'éditeur visuel ne sait pas représenter sont conservées telles quelles. Il s'agit des commentaires `#` et des directives inconnues.

## Capabilities

### New Capabilities
- `edition-visuelle` : l'éditeur visuel. Il couvre les modes visuel et texte, les opérations sur les accords, les paroles, les sections, les métadonnées et les grilles, la conservation du contenu non représenté et l'avertissement de modifications non enregistrées.
- `synchronisation-sections` : la synchronisation des refrains par rappel `{chorus}`, celle des accords des couplets sur le premier, le placement automatique par syllabe et la conservation des corrections manuelles.

### Modified Capabilities
- `edition-partition` : la page d'édition présente d'abord l'éditeur visuel, et le texte brut devient un second mode de la même page.
- `format-partition` : ajout des marqueurs `{meta: synchro refrains}` et `{meta: synchro couplets}`, reconnus mais jamais affichés.

## Impact

- Code :
  - nouveaux modules JavaScript (`internal/web/static/editor/`), sans dépendance externe et compatibles avec la politique de sécurité actuelle, qui n'autorise que les scripts du site : modèle de la chanson, conversion avec le texte `.cho`, découpage en syllabes, synchronisation, interface ;
  - `editor.html` et `style.css`.
- Serveur : aucun nouveau point d'entrée. Le formulaire envoie toujours le champ `texte`, et seuls le gabarit de l'éditeur et les données qu'il expose changent.
- Format : deux métadonnées nouvelles, ignorées à l'affichage. Les fichiers existants restent valides sans modification.
- Tests :
  - `node --test` pour la logique pure : conversion texte ↔ modèle sans perte, syllabes, placement, synchronisation ;
  - Chrome sans affichage pour l'interface, sur ordinateur et téléphone ;
  - Go pour la page.
