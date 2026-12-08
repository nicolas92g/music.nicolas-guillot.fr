// Doigtés d'accords de guitare, calculés à partir des notes de l'accord (pas de
// banque saisie à la main). Module pur, sans DOM : testé par node --test.
//
// 1. Le type d'accord (suffixe) donne ses intervalles indispensables et
//    facultatifs (table TYPES, écriture française comprise : « - » diminué,
//    « + » augmenté).
// 2. On cherche sur le manche, en accordage standard, par fenêtres de 4 cases,
//    les doigtés qui ne font sonner que des notes de l'accord, contiennent les
//    notes indispensables et ont la bonne note à la basse.
// 3. On place les doigts (barré de l'index, petits barrés) et on écarte ce
//    qu'une main ne peut pas jouer.
// 4. On classe par coût : position sur le manche d'abord, puis écart, doigts,
//    barré, cordes muettes.
import { parseChord } from "./transpose.js";

/** Accordage standard, de la corde la plus grave (mi) à la plus aiguë (mi). */
export const TUNING = [40, 45, 50, 55, 59, 64];
const STRINGS = TUNING.length;
const SPAN = 3; // écart maximal entre cases appuyées : 4 cases
const LAST_WINDOW = 12; // fenêtres 1–4 … 12–15
const MAX_FINGERS = 4;
export const MAX_VOICINGS = 8;
// Choix des doigtés proposés : au plus perZone par zone de « zone » cases
// (selon la case la plus basse), pour en proposer tout le long du manche.
export const SELECTION = { zone: 3, perZone: 3 };

// [suffixes (après normalisation), indispensables, facultatifs, options]
// Intervalles en demi-tons depuis la fondamentale.
const TYPES = [
  [["", "M", "maj"], [0, 4], [7]],
  [["m", "min"], [0, 3], [7]],
  [["5"], [0, 7], [], { power: true }],
  [["7"], [0, 4, 10], [7]],
  [["m7", "min7"], [0, 3, 10], [7]],
  [["maj7", "M7", "7M"], [0, 4, 11], [7]],
  [["mmaj7", "mM7", "m7M", "minmaj7"], [0, 3, 11], [7]],
  [["6"], [0, 4, 9], [7]],
  [["m6", "min6"], [0, 3, 9], [7]],
  [["69"], [0, 4, 9, 2], [7]],
  [["m69"], [0, 3, 9, 2], [7]],
  [["sus4", "sus", "4", "4-3"], [0, 5, 7], []],
  [["sus2", "2"], [0, 2, 7], []],
  [["7sus4", "7sus"], [0, 5, 10], [7]],
  [["7sus2"], [0, 2, 10], [7]],
  [["9sus4", "9sus"], [0, 5, 10, 2], [7]],
  [["add9", "add2"], [0, 4, 2], [7]],
  [["madd9", "madd2"], [0, 3, 2], [7]],
  [["add11", "add4"], [0, 4, 5], [7]],
  [["9"], [0, 4, 10, 2], [7]],
  [["m9", "min9"], [0, 3, 10, 2], [7]],
  [["maj9", "M9"], [0, 4, 11, 2], [7]],
  [["11"], [0, 10, 5], [7, 2, 4]],
  [["m11", "min11"], [0, 3, 10, 5], [7, 2]],
  [["13"], [0, 4, 10, 9], [7, 2, 5]],
  [["7b9", "7-9"], [0, 4, 10, 1], [7]],
  [["7#9", "7+9"], [0, 4, 10, 3], [7]],
  [["7#11"], [0, 4, 10, 6], [7, 2]],
  [["maj7#11"], [0, 4, 11, 6], [7, 2]],
  [["7b5", "7-5"], [0, 4, 6, 10], []],
  [["7#5", "7+5", "7+", "aug7", "+7"], [0, 4, 8, 10], []],
  [["dim", "°", "-"], [0, 3, 6], []],
  [["dim7", "°7", "7-"], [0, 3, 6, 9], [], { symmetric: true }],
  [["m7b5", "m7-5", "ø", "ø7"], [0, 3, 6, 10], []],
  [["aug", "+", "5+", "+5"], [0, 4, 8], [], { symmetric: true }],
];

const BY_SUFFIX = new Map();
for (const [names, required, optional, opts = {}] of TYPES) {
  for (const n of names) BY_SUFFIX.set(n, { required, optional, ...opts });
}

