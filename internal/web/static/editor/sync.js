// Synchronisation des sections : rappels du refrain entre les couplets, et
// report des accords du premier couplet sur les suivants. Logique pure
// (node --test), appliquée au modèle de model.js.
//
// Couplets : un accord d'un couplet suivant peut être « corrigé » (fixed) :
// l'administrateur l'a placé à la main. Ce drapeau n'est pas écrit dans le
// fichier : à l'ouverture, un accord qui n'est pas là où l'algorithme le
// mettrait est une correction (markCorrections). À chaque synchronisation,
// les accords de chaque ligne sont rapprochés de ceux de la même ligne du
// premier couplet par leur nom (plus longue sous-suite commune) : un accord
// corrigé garde sa place, tant que l'accord correspondant du premier couplet
// existe toujours sous le même nom ; tous les autres sont replacés.

import { syllables } from "./syllables.js";
import { serialize } from "./model.js";

// --- Couplets ------------------------------------------------------------------------

/** Sections couplets du modèle, dans l'ordre. */
export const verses = (model) => model.items.filter((i) => i.type === "section" && i.kind === "verse");

/** Lignes de paroles d'une section (sans commentaires ni lignes vides). */
export const lyricLines = (section) => section.lines.filter((l) => l.type === "lyrics");

/** Rang de la syllabe qui porte la position pos (0 si avant la première). */
function rankOf(starts, pos) {
  let r = 0;
  starts.forEach((s, k) => { if (s <= pos) r = k; });
  return r;
}

/**
 * Positions automatiques, dans text, des accords de la ligne de référence
 * ref : chaque accord va sur la syllabe de même rang, ou sur la dernière si
 * la ligne est trop courte (short).
 */
export function autoPositions(ref, text) {
  const refStarts = syllables(ref.text);
  const starts = syllables(text);
  let short = false;
  const positions = ref.chords.map((c) => {
    if (starts.length === 0) { short = true; return 0; }
    const r = refStarts.length === 0 ? 0 : rankOf(refStarts, c.pos);
    if (r >= starts.length) { short = true; return starts[starts.length - 1]; }
    return starts[r];
  });
  return { positions, short };
}

/** Plus longue sous-suite commune entre deux listes de noms : paires [i, j]. */
function lcs(a, b) {
  const n = a.length, m = b.length;
  const t = Array.from({ length: n + 1 }, () => new Array(m + 1).fill(0));
  for (let i = n - 1; i >= 0; i--)
    for (let j = m - 1; j >= 0; j--)
      t[i][j] = a[i] === b[j] ? t[i + 1][j + 1] + 1 : Math.max(t[i + 1][j], t[i][j + 1]);
  const pairs = [];
  for (let i = 0, j = 0; i < n && j < m; ) {
    if (a[i] === b[j]) { pairs.push([i, j]); i++; j++; }
    else if (t[i + 1][j] >= t[i][j + 1]) i++;
    else j++;
  }
  return pairs;
}

/**
 * Marque comme corrigés (fixed) les accords des couplets suivants qui ne sont
 * pas à la position automatique. À appeler à l'ouverture d'une chanson dont
 * les couplets sont synchronisés. Modifie le modèle en place.
 */
export function markCorrections(model) {
  const [first, ...others] = verses(model);
  if (!first) return;
  const refs = lyricLines(first);
  for (const v of others) {
    lyricLines(v).forEach((line, i) => {
      const ref = refs[i];
      if (!ref) return;
      const { positions } = autoPositions(ref, line.text);
      const pairs = lcs(ref.chords.map((c) => c.name), line.chords.map((c) => c.name));
      for (const [ri, li] of pairs) if (line.chords[li].pos !== positions[ri]) line.chords[li].fixed = true;
    });
  }
}

/**
 * Reporte les accords du premier couplet sur les suivants. Modifie le modèle
 * en place et renvoie les lignes à vérifier :
 * [{ verse (1 = premier couplet), line (1 = première), reason: "courte" | "en plus" }].
 */
export function syncVerses(model) {
  const flagged = [];
  const [first, ...others] = verses(model);
  if (!first) return flagged;
  const refs = lyricLines(first);
  others.forEach((v, k) => {
    lyricLines(v).forEach((line, i) => {
      const ref = refs[i];
      if (!ref) {
        if (line.chords.length > 0 || line.text.trim() !== "") flagged.push({ verse: k + 2, line: i + 1, reason: "en plus" });
        line.chords = [];
        return;
      }
      const { positions, short } = autoPositions(ref, line.text);
      if (short && ref.chords.length > 0) flagged.push({ verse: k + 2, line: i + 1, reason: "courte" });
      const kept = new Map(); // rang dans ref -> accord corrigé conservé
      for (const [ri, li] of lcs(ref.chords.map((c) => c.name), line.chords.map((c) => c.name))) {
        if (line.chords[li].fixed) kept.set(ri, line.chords[li]);
      }
      line.chords = ref.chords
        .map((c, ri) => kept.has(ri) ? { name: c.name, pos: kept.get(ri).pos, fixed: true } : { name: c.name, pos: positions[ri] })
        .sort((a, b) => a.pos - b.pos);
    });
  });
  return flagged;
}

/**
 * Vrai si activer la synchronisation des couplets changerait des accords
 * (et demande donc une confirmation) : les corrections ne comptent pas, à
 * l'activation tout est replacé.
 */
export function versesWouldChange(model) {
  const probe = JSON.parse(JSON.stringify(model));
  for (const v of verses(probe)) for (const l of lyricLines(v)) for (const c of l.chords) delete c.fixed;
  const before = serialize(probe);
  syncVerses(probe);
  return serialize(probe) !== before;
}

/** Retire les marques de correction (à la désactivation de l'option). */
export function clearCorrections(model) {
  for (const v of verses(model)) for (const l of lyricLines(v)) for (const c of l.chords) delete c.fixed;
}

// --- Refrains ------------------------------------------------------------------------

const isChorus = (i) => i.type === "section" && i.kind === "chorus";
const isVerse = (i) => i.type === "section" && i.kind === "verse";

/** Texte d'une section, pour comparer deux refrains. */
const sectionText = (s) => serialize({ meta: { styles: [] }, items: [{ ...s, label: "" }] });

/**
 * Refrains complets autres que le premier, dont le texte diffère du premier :
 * leur remplacement par un rappel demande une confirmation.
 */
export function differentChoruses(model) {
  const choruses = model.items.filter(isChorus);
  if (choruses.length < 2) return [];
  const ref = sectionText(choruses[0]);
  return choruses.slice(1).filter((c) => sectionText(c) !== ref);
}

/**
 * Applique la synchronisation des refrains : le premier refrain reste écrit,
 * les autres deviennent des rappels {chorus} (leur libellé est conservé), et
 * un rappel est ajouté après chaque couplet qui n'est pas déjà suivi d'un
 * refrain ou d'un rappel. Sans refrain, rien ne change. Modifie le modèle en
 * place et renvoie vrai si un refrain existe.
 */
export function syncChoruses(model) {
  const firstIndex = model.items.findIndex(isChorus);
  if (firstIndex < 0) return false;
  const items = model.items.map((it, i) => (isChorus(it) && i !== firstIndex ? { type: "recall", label: it.label } : it));
  const out = [];
  items.forEach((it, i) => {
    out.push(it);
    if (!isVerse(it)) return;
    let n = i + 1;
    while (n < items.length && items[n].type === "raw") n++; // lignes brutes : transparentes
    const next = items[n];
    if (!next || !(isChorus(next) || next.type === "recall")) out.push({ type: "recall", label: "" });
  });
  model.items = out;
  return true;
}
