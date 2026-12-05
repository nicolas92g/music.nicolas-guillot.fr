// Accords : analyse, transposition et traduction. Logique pure, sans accès au
// DOM, testable avec `node --test`.
//
// Les fichiers n'utilisent qu'une notation, la notation américaine (« Gm »,
// « Bb4-3 », « C/E »). Pour afficher un accord, on enchaîne toujours trois
// étapes, dans cet ordre :
//
//   1. analyser l'accord canonique   (parseChord)
//   2. le TRANSPOSER                 (transposeChord, toujours depuis l'original)
//   3. le TRADUIRE                   (translateChord : américain ou français)
//
// La grammaire est écrite aussi en Go (internal/chordpro/chord.go) ; les deux
// sont vérifiées par testdata/chords.json.

const PITCH = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };

// Une note, un suffixe à vocabulaire fermé (jamais de notes : seulement des
// intervalles), une basse « /note » facultative. Le vocabulaire fermé rejette
// « Fa », « Dom », « Solm »… au lieu de les lire comme F + « a » ou D + « om ».
const CHORD = /^([A-G])([#b]?)((?:min|maj|dim|aug|sus|add|m|M|\+|-|°|ø|[0-9]|#|b|\(|\)|,)*)(?:\/([A-G])([#b]?))?$/u;
const KEY = /^([A-G])([#b]?)(m?)$/u;

// Écriture d'une hauteur (0 à 11).
// - Avec une tonalité : famille dièses ou bémols de la tonalité d'arrivée.
const SHARPS = ["C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"];
const FLATS = ["C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"];
// - Sans tonalité : table fixe, par accord majeur ou mineur.
const MAJOR_TABLE = ["C", "Db", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"];
const MINOR_TABLE = ["C", "C#", "D", "Eb", "E", "F", "F#", "G", "G#", "A", "Bb", "B"];

// Tonalités à bémols, par hauteur de la tonique : F Bb Eb Ab Db en majeur,
// D G C F Bb Eb en mineur. Toute autre tonalité, F# majeur compris, est à dièses.
const FLAT_MAJOR_KEYS = new Set([5, 10, 3, 8, 1]);
const FLAT_MINOR_KEYS = new Set([2, 7, 0, 5, 10, 3]);

const FRENCH = { C: "Do", D: "Ré", E: "Mi", F: "Fa", G: "Sol", A: "La", B: "Si" };

function pitchOf(letter, accidental) {
  let p = PITCH[letter];
  if (accidental === "#") p += 1;
  if (accidental === "b") p -= 1;
  return (p + 12) % 12;
}

/**
 * Analyse un accord canonique en { root, suffix, minor, bass } (hauteurs 0 à
 * 11, `bass` à null s'il n'y en a pas). Renvoie null pour tout ce qui n'est
 * pas un accord : « N.C. », une écriture invalide, une écriture française.
 */
export function parseChord(chord) {
  const m = CHORD.exec(chord);
  if (!m) return null;
  const suffix = m[3];
  return {
    root: pitchOf(m[1], m[2]),
    suffix,
    // Mineur : le suffixe commence par « m » sans être « maj » (« min » compris).
    minor: suffix.startsWith("m") && !suffix.startsWith("maj"),
    bass: m[4] ? pitchOf(m[4], m[5]) : null,
  };
}

/** Analyse une tonalité canonique en { pitch, minor }, ou null. */
export function parseKey(key) {
  const m = KEY.exec(key);
  return m ? { pitch: pitchOf(m[1], m[2]), minor: m[3] === "m" } : null;
}

/** Ramène un décalage dans l'intervalle -11..+11 (un tour complet donne 0). */
export function normalizeOffset(n) {
  const r = n % 12;
  return r === 0 ? 0 : r; // évite -0
}

function isFlatKey(pitch, minor) {
  return (minor ? FLAT_MINOR_KEYS : FLAT_MAJOR_KEYS).has(pitch);
}

/** Écriture de la tonalité d'arrivée : table fixe selon le mode. */
function keyName(pitch, minor) {
  return minor ? MINOR_TABLE[pitch] + "m" : MAJOR_TABLE[pitch];
}

/**
 * Transpose un accord canonique de `steps` demi-tons et le renvoie en
 * notation canonique. Les notes altérées s'écrivent :
 * - si `key` (la tonalité déclarée) est valide : avec des bémols si la
 *   tonalité d'arrivée est à bémols, avec des dièses sinon ;
 * - sinon : selon la table fixe (majeurs Db Eb F# Ab Bb, mineurs C#m Ebm F#m
 *   G#m Bbm, basse selon la table des majeurs).
 * À décalage nul, ou pour ce qui n'est pas un accord (« N.C. », écriture
 * invalide), l'écriture d'origine est renvoyée telle quelle.
 */
export function transposeChord(chord, steps, key = null) {
  const s = normalizeOffset(steps);
  if (s === 0) return chord;
  const c = parseChord(chord);
  if (!c) return chord;
  const k = key ? parseKey(key) : null;
  let rootNames = c.minor ? MINOR_TABLE : MAJOR_TABLE;
  let bassNames = MAJOR_TABLE;
  if (k) {
    const flat = isFlatKey((k.pitch + s + 12) % 12, k.minor);
    rootNames = bassNames = flat ? FLATS : SHARPS;
  }
  let out = rootNames[(c.root + s + 12) % 12] + c.suffix;
  if (c.bass !== null) out += "/" + bassNames[(c.bass + s + 12) % 12];
  return out;
}

/** Transpose une tonalité canonique ; une tonalité invalide est renvoyée telle quelle. */
export function transposeKey(key, steps) {
  const s = normalizeOffset(steps);
  if (s === 0) return key;
  const k = parseKey(key);
  if (!k) return key;
  return keyName((k.pitch + s + 12) % 12, k.minor);
}

// --- Traduction ------------------------------------------------------------------

function frenchNote(name) {
  return FRENCH[name[0]] + name.slice(1);
}

/**
 * Traduit un accord canonique dans la notation d'affichage : "us" (inchangé)
 * ou "fr" (Do, Ré, Mi, Fa, Sol, La, Si ; suffixe conservé, mineur en « m »
 * collé, basse « /Sol »). Ce qui n'est pas un accord est renvoyé tel quel.
 */
export function translateChord(chord, notation) {
  if (notation !== "fr") return chord;
  const m = CHORD.exec(chord);
  if (!m) return chord;
  let out = frenchNote(m[1] + m[2]) + m[3];
  if (m[4]) out += "/" + frenchNote(m[4] + m[5]);
  return out;
}

/** Traduit une tonalité canonique (« F#m » donne « Fa#m » en français). */
export function translateKey(key, notation) {
  if (notation !== "fr") return key;
  const m = KEY.exec(key);
  return m ? frenchNote(m[1] + m[2]) + m[3] : key;
}

// Notation française vers américaine (même grammaire que FrenchToUS en Go) :
// note, suffixe, basse facultative « /Note » ou « (note) ».
const FRENCH_CHORD = /^(Do|Ré|Re|Mi|Fa|Sol|La|Si)([#b]?)(.*?)(?:\/(Do|Ré|Re|Mi|Fa|Sol|La|Si)([#b]?)|\((do|ré|re|mi|fa|sol|la|si)([#b]?)\))?$/u;
const FRENCH_TO_LETTER = { do: "C", ré: "D", re: "D", mi: "E", fa: "F", sol: "G", la: "A", si: "B" };

/**
 * Convertit un accord français (« Solm », « Sib4-3 », « Dom(sol) ») en
 * notation américaine, ou renvoie null si ce n'en est pas un.
 */
export function frenchToUS(s) {
  const m = FRENCH_CHORD.exec(s);
  if (!m) return null;
  let out = FRENCH_TO_LETTER[m[1].toLowerCase()] + m[2] + m[3];
  if (m[4]) out += "/" + FRENCH_TO_LETTER[m[4].toLowerCase()] + m[5];
  else if (m[6]) out += "/" + FRENCH_TO_LETTER[m[6]] + m[7];
  return parseChord(out) ? out : null;
}

/**
 * Accord saisi par l'utilisateur, en notation américaine ou française, vers
 * l'écriture canonique des fichiers (américaine). La première lettre est
 * mise en majuscule (« sol », « am » sont acceptés). Renvoie null si la saisie
 * n'est pas un accord.
 */
export function toUS(input) {
  const s = String(input).trim();
  if (s === "") return null;
  const capital = s[0].toUpperCase() + s.slice(1);
  for (const c of [s, capital]) {
    if (parseChord(c)) return c;
    const us = frenchToUS(c);
    if (us) return us;
  }
  return null;
}