/** Nombre de types d'accords reconnus. */
export const TYPE_COUNT = TYPES.length;

/** Suffixes reconnus (normalisés), pour les tests et la banque. */
export function knownSuffixes() {
  return TYPES.map(([names]) => names[0]);
}

/** Retire parenthèses et virgules : « 7(b9) » → « 7b9 », « m(maj7) » → « mmaj7 ». */
export function normalizeSuffix(suffix) {
  return suffix.replace(/[(),]/g, "");
}

/**
 * Formule d'un accord américain : { root, bass, required, optional, power,
 * symmetric }, hauteurs 0 à 11 (bass à null sans basse indiquée). null si ce
 * n'est pas un accord ou si son type n'est pas dans la table.
 */
export function chordFormula(name) {
  const c = parseChord(name);
  if (!c) return null;
  const t = BY_SUFFIX.get(normalizeSuffix(c.suffix));
  if (!t) return null;
  const pc = (i) => (c.root + i) % 12;
  return {
    root: c.root,
    bass: c.bass,
    required: t.required.map(pc),
    optional: t.optional.map(pc),
    power: Boolean(t.power),
    symmetric: Boolean(t.symmetric) && c.bass === null,
  };
}

// --- Coût d'un doigté ----------------------------------------------------------

// Poids des critères de classement, réglés sur la base de référence (voir
// jstest/comparer.mjs) : le doigté de coût le plus faible vient en premier.
export const WEIGHTS = {
  position: 2, // case appuyée la plus basse : les positions basses d'abord
  fullBarre: -2.5, // barré de l'index sur 4 cordes ou plus (négatif : avantage)
  finger: 0.25, // par doigt
  span: 0.5, // × écart² entre cases appuyées
  muted: 2, // par corde étouffée
  treble: 0, // en plus, par corde aiguë étouffée
  inner: 2.5, // en plus, par corde étouffée au milieu
  openHigh: 7.5, // par corde à vide quand la position dépasse la 3e case
  openStretch: 3.25, // par corde à vide quand une case appuyée atteint la 4e
  missingOptional: 2.5, // par note facultative absente
  doubled: 1, // par note doublée (cordes jouées − notes distinctes)
  nonRootBass: 6.25, // basse qui n'est pas la fondamentale (accords symétriques)
  open: 0, // par corde à vide (négatif : avantage)
  stretch: 1, // par case d'écart de trop entre deux doigts voisins (Cm x31013)
  openMutedTop: 3, // cordes à vide avec la corde aiguë étouffée (Gm 31003x)
  spread: 1, // par corde à vide entre les cases d'une main de 4 doigts sans barré
  shortBarre: 3, // par petit barré (2 ou 3 cordes) hors du bord aigu (Am7 5322x3)
  merged: 4.75, // par petit barré imposé par le manque de doigts (x13332)
};

/** Vide le classement en cache (après un changement de WEIGHTS). */
export function clearCache() {
  ranked.clear();
}

function costOf(x) {
  const W = WEIGHTS;
  return (
    x.position * W.position +
    x.fullBarre * W.fullBarre +
    x.fingers * W.finger +
    x.span * x.span * W.span +
    x.muted * W.muted +
    x.treble * W.treble +
    x.inner * W.inner +
    x.openHigh * W.openHigh +
    x.openStretch * W.openStretch +
    x.missingOptional * W.missingOptional +
    x.doubled * W.doubled +
    x.nonRootBass * W.nonRootBass +
    x.open * W.open +
    x.merged * W.merged +
    x.shortBarre * W.shortBarre +
    x.spread * W.spread +
    x.openMutedTop * W.openMutedTop +
    x.stretch * W.stretch
  );
}

// --- Doigts et barrés -----------------------------------------------------------

/**
 * Place les doigts d'un doigté (cases absolues, -1 étouffée, 0 à vide).
 * Renvoie { fingers, barres, count } ou null si une main ne peut pas le jouer.
 * fingers : numéro de doigt par corde (0 : aucun) ; barres : { fret, from, to,
 * finger } (cordes de from à to, de la grave à l'aiguë).
 */
export function placeFingers(frets) {
  const r = handOf(frets);
  return r.reason ? null : r;
}

