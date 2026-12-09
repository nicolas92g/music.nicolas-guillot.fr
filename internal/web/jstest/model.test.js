// Tests du modèle de l'éditeur visuel : lancer `node --test` à la racine.
import { test } from "node:test";
import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { parse, serialize, parseLyricsLine, serializeLyrics, clone } from "../static/editor/model.js";

const SAMPLE = `# accordage en ré
{title: Exemple}
{artist: Moi}
{meta: style folk}
{meta: style rock}
{capo: 2}
{key: G}
{meta: auteur Quelqu'un}

{start_of_chorus: Refrain}
[G]Quand le so[Em]leil se [C]lève
{comment: doucement}
{end_of_chorus}

{start_of_verse: Couplet 1}
Été [D]indien, l'œil [G]🎸 ok
# note au milieu

[A]fin
{end_of_verse}

{chorus}

{start_of_grid: Intro}
| G . . . | C . . . | x2
{comment: puis}
|: Am . D . :|
{end_of_grid}

Ligne libre [G]hors section
`;

test("lecture : métadonnées, options et sections", () => {
  const m = parse(SAMPLE);
  assert.deepEqual(m.meta, {
    title: "Exemple", artist: "Moi", styles: ["folk", "rock"], capo: 2, key: "G",
    favorite: false, retired: false, syncChorus: false, syncVerses: false,
  });
  assert.deepEqual(m.items.map((i) => i.type + (i.kind ? ":" + i.kind : "")),
    ["raw", "raw", "section:chorus", "section:verse", "recall", "grid", "section:none"]);
  assert.equal(m.items[1].text, "{meta: auteur Quelqu'un}");
  const chorus = m.items[2];
  assert.equal(chorus.label, "Refrain");
  assert.deepEqual(chorus.lines[0], {
    type: "lyrics", text: "Quand le soleil se lève",
    chords: [{ pos: 0, name: "G" }, { pos: 11, name: "Em" }, { pos: 19, name: "C" }],
  });
  assert.deepEqual(chorus.lines[1], { type: "comment", text: "doucement", directive: "comment" });
});

test("positions en points de code (accents, emoji)", () => {
  const verse = parse(SAMPLE).items[3];
  // « Été indien, l'œil 🎸 ok » : l'emoji compte pour un seul caractère.
  assert.deepEqual(verse.lines[0].chords, [{ pos: 4, name: "D" }, { pos: 18, name: "G" }]);
  assert.equal(serializeLyrics(verse.lines[0]), "Été [D]indien, l'œil [G]🎸 ok");
  assert.deepEqual(verse.lines.map((l) => l.type), ["lyrics", "raw", "empty", "lyrics"]);
});

test("grille : mesures, prolongations, annotations, commentaire", () => {
  const grid = parse(SAMPLE).items[5];
  assert.equal(grid.label, "Intro");
  assert.deepEqual(grid.rows, [
    { measures: [["G", ".", ".", "."], ["C", ".", ".", "."]], note: "x2" },
    { comment: "puis", directive: "comment" },
    { measures: [["Am", ".", "D", "."]], note: "" },
  ]);
});

test("écriture : forme normalisée attendue", () => {
  const out = serialize(parse(SAMPLE));
  assert.equal(out, `# accordage en ré
{title: Exemple}
{artist: Moi}
{meta: style folk}
{meta: style rock}
{capo: 2}
{key: G}

{meta: auteur Quelqu'un}

{start_of_chorus: Refrain}
[G]Quand le so[Em]leil se [C]lève
{comment: doucement}
{end_of_chorus}

{start_of_verse: Couplet 1}
Été [D]indien, l'œil [G]🎸 ok
# note au milieu

[A]fin
{end_of_verse}

{chorus}

{start_of_grid: Intro}
| G . . . | C . . . | x2
{comment: puis}
| Am . D . |
{end_of_grid}

Ligne libre [G]hors section
`);
});

test("aller-retour : le modèle relu est identique, l'écriture est stable", () => {
  const m = parse(SAMPLE);
  const once = serialize(m);
  assert.deepEqual(parse(once), m);
  assert.equal(serialize(parse(once)), once);
});

test("marque de retrait : lue, réécrite, exclue par le favori", () => {
  const m = parse("{title: A}\n{meta: retrait}\n[G]La\n");
  assert.equal(m.meta.retired, true);
  assert.match(serialize(m), /^\{title: A\}\n\{meta: retrait\}\n/u);
  const both = parse("{title: A}\n{meta: retrait}\n{meta: favori}\n");
  assert.equal(both.meta.favorite, true);
  assert.equal(both.meta.retired, false);
  assert.doesNotMatch(serialize(both), /retrait/u);
});

test("options de synchronisation et favori", () => {
  const m = parse("{title: A}\n{meta: favori}\n{meta: synchro refrains}\n{meta: synchro couplets}\n");
  assert.equal(m.meta.favorite, true);
  assert.equal(m.meta.syncChorus, true);
  assert.equal(m.meta.syncVerses, true);
  const out = serialize(m);
  assert.match(out, /\{meta: synchro refrains\}\n\{meta: synchro couplets\}/u);
  const off = clone(m);
  off.meta.syncVerses = false;
  assert.doesNotMatch(serialize(off), /couplets/u);
});

