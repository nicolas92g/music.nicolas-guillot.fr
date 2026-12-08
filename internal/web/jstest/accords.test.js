// Tests du calcul des doigtés (static/accords.js) : lancer `node --test` à la
// racine du dépôt.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync, statSync } from "node:fs";
import {
  TUNING,
  allVoicings,
  chordFormula,
  evaluate,
  knownSuffixes,
  normalizeSuffix,
  parseTab,
  placeFingers,
  tab,
  voicings,
} from "../static/accords.js";
import { parseChord } from "../static/transpose.js";
import { compare } from "./comparer.mjs";
import { REFERENCE } from "./doigtes-usuels.mjs";

// Planchers de non-régression de la comparaison à la base de référence
// (design, décision 6) : niveaux atteints au réglage des poids, arrondis. Les
// doigtés usuels de doigtes-usuels.mjs, eux, sont exigés un par un.
const THRESHOLDS = { first: 0.53, top3: 0.7, recall: 0.6, commonFirst: 0.6 };

const ROOTS = ["C", "C#", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"];
const NOTE = { C: 0, "C#": 1, Db: 1, D: 2, "D#": 3, Eb: 3, E: 4, F: 5, "F#": 6, Gb: 6, G: 7, "G#": 8, Ab: 8, A: 9, "A#": 10, Bb: 10, B: 11 };
const pcs = (...names) => names.map((n) => NOTE[n]).sort((a, b) => a - b);
const sorted = (a) => [...a].sort((x, y) => x - y);
const tabs = (name, n = 8) => voicings(name, n).map((v) => v.tab);

// --- Types d'accords -----------------------------------------------------------

test("formules : majeur, mineur, septième, basse", () => {
  const am = chordFormula("Am");
  assert.deepEqual(sorted(am.required), pcs("A", "C"));
  assert.deepEqual(am.optional, pcs("E"));
  assert.equal(am.root, 9);
  assert.equal(am.bass, null);
  assert.deepEqual(sorted(chordFormula("E7").required), pcs("E", "G#", "D"));
  assert.equal(chordFormula("D/F#").bass, NOTE["F#"]);
});

test("alias d'un même type", () => {
  const same = [
    ["Cmaj7", "CM7", "C7M"],
    ["Cmmaj7", "CmM7", "Cm7M", "Cm(maj7)"],
    ["Cm7b5", "Cm7-5", "Cø", "Cø7", "Cm7(b5)"],
    ["Csus4", "Csus", "C4", "C4-3"],
    ["Cdim", "C°", "C-"],
    ["Cdim7", "C°7", "C7-"],
    ["Caug", "C+", "C5+", "C+5"],
    ["C7#5", "C7+5", "C7+", "Caug7", "C+7"],
    ["C7b9", "C7-9", "C7(b9)"],
    ["C7#9", "C7+9"],
    ["C7b5", "C7-5"],
    ["Cadd9", "Cadd2", "Cadd(9)"],
    ["Cmadd9", "Cm(add9)"],
    ["Cadd11", "Cadd4"],
    ["Cmaj9", "CM9"],
  ];
  for (const group of same) {
    const ref = chordFormula(group[0]);
    assert.ok(ref, `${group[0]} reconnu`);
    for (const name of group) assert.deepEqual(chordFormula(name), ref, `${name} = ${group[0]}`);
  }
});

test("écriture française : « - » diminué, jamais mineur ; « + » augmenté", () => {
  assert.deepEqual(sorted(chordFormula("D#-").required), pcs("D#", "F#", "A"));
  assert.deepEqual(sorted(chordFormula("D#7-").required), pcs("D#", "F#", "A", "C"));
  assert.deepEqual(sorted(chordFormula("D+").required), pcs("D", "F#", "A#"));
  assert.deepEqual(sorted(chordFormula("D5+").required), pcs("D", "F#", "A#"));
  assert.deepEqual(sorted(chordFormula("Bm7-5").required), sorted(chordFormula("Bm7b5").required));
  assert.equal(chordFormula("C-7"), null, "« -7 » n'est pas lu « m7 » à la façon du jazz");
});

test("types inconnus ou ambigus : pas de formule", () => {
  for (const name of ["Cm4", "Cm2", "F3", "C-7", "Cmaj13b9", "N.C.", "Solm", "x"]) {
    assert.equal(chordFormula(name), null, name);
    assert.deepEqual(voicings(name), [], name);
  }
});

test("normalisation : parenthèses et virgules retirées", () => {
  assert.equal(normalizeSuffix("7(b9,#5)"), "7b9#5");
  assert.equal(normalizeSuffix("m(maj7)"), "mmaj7");
});

test("types ajoutés hors des partitions du site", () => {
  for (const s of ["madd9", "add11", "7sus2", "69", "m69", "maj7#11", "7#11", "M9", "m7M"]) {
    assert.ok(chordFormula("C" + s), s);
    assert.ok(voicings("C" + s).length > 0, `doigtés de C${s}`);
  }
});

test("chaque suffixe des partitions est reconnu, sauf les écritures ambiguës voulues", () => {
  const AMBIGUOUS = new Set(["3", "m2", "m4", "7m"]);
  const root = new URL("../../../songs/", import.meta.url);
  let files = [];
  const walk = (dir) => {
    for (const name of readdirSync(dir)) {
      const p = new URL(name, dir);
      if (statSync(p).isDirectory()) walk(new URL(name + "/", dir));
      else if (name.endsWith(".cho")) files.push(p);
    }
  };
  try {
    walk(root);
  } catch {
    return; // dépôt sans partitions (elles ne sont pas versionnées)
  }
  const unknown = new Set();
  for (const f of files) {
    for (const [, chord] of readFileSync(f, "utf8").matchAll(/\[([^\]]+)\]/g)) {
      const c = parseChord(chord);
      if (c && !chordFormula(chord) && !AMBIGUOUS.has(normalizeSuffix(c.suffix))) unknown.add(chord);
    }
  }
  assert.deepEqual([...unknown], []);
});

