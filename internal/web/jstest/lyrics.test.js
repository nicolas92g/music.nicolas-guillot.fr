// Report des accords lors d'une modification des paroles : `node --test`.
import { test } from "node:test";
import assert from "node:assert/strict";
import { remapChords } from "../static/editor/lyrics.js";
import { parseLyricsLine, serializeLyrics } from "../static/editor/model.js";

// Modifie le texte d'une ligne ChordPro et renvoie la ligne réécrite.
function edit(line, newText) {
  const l = parseLyricsLine(line);
  return serializeLyrics({ text: newText, chords: remapChords(l.text, newText, l.chords) });
}

test("mot inséré avant un accord : l'accord suit sa lettre", () => {
  assert.equal(edit("Quand le [G]soleil", "Quand le beau soleil"), "Quand le beau [G]soleil");
});

test("mot inséré après un accord : position inchangée", () => {
  assert.equal(edit("[G]Quand le soleil", "[G]Quand le soleil brille".replace("[G]", "")), "[G]Quand le soleil brille");
});

test("lettre de l'accord effacée : l'accord passe sur la lettre suivante", () => {
  assert.equal(edit("Quand le [G]beau soleil", "Quand le soleil"), "Quand le [G]soleil");
});

test("mot remplacé : l'accord va au début du nouveau mot", () => {
  assert.equal(edit("Quand le [G]soleil se [C]lève", "Quand la lune se lève"), "Quand [G]la lune se [C]lève");
});

test("accord au milieu d'un mot remplacé : il ne recule pas au début du mot", () => {
  assert.equal(edit("so[Em]leil", "sorbet"), "so[Em]rbet");
});

test("fin de ligne effacée : l'accord reste en fin de ligne", () => {
  assert.equal(edit("Quand le [G]soleil", "Quand"), "Quand[G]");
  assert.equal(edit("la la [D]", "la la la"), "la la la[D]");
});

test("accents et emoji comptent pour un caractère", () => {
  assert.equal(edit("Été [D]indien 🎸 [G]ok", "Été très indien 🎸 ok"), "Été très [D]indien 🎸 [G]ok");
});

test("ligne vidée puis réécrite : aucun accord perdu", () => {
  const l = parseLyricsLine("[G]a[C]b");
  const empty = remapChords(l.text, "", l.chords);
  assert.deepEqual(empty.map((c) => c.pos), [0, 0]);
  assert.equal(serializeLyrics({ text: "xyz", chords: remapChords("", "xyz", empty) }), "xyz[G][C]");
});