test("comme le parseur Go : cas limites", () => {
  // Abréviations, section non fermée, deuxième titre ignoré, capo invalide.
  const m = parse("{t: A}\n{title: B}\n{capo: x}\n{soc}\n[G]la\n{sov: C1}\nli\n");
  assert.equal(m.meta.title, "A");
  assert.equal(m.meta.capo, 0);
  assert.deepEqual(m.items.map((i) => i.type + ":" + (i.kind || "")), ["raw:", "section:chorus", "section:verse"]);
  // {chorus} dans une section ouverte : ignoré par le site, conservé tel quel.
  const inside = parse("{title: A}\n{sov}\nla\n{chorus}\n{eov}\n");
  assert.deepEqual(inside.items[0].lines.at(-1), { type: "raw", text: "{chorus}" });
  // Crochet non fermé, accord vide, tabulation, espaces finaux.
  assert.deepEqual(parseLyricsLine("a\t[G]b [] c [x  "), {
    type: "lyrics", text: "a b  c [x", chords: [{ pos: 2, name: "G" }],
  });
  // Plusieurs accords au même endroit, accord en fin de ligne.
  const l = parseLyricsLine("[G][C]la [D]");
  assert.deepEqual(l.chords, [{ pos: 0, name: "G" }, { pos: 0, name: "C" }, { pos: 3, name: "D" }]);
  assert.equal(serializeLyrics(l), "[G][C]la [D]");
  // BOM et fins de ligne Windows.
  assert.equal(parse("﻿{title: A}\r\n[G]la\r\n").items[0].lines[0].text, "la");
});

// Toutes les partitions du dossier songs/ (s'il existe) : écriture stable.
// L'égalité de l'affichage est vérifiée côté Go (tâche 1.3).
const songsDir = new URL("../../../songs/", import.meta.url).pathname;
test("partitions réelles : aller-retour stable", { skip: !existsSync(songsDir) }, () => {
  let n = 0;
  for (const dir of readdirSync(songsDir, { withFileTypes: true })) {
    if (!dir.isDirectory() || dir.name.startsWith(".")) continue;
    for (const f of readdirSync(join(songsDir, dir.name))) {
      if (!f.endsWith(".cho")) continue;
      const text = readFileSync(join(songsDir, dir.name, f), "utf8");
      const once = serialize(parse(text));
      assert.equal(serialize(parse(once)), once, f);
      assert.deepEqual(parse(once), parse(text), f);
      n++;
    }
  }
  assert.ok(n > 0);
});

// --- Numéros de ligne -------------------------------------------------------------

/** Numéro de chaque ligne, rangée et élément, dans l'ordre du modèle. */
function numbered(m, num) {
  const out = [];
  for (const it of m.items) {
    out.push([it.type, num(it)]);
    for (const l of it.lines || []) out.push([l.type, num(l)]);
    for (const r of it.rows || []) out.push(["row", num(r)]);
  }
  return out;
}

test("numéros de ligne : texte lu", () => {
  const m = parse(SAMPLE);
  const lines = SAMPLE.split("\n");
  assert.deepEqual(numbered(m, (o) => o.src), [
    ["raw", 1], ["raw", 8],
    ["section", 10], ["lyrics", 11], ["comment", 12],
    ["section", 15], ["lyrics", 16], ["raw", 17], ["empty", 18], ["lyrics", 19],
    ["recall", 22],
    ["grid", 24], ["row", 25], ["row", 26], ["row", 27],
    ["section", 30], ["lyrics", 30],
  ]);
  assert.equal(lines[16 - 1], "Été [D]indien, l'œil [G]🎸 ok");
  // Non énumérable : absent des comparaisons et des copies.
  assert.ok(!Object.keys(m.items[2]).includes("src"));
  assert.equal(clone(m).items[2].src, undefined);
});

test("numéros de ligne : texte produit, après insertion", () => {
  const m = parse(SAMPLE);
  const nums = new Map();
  const out = serialize(m, nums).split("\n");
  for (const it of m.items) {
    for (const l of it.lines || []) if (l.type === "lyrics") assert.equal(out[nums.get(l) - 1], serializeLyrics(l));
    if (it.type === "recall") assert.equal(out[nums.get(it) - 1], "{chorus}");
  }
  const verse = m.items[3];
  const fin = verse.lines[3];
  const before = nums.get(fin);
  verse.lines.splice(0, 0, { type: "lyrics", text: "nouvelle", chords: [] });
  const after = new Map();
  serialize(m, after);
  assert.equal(after.get(fin), before + 1);
  assert.equal(after.get(verse.lines[0]), nums.get(verse) + 1);
});

test("numéros de ligne : sans métadonnées ni section", () => {
  const m = parse("{title: A}\n\nla [G]li\n\n{comment: c}\n");
  assert.deepEqual(numbered(m, (o) => o.src), [["section", 3], ["lyrics", 3], ["empty", 4], ["comment", 5]]);
});