// --- Doigts et barrés ----------------------------------------------------------

test("doigts des accords ouverts", () => {
  assert.deepEqual(placeFingers(parseTab("x32010")).fingers, [0, 3, 2, 0, 1, 0]);
  assert.deepEqual(placeFingers(parseTab("x02210")).fingers, [0, 0, 2, 3, 1, 0]);
  assert.deepEqual(placeFingers(parseTab("320003")).fingers, [2, 1, 0, 0, 0, 3]);
  assert.deepEqual(placeFingers(parseTab("xx0232")).fingers, [0, 0, 0, 1, 3, 2]);
});

test("barrés : grand barré, barré en forme de la, petit barré", () => {
  const f = placeFingers(parseTab("133211"));
  assert.deepEqual(f.barres, [{ fret: 1, from: 0, to: 5, finger: 1 }]);
  assert.deepEqual(f.fingers, [1, 3, 4, 2, 1, 1]);
  const bb = placeFingers(parseTab("x13331"));
  assert.equal(bb.count, 4);
  assert.deepEqual(bb.barres[0], { fret: 1, from: 1, to: 5, finger: 1 });
  const small = placeFingers(parseTab("xx3211"));
  assert.deepEqual(small.barres, [{ fret: 1, from: 4, to: 5, finger: 1 }]);
  assert.deepEqual(small.fingers, [0, 0, 3, 2, 1, 1]);
});

test("second petit barré à l'annulaire quand les doigts manquent", () => {
  // Barré en case 1 et trois notes voisines en case 3, plus une note en case 2 :
  // sans petit barré il faudrait 5 doigts.
  const h = placeFingers(parseTab("x13332"));
  assert.ok(h, "jouable");
  assert.ok(h.barres.some((b) => b.fret === 3 && b.from === 2), JSON.stringify(h.barres));
  assert.ok(h.count <= 4);
});

test("injouable : 5 doigts, note sous un barré", () => {
  assert.equal(placeFingers(parseTab("x14232")), null, "5 cases à des cases et cordes différentes");
  assert.equal(placeFingers(parseTab("102210")), null, "deux doigts en case 1 de part et d'autre de notes en case 2");
});

// --- Règles de jouabilité et notes -------------------------------------------------

test("rejets : écart, corde étouffée, notes", () => {
  const f = chordFormula("C");
  assert.equal(evaluate(parseTab("x3x010"), f).ok, true, "corde étouffée par le doigt de la corde grave");
  assert.equal(evaluate(parseTab("x320x0"), f).reason, "corde étouffée sans doigt voisin");
  assert.equal(evaluate(parseTab("x3xx10"), f).reason, "plusieurs cordes étouffées au milieu");
  assert.equal(evaluate(parseTab("x32015"), chordFormula("C6")).reason, "écart trop grand");
  assert.equal(evaluate(parseTab("x32012"), f).reason, "note hors de l'accord");
  assert.equal(evaluate(parseTab("x3x013"), chordFormula("C7")).reason, "note indispensable absente");
  assert.equal(evaluate(parseTab("032010"), f).reason, "basse qui n'est pas la fondamentale");
});

