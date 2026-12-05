// Tests de l'analyse, de la transposition et de la traduction des accords :
// lancer `node --test` à la racine du dépôt.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import {
  normalizeOffset,
  parseChord,
  parseKey,
  transposeChord,
  transposeKey,
  translateChord,
  translateKey,
  frenchToUS,
  toUS,
} from "../static/transpose.js";

// Jeu de cas partagé avec les tests Go (internal/chordpro/chord_test.go).
const cases = JSON.parse(readFileSync(new URL("../../../testdata/chords.json", import.meta.url), "utf8"));

// --- Grammaire : mêmes accords acceptés et rejetés que côté Go -----------------

test("jeu de cas commun : accords valides", () => {
  for (const c of cases.chords) assert.notEqual(parseChord(c), null, `${c} devrait être valide`);
});

test("jeu de cas commun : silence et accords invalides ne sont pas des accords", () => {
  for (const c of [...cases.silence, ...cases.invalid]) {
    assert.equal(parseChord(c), null, `${JSON.stringify(c)} ne devrait pas être un accord`);
  }
});

test("jeu de cas commun : tonalités", () => {
  for (const k of cases.keys.valid) assert.notEqual(parseKey(k), null, `${k} devrait être valide`);
  for (const k of cases.keys.invalid) assert.equal(parseKey(k), null, `${JSON.stringify(k)} devrait être invalide`);
});

test("l'écriture française n'est jamais lue comme de l'américain", () => {
  for (const c of ["Fa", "Do", "Dom", "Fam", "Sol", "Solm", "Fa4-3"]) {
    assert.equal(parseChord(c), null);
    assert.equal(transposeChord(c, 2), c); // inchangé, jamais transposé à tort
  }
});

// --- Transposition --------------------------------------------------------------

test("accord enrichi : seule la fondamentale bouge, le suffixe est conservé", () => {
  assert.equal(transposeChord("F#m7", 2), "G#m7");
  assert.equal(transposeChord("Gm7b5", 2), "Am7b5");
  assert.equal(transposeChord("Gmaj7", 1), "Abmaj7");
  assert.equal(transposeChord("Dsus4", -2), "Csus4");
  assert.equal(transposeChord("Bb4-3", 2), "C4-3");
  assert.equal(transposeChord("A7(b9,#11)", 3), "C7(b9,#11)");
});

test("accord avec basse : la basse est transposée aussi", () => {
  assert.equal(transposeChord("C/E", 2), "D/F#");
  assert.equal(transposeChord("Cm/G", 2), "Dm/A");
  assert.equal(transposeChord("G/B", -1), "F#/Bb");
});

test("tour complet et décalage nul : écriture du fichier conservée", () => {
  assert.equal(transposeChord("G", 12), "G");
  assert.equal(transposeChord("G", -12), "G");
  assert.equal(transposeChord("A#", 0), "A#");
  assert.equal(transposeChord("Eb", 0), "Eb");
  assert.equal(transposeChord("G", 14), "A");
  assert.equal(transposeChord("C", -1), "B");
});

test("décalage ramené entre -11 et +11", () => {
  assert.equal(normalizeOffset(12), 0);
  assert.equal(normalizeOffset(-12), 0);
  assert.equal(Object.is(normalizeOffset(-12), -0), false);
  assert.equal(normalizeOffset(13), 1);
  assert.equal(normalizeOffset(-2), -2);
  assert.equal(normalizeOffset(11), 11);
});

// --- Dièses et bémols -----------------------------------------------------------

test("sans tonalité : table fixe, accords majeurs", () => {
  assert.equal(transposeChord("A", 1), "Bb");
  assert.equal(transposeChord("C", 1), "Db");
  assert.equal(transposeChord("D", 1), "Eb");
  assert.equal(transposeChord("F", 1), "F#");
  assert.equal(transposeChord("G", 1), "Ab");
  assert.equal(transposeChord("E", 1), "F");
  assert.equal(transposeChord("B", 1), "C");
});

test("sans tonalité : table fixe, accords mineurs", () => {
  assert.equal(transposeChord("Dm", 1), "Ebm");
  assert.equal(transposeChord("Cm", 1), "C#m");
  assert.equal(transposeChord("Em", 1), "Fm");
  assert.equal(transposeChord("Fm", 1), "F#m");
  assert.equal(transposeChord("Fm", 2), "Gm");
  assert.equal(transposeChord("Gm", 1), "G#m");
  assert.equal(transposeChord("Am", 1), "Bbm");
  assert.equal(transposeChord("Cmin7", 1), "C#min7");
  assert.equal(transposeChord("Cmaj7", 1), "Dbmaj7"); // « maj » n'est pas mineur
});