// Comme placeFingers, mais { reason } quand aucune main ne convient.
function handOf(frets) {
  const notes = [];
  for (let s = 0; s < STRINGS; s++) if (frets[s] > 0) notes.push({ s, f: frets[s] });
  const fingers = frets.map(() => 0);
  if (notes.length === 0) return { fingers, barres: [], count: 0, full: false, merged: 0, short: 0, stretch: 0 };
  const f0 = Math.min(...notes.map((n) => n.f));
  const lastSounding = frets.findLastIndex((f) => f >= 0);

  // Barré de l'index sur la case la plus basse : des cordes appuyées à f0, de
  // la plus grave à la plus aiguë, sans corde à vide ni étouffée entre elles.
  const atF0 = notes.filter((n) => n.f === f0);
  let indexBarre = null;
  if (atF0.length >= 2) {
    const from = atF0[0].s, to = atF0[atF0.length - 1].s;
    let ok = true;
    for (let s = from; s <= to; s++) if (frets[s] < f0) ok = false;
    if (ok) indexBarre = { fret: f0, from, to };
  }

  const attempt = (barre) => {
    // Unités : notes seules ou petits barrés (cordes voisines à la même case).
    let rest = barre ? notes.filter((n) => !(n.f === f0 && n.s >= barre.from && n.s <= barre.to)) : notes.slice();
    const units = rest.map((n) => ({ fret: n.f, from: n.s, to: n.s }));
    const available = MAX_FINGERS - (barre ? 1 : 0);
    // Trop de notes : un doigt couvre plusieurs cordes voisines à la même case
    // (annulaire du barré en forme de la : x13331).
    while (units.length > available) {
      let merged = false;
      for (let i = 0; i + 1 < units.length && !merged; i++) {
        for (let j = i + 1; j < units.length && !merged; j++) {
          const a = units[i], b = units[j];
          if (a.fret !== b.fret || b.from !== a.to + 1) continue;
          units.splice(i, 2, { fret: a.fret, from: a.from, to: b.to });
          merged = true;
        }
      }
      if (!merged) return { reason: "plus de 4 doigts" };
    }
    // Deux doigts à la même case, avec entre eux deux notes plus hautes, ou une
    // seule mais à 4 cordes d'écart : la main devrait se tordre (Fmaj7 102210,
    // Gm7 310031). Une seule, sur des cordes proches, passe (D xx0232).
    for (const a of units) {
      for (const b of units) {
        if (a === b || a.fret !== b.fret || b.from <= a.to) continue;
        let higher = 0;
        for (let s = a.to + 1; s < b.from; s++) if (frets[s] > a.fret) higher++;
        if (higher >= 2 || (higher === 1 && b.from - a.to >= 4)) return { reason: "doigts croisés" };
      }
    }
    units.sort((a, b) => a.fret - b.fret || a.from - b.from);
    if (crossesInFront(units, frets)) return { reason: "doigts croisés" };
    const numbers = assignFingers(units, barre ? { fret: f0 } : null);
    if (!numbers) return { reason: "doigts trop écartés" };
    const out = frets.map(() => 0);
    const barres = [];
    if (barre) {
      for (let s = barre.from; s <= barre.to; s++) if (frets[s] === f0) out[s] = 1;
      barres.push({ ...barre, finger: 1 });
    }
    units.forEach((u, i) => {
      const finger = numbers[i];
      for (let s = u.from; s <= u.to; s++) out[s] = finger;
      if (u.to > u.from) barres.push({ fret: u.fret, from: u.from, to: u.to, finger });
    });
    const merged = units.filter((u) => u.to > u.from).length;
    const count = units.length + (barre ? 1 : 0);
    // Doigts écartés : cases de plus que de doigts entre deux doigts voisins
    // (Cm x31013 : majeur case 1, annulaire case 3).
    const chain = (barre ? [{ fret: f0, n: 1 }] : []).concat(units.map((u, i) => ({ fret: u.fret, n: numbers[i] })));
    let stretch = 0;
    for (let i = 0; i + 1 < chain.length; i++) stretch += Math.max(0, chain[i + 1].fret - chain[i].fret - (chain[i + 1].n - chain[i].n));
    // Petit barré (2 ou 3 cordes) qui ne finit pas sur la corde aiguë jouée :
    // forme peu naturelle (Am7 5322x3) ; F xx3211 ou Dm7 xx0211 ne comptent pas.
    const short = barres.filter((b) => b.to - b.from <= 2 && b.to !== lastSounding).length;
    return { fingers: out, barres, count, full: Boolean(barre) && barre.to - barre.from >= 3, merged, short, stretch };
  };

  // Sans barré quand c'est possible, sauf le petit barré usuel : des cordes
  // voisines toutes à la case la plus basse, jusqu'à la corde aiguë jouée
  // (F xx3211, mais pas D xx0232).
  const miniBarre =
    indexBarre && indexBarre.to === lastSounding && atF0.length === indexBarre.to - indexBarre.from + 1;
  let reason = null;
  const ok = (r) => {
    if (r.reason) {
      // Le motif le plus précis l'emporte sur « plus de 4 doigts ».
      if (!reason || reason === "plus de 4 doigts") reason = r.reason;
      return null;
    }
    return r;
  };
  if (miniBarre) {
    const r = ok(attempt(indexBarre));
    if (r) return r;
  }
  const free = ok(attempt(null));
  const withBarre = indexBarre && (!free || free.merged > 0) ? ok(attempt(indexBarre)) : null;
  // Sans barré, des cordes écrasées par un même doigt faute de doigts : le
  // barré de l'index est plus naturel s'il en écrase moins (Fm7 131111).
  if (free && withBarre) {
    return withBarre.merged < free.merged || (withBarre.merged === free.merged && withBarre.count < free.count) ? withBarre : free;
  }
  return free || withBarre || { reason };
}