const SAMPLE = [];
for (const r of ROOTS) for (const s of knownSuffixes()) SAMPLE.push(r + s);
SAMPLE.push("C/E", "D/F#", "G/B", "Am/G", "Ebm/Bb", "D6/F#", "A/G#");

test("propriétés sur 12 notes × tous les types et des accords à basse", () => {
  for (const name of SAMPLE) {
    const f = chordFormula(name);
    const list = voicings(name);
    assert.ok(list.length > 0, `aucun doigté pour ${name}`);
    const allowed = new Set([...f.required, ...f.optional, ...(f.bass !== null ? [f.bass] : [])]);
    const seen = new Set();
    for (const v of list) {
      const notes = v.frets.map((x, s) => (x < 0 ? null : (TUNING[s] + x) % 12));
      assert.ok(notes.every((p) => p === null || allowed.has(p)), `${name} ${v.tab} : note hors accord`);
      for (const p of f.required) assert.ok(notes.includes(p), `${name} ${v.tab} : note indispensable absente`);
      const low = notes.find((p) => p !== null);
      if (f.bass !== null) assert.equal(low, f.bass, `${name} ${v.tab} : basse`);
      else if (!f.symmetric) assert.equal(low, f.root, `${name} ${v.tab} : fondamentale à la basse`);
      const fretted = v.frets.filter((x) => x > 0);
      if (fretted.length) assert.ok(Math.max(...fretted) - Math.min(...fretted) <= 3, `${name} ${v.tab} : écart`);
      assert.ok(v.frets.filter((x) => x >= 0).length >= (f.power ? 2 : 3), `${name} ${v.tab} : cordes jouées`);
      assert.ok(Math.max(...v.fingers) <= 4, `${name} ${v.tab} : doigts`);
      assert.ok(!seen.has(v.tab), `${name} ${v.tab} : doublon`);
      seen.add(v.tab);
    }
    assert.ok(list.length <= 8);
    // Aucun doigté n'est un autre avec des cordes en moins, quand cet autre ne
    // coûte pas plus et ne demande aucun doigt de plus.
    for (const v of list) {
      for (const o of allVoicings(name)) {
        if (o !== v && o.cost <= v.cost && o.features.fingers <= v.features.fingers && v.frets.every((x, s) => x < 0 || x === o.frets[s])) {
          assert.fail(`${name} : ${v.tab} est inclus dans ${o.tab}, sans doigt de plus`);
        }
      }
    }
  }
});

test("doigtés distincts : x0221x absent de Am, xxx220 absent de A, x3x010 absent de C ; xx0232 et x3434x présents", () => {
  assert.ok(!tabs("A").includes("xxx220"));
  assert.ok(!tabs("C").includes("x3x010"));
  assert.ok(!tabs("Am").includes("x0221x"), "x02210 ajoute une corde à vide");
  assert.ok(tabs("D").includes("xx0232"));
  assert.ok(tabs("Cm7b5").includes("x3434x"));
});

test("accords symétriques : toute note de l'accord à la basse", () => {
  assert.equal(evaluate(parseTab("xx1212"), chordFormula("Cdim7")).ok, true);
  assert.equal(evaluate(parseTab("x3211x"), chordFormula("Caug")).ok, true);
  assert.equal(evaluate(parseTab("xx1212"), chordFormula("Cdim7/G")).ok, false, "basse imposée");
});

test("déterministe", () => {
  const a = JSON.stringify(SAMPLE.slice(0, 40).map((n) => tabs(n)));
  const b = JSON.stringify(SAMPLE.slice(0, 40).map((n) => tabs(n)));
  assert.equal(a, b);
});

test("tablature compacte", () => {
  assert.equal(tab([-1, 0, 2, 2, 1, 0]), "x02210");
  assert.equal(tab([-1, 10, 12, 12, 11, -1]), "x 10 12 12 11 x");
  assert.deepEqual(parseTab("x 10 12 12 11 x"), [-1, 10, 12, 12, 11, -1]);
});

// --- Classement ----------------------------------------------------------------------

