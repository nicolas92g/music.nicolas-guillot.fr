# Proposal

## Why

Les petites corrections d'une partition demandent aujourd'hui plusieurs gestes dans l'éditeur visuel. Retirer tous les Lam d'une ligne, transposer un couplet ou corriger une faute répétée en sont des exemples. Une demande écrite en une phrase, exécutée par une IA qui voit toute la chanson, va plus vite. C'est le cas surtout sur téléphone. L'IA est déjà branchée pour la création de partitions. Avec le modèle gratuit, cette retouche ne coûte rien.

## What Changes

- Dans l'éditeur d'une chanson, en modification comme en création, un champ « Retouche IA » d'une ligne reçoit une consigne libre : « enlève tous les Lam ligne 12 », « mets le refrain en Ré ».
- L'IA reçoit toute la chanson, avec des numéros de ligne comme dans un éditeur de code, et rend seulement les lignes à changer. Les autres restent intactes. Elle ne modifie que cette chanson : ni outil, ni recherche sur internet, ni autre fichier.
- Les numéros de ligne sont visibles dans l'éditeur, pour pouvoir dire « ligne 12 ».
- La ligne où se trouve le curseur, ou l'accord sélectionné, est jointe à la demande comme ligne visée. On peut l'enlever.
- Le modèle gratuit d'OpenRouter est utilisé par défaut. DeepSeek, peu cher, est proposé en option, et en recours quand les modèles gratuits sont saturés.
- La modification proposée s'affiche clairement avant d'être appliquée : lignes retirées, lignes ajoutées et mots changés dans une ligne. L'administrateur l'accepte ou la refuse.
- Acceptée, elle est appliquée dans l'éditeur seulement. Rien n'est enregistré avant « Enregistrer », comme pour toute modification.
- Une proposition qui ne passe pas la validation ChordPro est signalée, avec ses problèmes.

## Capabilities

### New Capabilities
- `retouche-ia` : retouche d'une partition ouverte dans l'éditeur par une consigne en langage courant exécutée par une IA. Elle couvre :
  - la consigne et la ligne visée ;
  - le choix du modèle ;
  - l'affichage des différences et la décision d'accepter ou de refuser ;
  - les limites et la confidentialité.

### Modified Capabilities
- `edition-visuelle` : les lignes de la partition portent leur numéro dans le fichier, dans l'onglet visuel comme dans l'onglet texte.

## Impact

- **Serveur** : nouvelle route `POST /ia/retouche`, réservée à l'administrateur connecté, avec jeton anti-falsification et réponse JSON. Le paquet `internal/ia` reçoit un appel simple au modèle, sans agent ni outils, et sa consigne système. La validation se fait par `chordpro.Check`.
- **Navigateur** :
  - un module pur de calcul des différences, `static/editor/diff.js`, testé par `node --test` ;
  - dans `static/editor/ui.js` et `model.js`, le champ de retouche, le panneau des différences et les numéros de ligne.
- **Gabarit** : `editor.html`, où le champ n'apparaît que si une clé d'IA est configurée.
- **Configuration** : aucune nouvelle variable. Le modèle gratuit et DeepSeek sont déjà dans le catalogue des modèles.
- **Documentation** : README, section sur l'IA.
