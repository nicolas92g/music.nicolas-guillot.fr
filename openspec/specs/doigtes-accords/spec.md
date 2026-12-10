# doigtes-accords Specification

## Purpose

Montre au lecteur comment jouer chaque accord d'une partition à la guitare. Les schémas de doigté sont calculés à partir des notes de l'accord, en accordage standard, puis proposés du plus simple au plus haut sur le manche.

## Requirements

### Requirement: Doigté au toucher ou au survol
Sur une page de chanson, toucher un accord SHALL ouvrir une bulle avec son doigté. Sur un écran à souris, le survol de l'accord SHALL suffire. La bulle MUST rester ouverte quand le pointeur passe de l'accord à la bulle. Elle se ferme en touchant ailleurs, avec Échap, ou quand le pointeur quitte l'accord et la bulle.

#### Scenario: Téléphone
- **WHEN** le lecteur touche l'accord « Lam » sur son téléphone
- **THEN** une bulle s'ouvre près de l'accord avec le schéma du doigté de la mineur, sans sortir de l'écran

#### Scenario: Ordinateur
- **WHEN** le lecteur survole l'accord « Am » avec la souris puis le quitte
- **THEN** la bulle s'ouvre pendant le survol et se ferme ensuite

### Requirement: Schéma du doigté
La bulle SHALL montrer le nom de l'accord tel qu'il est affiché et un schéma de manche standard : 6 cordes (la plus grave à gauche), les cases, la case de départ quand le doigté ne commence pas à la première, ○ pour une corde à vide et × pour une corde étouffée. Elle montre aussi le numéro du doigt (1 index à 4 auriculaire) de chaque case appuyée, le barré, et le doigté en tablature compacte.

#### Scenario: La mineur
- **WHEN** la bulle de Am est ouverte sur son premier doigté
- **THEN** elle montre `x02210` : mi grave étouffé, la et mi aigu à vide, doigts 2 et 3 en case 2 sur ré et sol, doigt 1 en case 1 sur si

#### Scenario: Barré haut sur le manche
- **WHEN** la bulle montre le doigté `x13331` de Bb
- **THEN** le schéma indique le barré du doigt 1 en case 1, et les cases 3 sur ré, sol et si

### Requirement: Doigté de l'accord affiché
Le doigté SHALL être celui de l'accord tel qu'il est affiché, après transposition, et son nom MUST suivre la notation choisie (française ou américaine). Le capo ne change rien : comme pour les accords affichés, le doigté est la forme jouée derrière le capo.

#### Scenario: Accord transposé
- **WHEN** le lecteur transpose de +2 une chanson qui contient `[Am]`, puis touche l'accord affiché « Sim »
- **THEN** la bulle montre « Sim » et des doigtés de si mineur

#### Scenario: Capo
- **WHEN** une chanson déclare `{capo: 2}` et le lecteur touche l'accord G
- **THEN** la bulle montre les doigtés de G, sans tenir compte du capo

### Requirement: Accords sans doigté
Aucune bulle ne SHALL s'ouvrir sur `N.C.` ni sur un accord invalide. Pour un accord valide dont le type n'est pas reconnu, ou qui n'a aucun doigté jouable, la bulle MUST indiquer « Doigté non disponible ».

#### Scenario: Type d'accord inconnu
- **WHEN** le lecteur touche un accord valide de type inconnu, comme `Cm4`
- **THEN** la bulle indique « Doigté non disponible »

#### Scenario: Silence
- **WHEN** le lecteur touche « N.C. »
- **THEN** aucune bulle ne s'ouvre

### Requirement: Écriture française des types d'accords
Pour le calcul du doigté, `-` SHALL signifier diminué et `+` augmenté, selon l'écriture française. `-` MUST ne jamais être lu comme mineur. Après une septième, `-` donne la septième diminuée.

#### Scenario: Diminué
- **WHEN** le lecteur touche `D#-`
- **THEN** la bulle montre des doigtés de ré# diminué (ré#, fa#, la)

#### Scenario: Septième diminuée
- **WHEN** le lecteur touche `D#7-`
- **THEN** la bulle montre des doigtés de ré# septième diminuée (ré#, fa#, la, do)

#### Scenario: Quinte diminuée
- **WHEN** le lecteur touche `Bm7-5`
- **THEN** la bulle montre les mêmes doigtés que pour `Bm7b5` (si, ré, fa, la)

#### Scenario: Augmenté
- **WHEN** le lecteur touche `D5+` ou `D+`
- **THEN** la bulle montre des doigtés de ré augmenté (ré, fa#, la#)

### Requirement: Notes de l'accord
Un doigté SHALL ne faire sonner que des notes de l'accord. Il MUST contenir toutes ses notes indispensables (au moins la fondamentale et ce qui définit le type : tierce, septième, sixte, quarte, etc.). La quinte (et, pour les accords enrichis, les intervalles d'usage facultatifs) peut être omise.

#### Scenario: Septième de dominante
- **WHEN** les doigtés de E7 sont calculés
- **THEN** chacun fait sonner mi, sol# et ré, éventuellement si, et aucune autre note

### Requirement: Note à la basse
La note la plus grave d'un doigté SHALL être la fondamentale, ou la basse indiquée après `/`. Seuls les accords symétriques (diminué septième, augmenté) font exception : toute note de l'accord MUST pouvoir y être à la basse.

#### Scenario: Fondamentale à la basse
- **WHEN** les doigtés de E7 sont calculés
- **THEN** la note la plus grave de chacun est un mi

#### Scenario: Accord symétrique
- **WHEN** les doigtés de Cdim7 sont calculés
- **THEN** `xx1212` (mi♭ à la basse) peut être proposé

