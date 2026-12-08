// Schéma d'un doigté de guitare : géométrie du dessin (fonction pure, testée
// par node --test) et description en texte pour les lecteurs d'écran. Le
// dessin SVG lui-même est fait par doigte.js.
import { TUNING } from "./accords.js";

export const FRETS_SHOWN = 5;
const LEFT = 24; // place du « 5 fr »
const TOP = 26; // place des ○ et ×
const STRING_GAP = 16;
const FRET_GAP = 22;
export const WIDTH = LEFT + STRING_GAP * (TUNING.length - 1) + 16;
export const HEIGHT = TOP + FRET_GAP * FRETS_SHOWN + 8;
export const DOT_R = 7;

const x = (s) => LEFT + s * STRING_GAP;

/**
 * Géométrie du schéma d'un doigté ({ frets, fingers, barres }) :
 * - start : première case dessinée (1 : le sillet est dessiné) ;
 * - nut : sillet épais ; label : « 5 fr » quand le schéma ne commence pas à 1 ;
 * - strings, frets : lignes { x1, y1, x2, y2 } ;
 * - markers : { x, y, kind: "open" | "muted" } au-dessus des cordes ;
 * - barres : { x, y, width, height, finger, tx, ty } ;
 * - dots : { x, y, finger } (cases appuyées hors barré).
 */
export function layout(v) {
  const fretted = v.frets.filter((f) => f > 0);
  const max = fretted.length ? Math.max(...fretted) : 0;
  const min = fretted.length ? Math.min(...fretted) : 0;
  const start = max <= FRETS_SHOWN ? 1 : min;
  const y = (fret) => TOP + (fret - start + 0.5) * FRET_GAP;
  const bottom = TOP + FRETS_SHOWN * FRET_GAP;

  const strings = TUNING.map((_, s) => ({ x1: x(s), y1: TOP, x2: x(s), y2: bottom }));
  const frets = [];
  for (let i = 0; i <= FRETS_SHOWN; i++) {
    frets.push({ x1: x(0), y1: TOP + i * FRET_GAP, x2: x(TUNING.length - 1), y2: TOP + i * FRET_GAP });
  }
  const markers = [];
  v.frets.forEach((f, s) => {
    if (f === 0) markers.push({ x: x(s), y: TOP - 10, kind: "open" });
    else if (f < 0) markers.push({ x: x(s), y: TOP - 10, kind: "muted" });
  });

  const inBarre = new Set();
  const barres = v.barres.map((b) => {
    for (let s = b.from; s <= b.to; s++) if (v.frets[s] === b.fret) inBarre.add(s);
    const left = x(b.from) - DOT_R;
    const width = x(b.to) - x(b.from) + 2 * DOT_R;
    return { x: left, y: y(b.fret) - DOT_R, width, height: 2 * DOT_R, finger: b.finger, tx: left + width / 2, ty: y(b.fret) };
  });
  const dots = [];
  v.frets.forEach((f, s) => {
    if (f > 0 && !inBarre.has(s)) dots.push({ x: x(s), y: y(f), finger: v.fingers[s] });
  });

  return {
    width: WIDTH,
    height: HEIGHT,
    start,
    nut: start === 1,
    label: start === 1 ? null : { text: `${start} fr`, x: LEFT - 9, y: y(start) },
    strings,
    frets,
    markers,
    barres,
    dots,
  };
}

const STRING_NAMES = ["mi grave", "la", "ré", "sol", "si", "mi aigu"];
const FINGER_NAMES = ["", "index", "majeur", "annulaire", "auriculaire"];

/** Description du doigté corde par corde, pour aria-label. */
export function describe(name, v) {
  const parts = v.frets.map((f, s) => {
    if (f < 0) return `${STRING_NAMES[s]} étouffée`;
    if (f === 0) return `${STRING_NAMES[s]} à vide`;
    return `${STRING_NAMES[s]} case ${f}, ${FINGER_NAMES[v.fingers[s]]}`;
  });
  const barres = v.barres.map((b) => `barré ${FINGER_NAMES[b.finger]} case ${b.fret}`);
  return `${name} : ${[...barres, ...parts].join(" ; ")}`;
}
