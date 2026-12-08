// Écrit la banque d'accords calculée, pour la relire :
//
//   node internal/web/jstest/banque.mjs            12 notes × tous les types
//   node internal/web/jstest/banque.mjs Am C7 D/F#  accords choisis
//
// Pour chaque doigté : tablature, doigts (1 index … 4 auriculaire, · aucun),
// barrés, notes de la corde grave à l'aiguë.
import { TUNING, knownSuffixes, voicings } from "../static/accords.js";

const NAMES = ["C", "C#", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"];
const note = (p) => NAMES[p];
const roots = NAMES;
const chords = process.argv.length > 2 ? process.argv.slice(2) : roots.flatMap((r) => knownSuffixes().map((s) => r + s));

for (const name of chords) {
  const list = voicings(name);
  console.log(`${name}${list.length ? "" : " : doigté non disponible"}`);
  for (const v of list) {
    const fingers = v.fingers.map((f, s) => (v.frets[s] > 0 ? String(f) : "·")).join("");
    const barres = v.barres.map((b) => `barré ${b.finger} case ${b.fret} cordes ${b.from + 1}-${b.to + 1}`).join(", ");
    const notes = v.frets.map((x, s) => (x < 0 ? "x" : note((TUNING[s] + x) % 12))).join(" ");
    console.log(`  ${v.tab.padEnd(18)} doigts ${fingers}  ${notes.padEnd(18)} ${barres}`);
  }
}