test("doigts trop écartés ou croisés : refusés (Gmaj7)", () => {
  const f = chordFormula("Gmaj7");
  const why = (t) => {
    const r = evaluate(parseTab(t), f);
    return r.ok ? "ok" : r.reason;
  };
  assert.equal(why("354433"), "doigts croisés", "barré, auriculaire case 5 sur la devant majeur et annulaire case 4");
  assert.equal(why("xx5477"), "doigts trop écartés", "index case 4, annulaire case 7");
  assert.equal(why("3544xx"), "doigts croisés", "même forme sans barré : index case 3 côté grave");
  assert.equal(why("320002"), "ok");
  assert.equal(tabs("GM7")[0], "320002");
  assert.ok(!tabs("GM7").includes("354433") && !tabs("GM7").includes("xx5477"));
  // Sans barré, la main tourne : formes usuelles acceptées.
  assert.equal(evaluate(parseTab("x32210"), chordFormula("C6")).ok, true);
  assert.equal(evaluate(parseTab("322100"), chordFormula("E/G")).ok, true);
  // Écart de 2 cases entre doigts voisins admis (Cm x31013, C13 x32355).
  assert.equal(evaluate(parseTab("x31013"), chordFormula("Cm")).ok, true);
  assert.equal(evaluate(parseTab("x32355"), chordFormula("C13")).ok, true);
  // Doigt sauté : index, majeur, auriculaire (cases 4, 5, 7).
  assert.deepEqual(placeFingers(parseTab("x457xx")).fingers, [0, 1, 2, 4, 0, 0]);
});

test("barrés longs à peu de doigts : préférés aux formes ouvertes bizarres", () => {
  // Gm7 310031 : index case 1 sur la, majeur case 1 sur mi aigu, auriculaire case 3 entre eux.
  assert.equal(evaluate(parseTab("310031"), chordFormula("Gm7")).reason, "doigts croisés");
  const gm7 = voicings("Gm7")[0];
  assert.equal(gm7.tab, "353333");
  assert.deepEqual(gm7.barres, [{ fret: 3, from: 0, to: 5, finger: 1 }], "le barré est affiché");
  for (const [name, t] of [["Gm", "355333"], ["Cm", "x35543"], ["Fm7", "131111"]]) assert.equal(tabs(name)[0], t, name);
  // Petit barré au milieu du manche : après le barré long (Am7 5322x3).
  const am7 = tabs("Am7");
  assert.ok(!am7.includes("5322x3") || am7.indexOf("5322x3") > am7.indexOf("575555"));
});

test("3 cordes étouffées ou plus : après les doigtés plus pleins", () => {
  for (const r of ["C", "D", "E", "F", "G", "A", "Bb"]) {
    for (const s of ["", "m", "7", "m7", "maj7", "6", "9", "sus4", "dim", "dim7", "m7b5", "aug", "add9", "13"]) {
      const list = allVoicings(r + s);
      const firstSparse = list.findIndex((v) => v.features.muted >= 3);
      if (firstSparse < 0) continue;
      assert.ok(list.slice(firstSparse).every((v) => v.features.muted >= 3), `${r + s} : doigté plein après un doigté de 3 cordes`);
    }
  }
  assert.ok(!tabs("Am", 3).includes("xxx210"));
  assert.ok(tabs("C5").length > 0, "accord de puissance : 2 ou 3 cordes, pas relégué");
});

test("doigtés usuels de référence", () => {
  for (const [name, t] of Object.entries(REFERENCE.first)) assert.equal(tabs(name)[0], t, `${name} : ${tabs(name, 4).join(" ")}`);
  for (const [name, t] of Object.entries(REFERENCE.top3)) assert.ok(tabs(name, 3).includes(t), `${name} : ${t} hors des 3 premiers (${tabs(name, 4).join(" ")})`);
  for (const [name, t] of Object.entries(REFERENCE.listed)) assert.ok(tabs(name).includes(t), `${name} : ${t} absent (${tabs(name).join(" ")})`);
});

test("positions hautes après la première position", () => {
  const am = tabs("Am");
  assert.ok(am.indexOf("577555") > am.indexOf("x02210"));
});

test("temps de calcul : moins de 5 ms par accord en moyenne", () => {
  const names = ROOTS.flatMap((r) => knownSuffixes().map((s) => r + s + "/G"));
  const t = performance.now();
  for (const n of names) allVoicings(n);
  const per = (performance.now() - t) / names.length;
  assert.ok(per < 5, `${per.toFixed(1)} ms par accord`);
});

// --- Comparaison à la base de référence (chords-db, licence MIT) ----------------------

test("comparaison à la base de référence : seuils", () => {
  const r = compare();
  const pc = (x) => `${(100 * x).toFixed(0)} %`;
  const msg = `1er ${pc(r.firstRate)}, 3 premiers ${pc(r.top3Rate)}, rappel ${pc(r.recall)}, courants ${pc(r.commonFirstRate)}`;
  assert.ok(r.firstRate >= THRESHOLDS.first, msg);
  assert.ok(r.top3Rate >= THRESHOLDS.top3, msg);
  assert.ok(r.recall >= THRESHOLDS.recall, msg);
  assert.ok(r.commonFirstRate >= THRESHOLDS.commonFirst, msg);
});
