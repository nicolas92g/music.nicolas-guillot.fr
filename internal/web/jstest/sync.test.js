// Synchronisation des refrains et des couplets : `node --test`.
import { test } from "node:test";
import assert from "node:assert/strict";
import { parse, serialize, serializeLyrics } from "../static/editor/model.js";
import {
  syncVerses, markCorrections, versesWouldChange, clearCorrections, verses, lyricLines,
  syncChoruses, differentChoruses,
} from "../static/editor/sync.js";

const SONG = `{title: T}
{start_of_verse: Couplet 1}
[Gm]Salut ô Reine des [Dm]anges
Ô [Eb]toi l’Épous’ immacu[Bb4-3]lée
{end_of_verse}
{start_of_verse: Couplet 2}
Réjouis-toi, ô Marie, par
toi le salut est venu, Ex-
{end_of_verse}
`;

const lines = (model, k) => lyricLines(verses(model)[k]).map(serializeLyrics);

test("report par rang de syllabe (exemple de la spec)", () => {
  const m = parse(SONG);
  assert.deepEqual(syncVerses(m), []);
  assert.deepEqual(lines(m, 1), ["[Gm]Réjouis-toi, ô Ma[Dm]rie, par", "toi [Eb]le salut est venu, [Bb4-3]Ex-"]);
});

test("accord renommé dans le premier couplet : reporté partout", () => {
  const m = parse(SONG);
  syncVerses(m);
  verses(m)[0].lines[0].chords[1].name = "F";
  syncVerses(m);
  assert.equal(lines(m, 1)[0], "[Gm]Réjouis-toi, ô Ma[F]rie, par");
});

test("correction conservée quand un autre accord du premier couplet bouge", () => {
  const m = parse(SONG);
  syncVerses(m);
  // Correction : Dm déplacé d'une syllabe dans le couplet 2.
  const dm = lyricLines(verses(m)[1])[0].chords[1];
  dm.pos = Array.from("Réjouis-toi, ô Marie, ").length;
  dm.fixed = true;
  // Gm déplacé dans le couplet 1 : le Gm du couplet 2 suit, Dm reste corrigé.
  verses(m)[0].lines[0].chords[0].pos = 2; // « lut »
  syncVerses(m);
  assert.equal(lines(m, 1)[0], "Ré[Gm]jouis-toi, ô Marie, [Dm]par");
});

test("correction abandonnée quand l'accord correspondant est renommé", () => {
  const m = parse(SONG);
  syncVerses(m);
  const dm = lyricLines(verses(m)[1])[0].chords[1];
  dm.pos = 0;
  dm.fixed = true;
  verses(m)[0].lines[0].chords[1].name = "F";
  syncVerses(m);
  assert.equal(lines(m, 1)[0], "[Gm]Réjouis-toi, ô Ma[F]rie, par");
});

test("accord ajouté ou supprimé dans le premier couplet : rapprochement par nom", () => {
  const m = parse(SONG);
  syncVerses(m);
  const dm = lyricLines(verses(m)[1])[0].chords[1];
  dm.pos = Array.from("Réjouis-toi, ô Marie, ").length;
  dm.fixed = true;
  // Un accord ajouté avant Dm ne fait pas perdre la correction de Dm.
  verses(m)[0].lines[0].chords.splice(1, 0, { name: "C", pos: 6 }); // « ô »
  syncVerses(m);
  assert.equal(lines(m, 1)[0], "[Gm]Réjou[C]is-toi, ô Marie, [Dm]par");
  // Supprimé : l'accord disparaît aussi des autres couplets.
  verses(m)[0].lines[0].chords.splice(1, 1);
  syncVerses(m);
  assert.equal(lines(m, 1)[0], "[Gm]Réjouis-toi, ô Marie, [Dm]par");
});