// Écart de cases au plus entre deux doigts (index 1 … auriculaire 4) : deux
// doigts voisins s'écartent de 2 cases, l'index et l'annulaire aussi.
const REACH = { 12: 2, 13: 2, 14: 3, 23: 2, 24: 2, 34: 2 };

/**
 * Numéros de doigts des unités (triées par case puis par corde), croissants ;
 * un doigt peut être sauté (index, majeur, auriculaire). Le barré de l'index,
 * s'il y en a un, prend le doigt 1 à sa case. null si deux doigts sont trop
 * écartés (Gmaj7 xx5477 : index case 4, annulaire case 7).
 */
function assignFingers(units, barre) {
  const first = barre ? 2 : 1;
  let best = null;
  let bestScore = Infinity;
  const pick = (i, next, chosen) => {
    if (i === units.length) {
      if (!reachOk(units, chosen, barre)) return;
      // Préférence : doigts voisins pour des cases voisines, puis les plus petits numéros.
      let score = 0;
      for (let k = 0; k + 1 < chosen.length; k++) {
        score += Math.abs(units[k + 1].fret - units[k].fret - (chosen[k + 1] - chosen[k])) * 10;
      }
      score += chosen.reduce((a, b) => a + b, 0);
      if (score < bestScore) {
        bestScore = score;
        best = chosen.slice();
      }
      return;
    }
    for (let n = next; n <= MAX_FINGERS - (units.length - 1 - i); n++) {
      chosen.push(n);
      pick(i + 1, n + 1, chosen);
      chosen.pop();
    }
  };
  pick(0, first, []);
  return best;
}

function reachOk(units, numbers, barre) {
  const all = units.map((u, i) => ({ fret: u.fret, n: numbers[i] }));
  if (barre) all.push({ fret: barre.fret, n: 1 });
  for (const a of all) {
    for (const b of all) {
      if (a.n < b.n && Math.abs(b.fret - a.fret) > REACH[a.n * 10 + b.n]) return false;
    }
  }
  return true;
}

/**
 * Un doigt d'une case haute coincé entre deux groupes : côté aigu, deux doigts
 * posés une case plus bas sur des cordes voisines ; côté grave, une case plus
 * basse encore appuyée (index ou barré). Il doit passer devant les premiers
 * sans place pour la main (Gmaj7 354433 et 3544xx : auriculaire case 5 sur la,
 * majeur et annulaire case 4 sur ré et sol, index case 3 sur mi). Sans rien
 * côté grave, la main tourne (C6 x32210, E/G 322100).
 */
function crossesInFront(units, frets) {
  for (const hi of units) {
    const behind = units.filter((u) => u.fret === hi.fret - 1 && u.from > hi.to && u.to - hi.to <= 2);
    if (behind.length < 2) continue;
    let bassSide = false;
    for (let s = 0; s < hi.from; s++) if (frets[s] > 0 && frets[s] < hi.fret) bassSide = true;
    if (bassSide) return true;
  }
  return false;
}

// --- Recherche ----------------------------------------------------------------