test("sans tonalité : la basse suit la table des majeurs", () => {
  assert.equal(transposeChord("Am/C", 1), "Bbm/Db");
});

test("avec tonalité : famille de la tonalité d'arrivée, à bémols", () => {
  // {key: G} +1 : tonalité d'arrivée Ab
  assert.deepEqual(["G", "C", "D", "Em"].map((c) => transposeChord(c, 1, "G")), ["Ab", "Db", "Eb", "Fm"]);
  // {key: E} +1 : F majeur, à bémols
  assert.deepEqual(["E", "A", "B"].map((c) => transposeChord(c, 1, "E")), ["F", "Bb", "C"]);
  // tonalité mineure à bémols : {key: Am} +1 donne Bbm
  assert.deepEqual(["Am", "Dm"].map((c) => transposeChord(c, 1, "Am")), ["Bbm", "Ebm"]);
});

test("avec tonalité : famille de la tonalité d'arrivée, à dièses", () => {
  // {key: C} +6 : F# majeur, à dièses
  assert.deepEqual(["C", "F", "G", "Am"].map((c) => transposeChord(c, 6, "C")), ["F#", "B", "C#", "D#m"]);
  // {key: C} +2 : D majeur
  assert.deepEqual(["C", "F", "G"].map((c) => transposeChord(c, 2, "C")), ["D", "G", "A"]);
});

test("avec tonalité : les basses suivent la même famille", () => {
  assert.equal(transposeChord("C/E", 1, "G"), "Db/F");
  assert.equal(transposeChord("C/E", 2, "C"), "D/F#");
});

test("tonalité invalide ignorée : retour à la table fixe", () => {
  assert.equal(transposeChord("A", 1, "Sol"), "Bb");
});