#### Scenario: Basse imposée
- **WHEN** les doigtés de `D/F#` sont calculés
- **THEN** la note la plus grave de chacun est fa#

### Requirement: Doigtés jouables
Seuls les doigtés jouables à une main SHALL être proposés :
- au plus 4 doigts, le pouce n'étant pas compté ;
- au plus 4 cases entre la plus basse et la plus haute case appuyée ;
- un barré de l'index sur la case la plus basse, sans corde à vide sous le barré ;
- au plus une corde étouffée entre deux cordes jouées, et seulement juste au-dessus d'une corde appuyée, dont le doigt l'étouffe (Cm7b5 `8x887x`) ;
- au moins 3 cordes jouées (2 pour un accord de puissance).

#### Scenario: Trop de doigts
- **WHEN** un doigté demanderait 5 cases appuyées à des cases différentes sans barré possible
- **THEN** il n'est pas proposé

#### Scenario: Cordes étouffées
- **WHEN** les doigtés de Cm7b5 sont calculés
- **THEN** `x3434x` (mi grave et mi aigu étouffés) et `8x887x` (corde de la étouffée par le doigt du mi grave) sont proposés

#### Scenario: Corde étouffée impossible
- **WHEN** un doigté demanderait d'étouffer une corde au-dessus d'une corde à vide, ou deux cordes entre des cordes jouées
- **THEN** il n'est pas proposé

#### Scenario: Écart impossible
- **WHEN** un doigté demanderait la case 1 et la case 6 en même temps
- **THEN** il n'est pas proposé

### Requirement: Écart et position des doigts
Un doigté SHALL être écarté quand la main ne peut pas placer ses doigts :
- plus de 2 cases d'écart entre deux doigts voisins, ou entre l'index et l'annulaire (un doigt peut être sauté : index, majeur, auriculaire) ;
- un doigt coincé : une case haute entre, côté grave, une case plus basse appuyée et, côté aigu, deux doigts posés une case plus bas sur les cordes voisines ;
- deux doigts séparés sur la même case, à 4 cordes d'écart, avec une case plus haute entre eux (Gm7 `310031`).

#### Scenario: Doigts trop écartés ou coincés
- **WHEN** les doigtés de GM7 sont calculés
- **THEN** `354433` et `3544xx` (auriculaire case 5 sur la, coincé entre l'index et les doigts de la case 4) et `xx5477` (index case 4, annulaire case 7) ne sont pas proposés, et `320002` vient en premier

#### Scenario: Main qui tourne
- **WHEN** rien n'est appuyé côté grave de la case haute, comme dans C6 `x32210` ou E/G `322100`
- **THEN** le doigté reste proposé

### Requirement: Classement des doigtés
Les doigtés d'un accord SHALL être classés du plus simple au plus difficile : les plus bas sur le manche d'abord, à confort égal, puis le moins d'écart, de doigts et de barré, avec le plus de cordes jouées. Pour les accords courants, le premier doigté MUST être le doigté ouvert usuel.

#### Scenario: Accords ouverts usuels
- **WHEN** le lecteur ouvre la bulle de Am, C, D, E, G, Em ou A7
- **THEN** le premier doigté est respectivement `x02210`, `x32010`, `xx0232`, `022100`, `320003`, `022000` ou `x02020`

#### Scenario: Accord d'une tonalité sans forme ouverte
- **WHEN** le lecteur ouvre la bulle de C#m7
- **THEN** le premier doigté est une forme fermée usuelle (`x46454`), et non un mélange de cordes à vide et de cases éloignées

#### Scenario: Positions hautes en dernier
- **WHEN** le lecteur parcourt les doigtés de Am
- **THEN** le barré en case 5 (`577555`) vient après les doigtés de première position

### Requirement: Choix du doigté
La bulle SHALL permettre de parcourir les doigtés de l'accord (‹ et ›, avec « 2/6 » par exemple), jusqu'à 8 doigtés distincts. Un doigté qui n'est qu'un autre doigté avec des cordes en moins MUST être écarté quand l'autre est au moins aussi facile. Le dernier doigté affiché MUST être mémorisé dans le navigateur pour cet accord et proposé en premier partout sur le site.

#### Scenario: Choix mémorisé
- **WHEN** le lecteur passe au deuxième doigté de F, puis ouvre une autre chanson et touche F
- **THEN** la bulle s'ouvre sur ce deuxième doigté

#### Scenario: Doigtés distincts
- **WHEN** les doigtés de A sont proposés et que `x02220` en fait partie
- **THEN** `xxx220` n'est pas proposé

### Requirement: Barrés longs et cordes jouées
Le classement SHALL préférer un barré long (4 cordes ou plus) à peu de doigts aux formes à doigts écartés, aux petits barrés de 2 ou 3 cordes au milieu du manche et aux formes ouvertes à corde aiguë étouffée. Un doigté de 3 cordes étouffées ou plus MUST venir après tous les doigtés qui en étouffent moins, sauf pour un accord de puissance.

#### Scenario: Barré long plutôt que forme ouverte bizarre
- **WHEN** le lecteur ouvre la bulle de Gm7, Gm ou Cm
- **THEN** le premier doigté est le barré `353333`, `355333` ou `x35543`, dessiné avec son barré, avant les formes ouvertes à doigts écartés ou à corde aiguë étouffée (Gm `31003x`)

#### Scenario: Peu de cordes jouées
- **WHEN** le lecteur parcourt les doigtés de Am
- **THEN** `xxx210` vient après `x02210`, `577555` et les autres doigtés de 4 cordes jouées ou plus