/** Tablature compacte : « x02210 » ; avec des espaces dès qu'une case dépasse 9. */
export function tab(frets) {
  const parts = frets.map((f) => (f < 0 ? "x" : String(f)));
  return frets.some((f) => f > 9) ? parts.join(" ") : parts.join("");
}

/** Lit une tablature compacte (« x02210 » ou « x 10 12 12 11 x »). */
export function parseTab(t) {
  const parts = t.includes(" ") ? t.split(" ") : [...t];
  return parts.map((p) => (p === "x" ? -1 : Number(p)));
}

/**
 * Évalue un doigté pour une formule : { ok: true, voicing } ou { ok: false,
 * reason } avec la règle qui l'écarte (utile au rapport de comparaison).
 */
export function evaluate(frets, f) {
  const allowed = new Set([...f.required, ...f.optional]);
  if (f.bass !== null) allowed.add(f.bass);
  const first = frets.findIndex((x) => x >= 0);
  if (first < 0) return { ok: false, reason: "aucune corde jouée" };
  const last = frets.findLastIndex((x) => x >= 0);
  if (frets.some((x) => x > LAST_WINDOW + SPAN)) return { ok: false, reason: "case trop haute" };
  const pcs = frets.map((x, s) => (x < 0 ? null : (TUNING[s] + x) % 12));
  if (pcs.some((p) => p !== null && !allowed.has(p))) return { ok: false, reason: "note hors de l'accord" };
  for (const p of f.required) if (!pcs.includes(p)) return { ok: false, reason: "note indispensable absente" };
  if (f.bass !== null && !pcs.includes(f.bass)) return { ok: false, reason: "basse absente" };
  const low = pcs[first];
  const bassOk = f.bass !== null ? low === f.bass : f.symmetric ? f.required.includes(low) : low === f.root;
  if (!bassOk) return { ok: false, reason: "basse qui n'est pas la fondamentale" };
  const innerMuted = [];
  for (let s = first + 1; s < last; s++) if (frets[s] < 0) innerMuted.push(s);
  const inner = innerMuted.length;
  if (inner > 1) return { ok: false, reason: "plusieurs cordes étouffées au milieu" };
  // Étouffée par le doigt de la corde grave voisine : elle doit être appuyée.
  if (inner === 1 && frets[innerMuted[0] - 1] <= 0) return { ok: false, reason: "corde étouffée sans doigt voisin" };
  const sounding = frets.filter((x) => x >= 0).length;
  if (sounding < (f.power ? 2 : 3)) return { ok: false, reason: "trop peu de cordes jouées" };
  const fretted = frets.filter((x) => x > 0);
  const position = fretted.length ? Math.min(...fretted) : 0;
  const span = fretted.length ? Math.max(...fretted) - position : 0;
  if (span > SPAN) return { ok: false, reason: "écart trop grand" };
  const hand = handOf(frets);
  if (hand.reason) return { ok: false, reason: hand.reason };

  const muted = STRINGS - sounding;
  const treble = STRINGS - 1 - last;
  const open = frets.filter((x) => x === 0).length;
  const missingOptional = f.optional.filter((p) => !pcs.includes(p)).length;
  const maxFret = fretted.length ? Math.max(...fretted) : 0;
  // Main écartelée : 4 doigts sans barré, avec des cordes à vide entre les cases
  // appuyées (Gm 310033, Cm x31013) ; le barré équivalent est plus simple.
  const firstFretted = frets.findIndex((x) => x > 0);
  const lastFretted = frets.findLastIndex((x) => x > 0);
  let openInside = 0;
  for (let s = firstFretted + 1; s < lastFretted; s++) if (frets[s] === 0) openInside++;
  const spread = hand.count === 4 && !hand.barres.some((b) => b.finger === 1) ? openInside : 0;
  const features = {
    position,
    fullBarre: hand.full ? 1 : 0,
    shortBarre: hand.short,
    spread,
    openMutedTop: open > 0 && treble > 0 ? 1 : 0,
    stretch: hand.stretch,
    fingers: hand.count,
    span,
    muted,
    treble,
    inner,
    openHigh: position > 3 ? open : 0,
    openStretch: maxFret >= 4 ? open : 0,
    missingOptional,
    doubled: sounding - new Set(pcs.filter((p) => p !== null)).size,
    nonRootBass: low === f.root || f.bass !== null ? 0 : 1,
    open,
    merged: hand.merged,
  };
  return {
    ok: true,
    voicing: { frets: frets.slice(), fingers: hand.fingers, barres: hand.barres, position, features, cost: costOf(features), tab: tab(frets) },
  };
}

