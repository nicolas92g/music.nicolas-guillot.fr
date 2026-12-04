// Transposition d'accords : logique pure, sans accès au DOM, testable avec
// `node --test`. Deux notations : anglo-saxonne (C D E…) et française
// (Do Ré Mi…), détectée une fois pour toute la chanson.

const NOTATIONS = {
  en: {
    root: /^([A-G])([#b]?)/,
    pitch: { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 },
    sharps: ["C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"],
    flats: ["C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"],
  },
  fr: {
    root: /^(Do|Ré|Re|Mi|Fa|Sol|La|Si)([#b]?)/,
    pitch: { Do: 0, "Ré": 2, Re: 2, Mi: 4, Fa: 5, Sol: 7, La: 9, Si: 11 },
    sharps: ["Do", "Do#", "Ré", "Ré#", "Mi", "Fa", "Fa#", "Sol", "Sol#", "La", "La#", "Si"],
    flats: ["Do", "Réb", "Ré", "Mib", "Mi", "Fa", "Solb", "Sol", "Lab", "La", "Sib", "Si"],
  },
};

// Un accord ne pouvant être que français : Ré, Mi, Sol, La, Si, ou Do / Fa
// suivis d'une altération, de « m », d'un caractère autre qu'une minuscule,
// ou de rien (« Fadd9 » et « Faug » restent anglo-saxons).
const FRENCH_ONLY = /^(?:Ré|Re|Mi|Sol|La|Si|(?:Do|Fa)(?:[#bm]|[^a-z]|$))/;

/** Renvoie "fr" si au moins un accord est sans ambiguïté français, sinon "en". */
export function detectNotation(chords) {
  for (const c of chords) if (c && FRENCH_ONLY.test(c)) return "fr";
  return "en";
}

function toPitch(n, name, accidental) {
  let p = n.pitch[name] ?? n.pitch[name[0].toUpperCase() + name.slice(1).toLowerCase()];
  if (accidental === "#") p += 1;
  if (accidental === "b") p -= 1;
  return (p + 12) % 12;
}

/**
 * Analyse un accord en { root, flat, rest, bass, bassStyle }. La basse peut
 * s'écrire « /E » ou « (e) » (« Dom(sol) »). Renvoie null si l'accord ne
 * commence pas par une note de la notation donnée.
 */
export function parseChord(chord, notation = "en") {
  const n = NOTATIONS[notation];
  const m = n.root.exec(chord);
  if (!m) return null;
  let rest = chord.slice(m[0].length);
  let flat = m[2] === "b";
  let bass = null;
  let bassStyle = null;
  const names = Object.keys(n.pitch).join("|");
  const slash = new RegExp(`/(${names})([#b]?)$`, "u").exec(rest);
  const paren = new RegExp(`\\((${names})([#b]?)\\)$`, "iu").exec(rest);
  const b = slash || paren;
  if (b) {
    bass = toPitch(n, b[1], b[2]);
    bassStyle = slash ? "/" : "()";
    flat = flat || b[2] === "b";
    rest = rest.slice(0, b.index);
  }
  return { root: toPitch(n, m[1], m[2]), flat, rest, bass, bassStyle };
}

/** Ramène un décalage dans l'intervalle -11..+11 (un tour complet donne 0). */
export function normalizeOffset(n) {
  const r = n % 12;
  return r === 0 ? 0 : r; // évite -0
}

/**
 * Transpose un accord de `steps` demi-tons, dans la notation donnée. Un
 * accord écrit avec un bémol reste en bémols, tout autre accord passe en
 * dièses. Un accord non reconnu (« N.C. », « x »…) est renvoyé tel quel.
 */
export function transposeChord(chord, steps, notation = "en") {
  const s = normalizeOffset(steps);
  if (s === 0) return chord;
  const c = parseChord(chord, notation);
  if (!c) return chord;
  const n = NOTATIONS[notation];
  const names = c.flat ? n.flats : n.sharps;
  const shift = (p) => names[(p + s + 12) % 12];
  let out = shift(c.root) + c.rest;
  if (c.bassStyle === "/") out += "/" + shift(c.bass);
  if (c.bassStyle === "()") out += "(" + shift(c.bass).toLowerCase() + ")";
  return out;
}
