// Tests de la transposition : lancer `node --test` à la racine du dépôt.
import { test } from "node:test";
import assert from "node:assert/strict";
import { detectNotation, normalizeOffset, parseChord, transposeChord } from "../static/transpose.js";

test("accord enrichi : seule la fondamentale bouge", () => {
  assert.equal(transposeChord("F#m7", 2), "G#m7");
  assert.equal(transposeChord("Gmaj7", 1), "G#maj7");
  assert.equal(transposeChord("Dsus4", -2), "Csus4");
});

test("accord avec basse : la basse est transposée aussi", () => {
  assert.equal(transposeChord("C/E", 2), "D/F#");
  assert.equal(transposeChord("G/B", -1), "F#/A#");
});

test("notation bémol conservée pour un accord écrit en bémol", () => {
  assert.equal(transposeChord("Bb", 1), "B");
  assert.equal(transposeChord("Eb", 3), "Gb");
  assert.equal(transposeChord("Ab", 1), "A");
  assert.equal(transposeChord("Ebm", -1), "Dm");
  assert.equal(transposeChord("C/Bb", 2), "D/C");
  assert.equal(transposeChord("Db/F", 1), "D/Gb");
});

test("dièses par défaut", () => {
  assert.equal(transposeChord("A", 1), "A#");
  assert.equal(transposeChord("G", 1), "G#");
  assert.equal(transposeChord("Em", 1), "Fm");
  assert.equal(transposeChord("B", 1), "C");
});

test("transposition vers le bas et tour complet", () => {
  assert.equal(transposeChord("C", -1), "B");
  assert.equal(transposeChord("G", 12), "G");
  assert.equal(transposeChord("G", -12), "G");
  assert.equal(transposeChord("G", 14), "A");
});

test("accords non reconnus inchangés", () => {
  for (const c of ["N.C.", "x", "%", "am", "H7", ""]) {
    assert.equal(transposeChord(c, 2), c);
  }
  assert.equal(parseChord("N.C."), null);
});

test("basse non reconnue : conservée telle quelle", () => {
  assert.equal(transposeChord("C/9", 2), "D/9");
});

test("décalage ramené entre -11 et +11", () => {
  assert.equal(normalizeOffset(12), 0);
  assert.equal(normalizeOffset(-12), 0);
  assert.equal(Object.is(normalizeOffset(-12), -0), false);
  assert.equal(normalizeOffset(13), 1);
  assert.equal(normalizeOffset(-2), -2);
  assert.equal(normalizeOffset(11), 11);
});

// --- Notation française -------------------------------------------------------

test("accords français transposés dans leur notation", () => {
  assert.equal(transposeChord("Solm", 2, "fr"), "Lam");
  assert.equal(transposeChord("Sib4-3", 1, "fr"), "Si4-3");
  assert.equal(transposeChord("Mib", 3, "fr"), "Solb");
  assert.equal(transposeChord("Rém", 1, "fr"), "Ré#m");
  assert.equal(transposeChord("Rem", -2, "fr"), "Dom");
  assert.equal(transposeChord("Fa4", 2, "fr"), "Sol4");
  assert.equal(transposeChord("Si", 1, "fr"), "Do");
  assert.equal(transposeChord("Ré7", 12, "fr"), "Ré7");
});

test("basse française entre parenthèses ou après une barre", () => {
  assert.equal(transposeChord("Dom(sol)", 2, "fr"), "Rém(la)");
  assert.equal(transposeChord("Solm(fa)", -1, "fr"), "Fa#m(mi)");
  assert.equal(transposeChord("Do/Mi", 2, "fr"), "Ré/Fa#");
  assert.equal(transposeChord("Do(mib)", 1, "fr"), "Réb(mi)");
});

test("détection de la notation d'une chanson", () => {
  assert.equal(detectNotation(["Solm", "Fa4"]), "fr");
  assert.equal(detectNotation(["Fa", "Do"]), "fr");
  assert.equal(detectNotation(["Dom(sol)"]), "fr");
  assert.equal(detectNotation(["Fadd9", "C"]), "en");
  assert.equal(detectNotation(["Faug", "Dm"]), "en");
  assert.equal(detectNotation(["G", "Em", "N.C."]), "en");
  assert.equal(detectNotation([]), "en");
});

test("chanson française et anglo-saxonne de bout en bout", () => {
  const fr = ["Solm", "Fa4"];
  const nfr = detectNotation(fr);
  assert.deepEqual(fr.map((c) => transposeChord(c, 2, nfr)), ["Lam", "Sol4"]);
  const en = ["Fadd9", "C"];
  const nen = detectNotation(en);
  assert.deepEqual(en.map((c) => transposeChord(c, 2, nen)), ["Gadd9", "D"]);
});

test("accord non reconnu dans la notation française", () => {
  assert.equal(transposeChord("N.C.", 2, "fr"), "N.C.");
  assert.equal(transposeChord("G", 2, "fr"), "G");
});