// Tous les doigtés jouables d'une formule, sans doublons, non classés.
function search(f) {
  const allowed = new Set([...f.required, ...f.optional]);
  if (f.bass !== null) allowed.add(f.bass);
  const found = new Map();
  const frets = new Array(STRINGS);
  const bassOk = (p) => (f.bass !== null ? p === f.bass : f.symmetric ? f.required.includes(p) : p === f.root);
  for (let w = 1; w <= LAST_WINDOW; w++) {
    const choices = TUNING.map((open) =>
      [-1, 0, w, w + 1, w + 2, w + 3].filter((x) => x < 0 || allowed.has((open + x) % 12)));
    // Clé numérique (cases + 1 en base 17) : les fenêtres se chevauchent.
    // started : une corde plus grave sonne déjà ; sinon la corde jouée doit
    // porter la note de basse (élagage).
    const walk = (s, key, started) => {
      if (s === STRINGS) {
        if (!started || found.has(key)) return;
        const r = evaluate(frets, f);
        found.set(key, r.ok ? r.voicing : null);
        return;
      }
      for (const x of choices[s]) {
        if (!started && x >= 0 && !bassOk((TUNING[s] + x) % 12)) continue;
        frets[s] = x;
        walk(s + 1, key * 17 + x + 1, started || x >= 0);
      }
    };
    walk(0, 0, false);
  }
  return [...found.values()].filter(Boolean);
}

const FEW_STRINGS_MUTED = 3;
const candidates = new Map(); // nom -> doigtés jouables (ne dépend pas des poids)
const ranked = new Map(); // nom -> doigtés classés

/**
 * Tous les doigtés jouables d'un accord, du plus simple au plus difficile,
 * sans ceux qui ne sont qu'un autre doigté avec des cordes en moins, quand
 * cet autre ne coûte pas plus et ne demande aucun doigt de plus.
 */
export function allVoicings(name) {
  if (ranked.has(name)) return ranked.get(name);
  const f = chordFormula(name);
  if (!candidates.has(name)) candidates.set(name, f ? search(f) : []);
  const all = candidates.get(name);
  for (const v of all) v.cost = costOf(v.features);
  // a n'est que b avec des cordes en moins, et b ne demande aucun doigt de
  // plus (cordes ajoutées à vide ou sous un barré déjà posé) : a est retiré.
  const subset = (a, b) =>
    a !== b && b.cost <= a.cost && b.features.fingers <= a.features.fingers && a.frets.every((x, s) => x < 0 || x === b.frets[s]);
  // 3 cordes étouffées ou plus : après tous les doigtés plus pleins, quel que
  // soit leur coût (sauf les accords de puissance, joués sur 2 ou 3 cordes).
  const sparse = (v) => (!f.power && v.features.muted >= FEW_STRINGS_MUTED ? 1 : 0);
  const list = all
    .filter((v) => !all.some((o) => subset(v, o)))
    .sort((a, b) => sparse(a) - sparse(b) || a.cost - b.cost || (a.tab < b.tab ? -1 : a.tab > b.tab ? 1 : 0));
  ranked.set(name, list);
  return list;
}

/**
 * Doigtés proposés pour un accord américain (« Am », « Bb7/D ») : au plus
 * MAX_VOICINGS, répartis sur le manche (SELECTION). Liste vide si le type est
 * inconnu ou si aucun doigté n'est jouable.
 */
export function voicings(name, max = MAX_VOICINGS) {
  const out = [];
  const perZone = new Map();
  for (const v of allVoicings(name)) {
    // Variante d'un doigté déjà retenu (même position, une seule corde change) :
    // pas proposée, pour offrir des doigtés vraiment différents.
    if (out.some((u) => u.position === v.position && u.frets.filter((x, s) => x !== v.frets[s]).length <= 1)) continue;
    const z = Math.floor(Math.max(0, v.position - 1) / SELECTION.zone);
    const n = perZone.get(z) || 0;
    if (n >= SELECTION.perZone) continue;
    perZone.set(z, n + 1);
    out.push(v);
    if (out.length === max) break;
  }
  return out;
}
