// Tests des différences de la retouche par l'IA : lancer `node --test` à la racine.
import { test } from "node:test";
import assert from "node:assert/strict";
import { diffLines, diffTokens, fold, hasChanges, splitLines, tokens } from "../static/editor/diff.js";

const SONG = `{title: Essai}
{artist: Moi}

{start_of_verse}
Une ligne
Deux lignes
Trois lignes
Quatre lignes
Cinq lignes
Six lignes
Sept lignes
Huit lignes
Neuf lignes
[Am]Quand le [C]soleil [Am]brille
{end_of_verse}
`;

const changed = (lines) => lines.filter((l) => l.op !== "same");

test("textes identiques : aucune modification", () => {
  const d = diffLines(SONG, SONG);
  assert.equal(hasChanges(d), false);
  assert.equal(d.length, splitLines(SONG).length);
  assert.deepEqual(fold(d), [{ op: "fold", count: d.length }]);
});

test("accords retirés d'une ligne : une seule ligne modifiée", () => {
  const after = SONG.replace("[Am]Quand le [C]soleil [Am]brille", "Quand le [C]soleil brille");
  const d = changed(diffLines(SONG, after));
  assert.equal(d.length, 1);
  const [c] = d;
  assert.equal(c.op, "change");
  assert.equal(c.a.n, 14);
  assert.equal(c.b.n, 14);
  assert.deepEqual(c.parts.filter((p) => p.op !== "same"), [{ op: "del", text: "[Am]" }, { op: "del", text: "[Am]" }]);
  // Les morceaux recomposent les deux lignes.
  assert.equal(c.parts.filter((p) => p.op !== "add").map((p) => p.text).join(""), c.a.text);
  assert.equal(c.parts.filter((p) => p.op !== "del").map((p) => p.text).join(""), c.b.text);
});

test("ligne insérée, ligne supprimée", () => {
  const ins = changed(diffLines(SONG, SONG.replace("Deux lignes\n", "Deux lignes\nNouvelle\n")));
  assert.deepEqual(ins, [{ op: "add", b: { n: 7, text: "Nouvelle" } }]);
  const del = changed(diffLines(SONG, SONG.replace("Trois lignes\n", "")));
  assert.deepEqual(del, [{ op: "del", a: { n: 7, text: "Trois lignes" } }]);
});

test("ligne déplacée : retirée à un endroit, ajoutée à l'autre", () => {
  const after = SONG.replace("Une ligne\n", "").replace("Neuf lignes\n", "Neuf lignes\nUne ligne\n");
  const d = changed(diffLines(SONG, after));
  assert.deepEqual(d.map((l) => l.op), ["del", "add"]);
  assert.equal(d[0].a.n, 5);
  assert.equal(d[1].b.n, 13);
});

test("lignes sans rapport : retrait puis ajout, pas de ligne modifiée", () => {
  const d = changed(diffLines("a\nUne ligne\nb\n", "a\nTout autre chose ici\nb\n"));
  assert.deepEqual(d.map((l) => l.op), ["del", "add"]);
});

test("textes vides", () => {
  assert.deepEqual(diffLines("", ""), []);
  assert.deepEqual(diffLines("", "a\n"), [{ op: "add", b: { n: 1, text: "a" } }]);
  assert.deepEqual(diffLines("a\n", ""), [{ op: "del", a: { n: 1, text: "a" } }]);
});

test("repli des parties inchangées, une ligne de contexte", () => {
  const after = SONG.replace("Sept lignes", "Sept lignes !");
  const f = fold(diffLines(SONG, after));
  assert.deepEqual(f.map((l) => l.op), ["fold", "same", "change", "same", "fold"]);
  assert.equal(f[0].count, 9); // lignes 1 à 9
  assert.equal(f[1].a.n, 10);
  assert.equal(f[2].a.n, 11);
  assert.equal(f[3].a.n, 12);
  assert.equal(f[4].count, 3); // lignes 13 à 15
  // Trois lignes inchangées ou moins : pas de repli.
  const short = fold(diffLines("a\nbonjour toi\nc\n", "a\nbonjour moi\nc\n"));
  assert.deepEqual(short.map((l) => l.op), ["same", "change", "same"]);
});

test("accents et emoji : morceaux intacts", () => {
  const d = changed(diffLines("Été [D]indien, l'œil [G]🎸 ok\n", "Été indien, l'œil [G]🎸 ok\n"));
  assert.equal(d[0].op, "change");
  assert.deepEqual(d[0].parts, [{ op: "same", text: "Été " }, { op: "del", text: "[D]" }, { op: "same", text: "indien, l'œil [G]🎸 ok" }]);
});

test("découpage d'une ligne", () => {
  assert.deepEqual(tokens("so[Em]leil  se"), ["so", "[Em]", "leil", "  ", "se"]);
  assert.deepEqual(tokens("a [b"), ["a", " ", "[", "b"]);
  assert.deepEqual(diffTokens("[G]la", "[D]la"), [{ op: "del", text: "[G]" }, { op: "add", text: "[D]" }, { op: "same", text: "la" }]);
});

test("fins de ligne Windows", () => {
  assert.equal(hasChanges(diffLines("a\r\nb\r\n", "a\nb\n")), false);
});