test("à l'ouverture, les corrections sont retrouvées par comparaison", () => {
  const text = SONG.replace("Réjouis-toi, ô Marie, par", "[Gm]Réjouis-toi, ô Marie, [Dm]par")
    .replace("toi le salut est venu, Ex-", "toi [Eb]le salut est venu, [Bb4-3]Ex-");
  const m = parse(text);
  markCorrections(m);
  const [gm, dm] = lyricLines(verses(m)[1])[0].chords;
  assert.equal(gm.fixed, undefined); // à la position automatique
  assert.equal(dm.fixed, true); // ailleurs : correction
  verses(m)[0].lines[1].chords[0].name = "E"; // autre ligne modifiée
  syncVerses(m);
  assert.equal(lines(m, 1)[0], "[Gm]Réjouis-toi, ô Marie, [Dm]par");
  assert.equal(lines(m, 1)[1], "toi [E]le salut est venu, [Bb4-3]Ex-");
});

test("paroles d'un couplet modifiées : accords automatiques replacés", () => {
  const m = parse(SONG);
  syncVerses(m);
  lyricLines(verses(m)[1])[0].text = "Oh réjouis-toi, ô Marie";
  syncVerses(m);
  assert.equal(lines(m, 1)[0], "[Gm]Oh réjouis-toi, ô [Dm]Marie");
});

test("ligne trop courte et ligne en plus : signalées", () => {
  const m = parse(SONG.replace("toi le salut est venu, Ex-", "Bon\nligne en plus [A]ici"));
  const flagged = syncVerses(m);
  assert.deepEqual(flagged, [{ verse: 2, line: 2, reason: "courte" }, { verse: 2, line: 3, reason: "en plus" }]);
  assert.deepEqual(lines(m, 1).slice(1), ["[Eb][Bb4-3]Bon", "ligne en plus ici"]);
});

test("activation : confirmation seulement si des accords changeraient", () => {
  assert.equal(versesWouldChange(parse(SONG)), true);
  const m = parse(SONG);
  syncVerses(m);
  assert.equal(versesWouldChange(parse(serialize(m))), false);
  clearCorrections(m);
  assert.equal(JSON.stringify(m).includes("fixed"), false);
});

// --- Refrains ----------------------------------------------------------------------

test("refrains : rappel après chaque couplet, autres refrains remplacés", () => {
  const m = parse(`{title: T}
{soc: Refrain}
[G]la
{eoc}
{sov}
un
{eov}
{sov}
deux
{eov}
{soc: Refrain}
[G]la
{eoc}
{sov}
trois
{eov}
`);
  assert.deepEqual(differentChoruses(m), []); // même texte : pas de confirmation
  assert.equal(syncChoruses(m), true);
  assert.deepEqual(m.items.map((i) => i.type === "section" ? i.kind : i.type),
    ["chorus", "verse", "recall", "verse", "recall", "verse", "recall"]);
  assert.equal(m.items[4].label, "Refrain"); // libellé du refrain remplacé conservé
  // Idempotent ; un couplet ajouté reçoit son rappel.
  syncChoruses(m);
  assert.equal(m.items.length, 7);
  m.items.push({ type: "section", kind: "verse", label: "", lines: [] });
  syncChoruses(m);
  assert.equal(m.items.at(-1).type, "recall");
});

test("refrains : texte différent détecté, absence de refrain sans effet", () => {
  const m = parse("{title: T}\n{soc}\n[G]la\n{eoc}\n{sov}\nun\n{eov}\n{soc}\n[C]autre\n{eoc}\n");
  assert.equal(differentChoruses(m).length, 1);
  const none = parse("{title: T}\n{sov}\nun\n{eov}\n");
  assert.equal(syncChoruses(none), false);
  assert.equal(none.items.length, 1);
});

test("refrains : un rappel déjà présent après une ligne brute n'est pas doublé", () => {
  const m = parse("{title: T}\n{soc}\nla\n{eoc}\n{sov}\nun\n{eov}\n# note\n{chorus}\n");
  syncChoruses(m);
  assert.deepEqual(m.items.map((i) => i.type), ["section", "section", "raw", "recall"]);
});