test("tonalités à bémols : majeures F Bb Eb Ab Db, mineures D G C F Bb Eb", () => {
  // La tonique transposée s'écrit dans la famille de la tonalité d'arrivée :
  // bémols pour F Bb Eb Ab Db (majeur) et D G C F Bb Eb (mineur), dièses sinon,
  // y compris F# majeur et C# G# F# mineur.
  const major = ["C", "Db", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"];
  const minor = ["Cm", "C#m", "Dm", "Ebm", "Em", "Fm", "F#m", "Gm", "G#m", "Am", "Bbm", "Bm"];
  for (let p = 1; p < 12; p++) {
    assert.equal(transposeChord("C", p, "C"), major[p], `majeur +${p}`);
    assert.equal(transposeChord("Cm", p, "Cm"), minor[p], `mineur +${p}`);
  }
});

test("avec tonalité : une note noire non tonique suit la famille d'arrivée", () => {
  // Tonalité d'arrivée F# majeur (dièses) : G devient C#, pas Db.
  assert.equal(transposeChord("G", 6, "C"), "C#");
  // Tonalité d'arrivée Db majeur (bémols) : F devient Gb, pas F#.
  assert.equal(transposeChord("F", 1, "C"), "Gb");
});

// --- Autres contenus ------------------------------------------------------------

test("silence et accords invalides inchangés, quel que soit le décalage", () => {
  for (const c of ["N.C.", "x", "%", "Gx#", "Solm", ""]) {
    for (const s of [0, 2, -5, 11]) assert.equal(transposeChord(c, s), c);
  }
});

// --- Tonalité -------------------------------------------------------------------

test("tonalité transposée", () => {
  assert.equal(transposeKey("G", 2), "A");
  assert.equal(transposeKey("G", 1), "Ab");
  assert.equal(transposeKey("C", 6), "F#");
  assert.equal(transposeKey("Am", 1), "Bbm");
  assert.equal(transposeKey("Am", 0), "Am");
  assert.equal(transposeKey("Sol", 2), "Sol"); // invalide : inchangée
});

// --- Traduction française -------------------------------------------------------

test("notes en français", () => {
  assert.equal(translateChord("C", "fr"), "Do");
  assert.equal(translateChord("D", "fr"), "Ré");
  assert.equal(translateChord("E", "fr"), "Mi");
  assert.equal(translateChord("F", "fr"), "Fa");
  assert.equal(translateChord("G", "fr"), "Sol");
  assert.equal(translateChord("A", "fr"), "La");
  assert.equal(translateChord("B", "fr"), "Si");
  assert.equal(translateChord("C#", "fr"), "Do#");
  assert.equal(translateChord("Bb", "fr"), "Sib");
  assert.equal(translateChord("Eb", "fr"), "Mib");
});

test("mineur en « m » collé, suffixe conservé", () => {
  assert.equal(translateChord("Dm", "fr"), "Rém");
  assert.equal(translateChord("Cm", "fr"), "Dom");
  assert.equal(translateChord("Gm7b5", "fr"), "Solm7b5");
  assert.equal(translateChord("Gmaj7", "fr"), "Solmaj7");
  assert.equal(translateChord("Bb4-3", "fr"), "Sib4-3");
  assert.equal(translateChord("F#m7", "fr"), "Fa#m7");
});

test("basse traduite après une barre oblique", () => {
  assert.equal(translateChord("Cm/G", "fr"), "Dom/Sol");
  assert.equal(translateChord("C/E", "fr"), "Do/Mi");
  assert.equal(translateChord("F#m7/C#", "fr"), "Fa#m7/Do#");
});

test("notation américaine : accord inchangé", () => {
  for (const c of ["Cm/G", "Bb", "N.C."]) assert.equal(translateChord(c, "us"), c);
});

test("N.C. et accords invalides jamais traduits", () => {
  for (const c of ["N.C.", "Solm", "Gx#", "Fa"]) assert.equal(translateChord(c, "fr"), c);
});

test("tonalité traduite", () => {
  assert.equal(translateKey("A", "fr"), "La");
  assert.equal(translateKey("F#m", "fr"), "Fa#m");
  assert.equal(translateKey("A", "us"), "A");
  assert.equal(translateKey("Sol", "fr"), "Sol");
});

// --- Pipeline : transposer d'abord, traduire ensuite -----------------------------

const show = (chord, steps, notation, key = null) => translateChord(transposeChord(chord, steps, key), notation);

test("transposer puis traduire", () => {
  assert.equal(show("Dm", 2, "fr"), "Mim");
  assert.equal(show("Dm", 2, "us"), "Em");
  assert.equal(show("Dm", 1, "fr"), "Mibm"); // table des mineurs : Ebm
  assert.equal(show("Gm7b5", 2, "fr"), "Lam7b5");
  assert.equal(show("Cm/G", 2, "fr"), "Rém/La");
  assert.equal(show("G", 1, "fr", "G"), "Lab");
  assert.equal(show("N.C.", 2, "fr"), "N.C.");
});

test("de bout en bout : chaque décalage de -11 à +11 est transposable dans les deux notations", () => {
  for (const c of cases.chords) {
    for (let s = -11; s <= 11; s++) {
      for (const n of ["us", "fr"]) {
        const out = show(c, s, n);
        assert.ok(out.length > 0, `${c} ${s} ${n}`);
        if (s !== 0) assert.notEqual(parseChord(transposeChord(c, s)), null, `${c} +${s} doit rester un accord`);
      }
    }
    // Revenir au décalage 0 redonne l'accord du fichier, sans dérive.
    assert.equal(transposeChord(c, 0), c);
    assert.equal(show(c, 12, "us"), c);
  }
});

// --- Saisie (éditeur visuel) ----------------------------------------------------

test("jeu de cas commun : notation française vers américaine", () => {
  for (const [fr, us] of Object.entries(cases.french)) assert.equal(frenchToUS(fr), us, fr);
  for (const bad of cases.notFrench) assert.equal(frenchToUS(bad), null, JSON.stringify(bad));
});

test("toUS accepte les deux notations et une minuscule initiale", () => {
  const ok = { G: "G", "Bb4-3": "Bb4-3", Sol: "G", sol: "G", rém: "Dm", am: "Am", " C/E ": "C/E", "Do/Mi": "C/E" };
  for (const [input, want] of Object.entries(ok)) assert.equal(toUS(input), want, input);
  for (const bad of ["", "Gx#", "H7", "N.C.", "%", "Solx?"]) assert.equal(toUS(bad), null, bad);
  // Toute saisie acceptée est un accord valide pour le serveur.
  for (const c of cases.chords) assert.equal(toUS(c), c);
});
