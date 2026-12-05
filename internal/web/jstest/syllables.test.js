// Découpage en syllabes chantées : `node --test`.
import { test } from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import { syllables } from "../static/editor/syllables.js";
import { parse } from "../static/editor/model.js";

// « Sa·lut ·ô » : un point avant chaque début de syllabe (sauf le premier).
function show(text) {
  const starts = new Set(syllables(text));
  return Array.from(text).map((ch, i) => (i > 0 && starts.has(i) ? "·" : "") + ch).join("");
}

test("groupes de voyelles, consonnes entre deux noyaux", () => {
  assert.equal(show("Salut ô Reine des anges"), "Sa·lut ·ô ·Rei·ne ·des ·an·ges");
  assert.equal(show("Quand le soleil se lève"), "Quand ·le ·so·leil ·se ·lè·ve");
  assert.equal(show("beau château oiseau"), "beau ·châ·teau ·oi·seau");
});

test("groupes inséparables et doubles consonnes", () => {
  assert.equal(show("tableau ouvrir"), "ta·bleau ·ou·vrir");
  assert.equal(show("chercher montagne éléphant"), "cher·cher ·mon·ta·gne ·é·lé·phant");
  assert.equal(show("terre mettre"), "ter·re ·met·tre");
});

test("« ou » et « é » suivis d'une voyelle se coupent ; qu, gu, y", () => {
  assert.equal(show("Réjouis-toi créer aimée"), "Ré·jou·is-·toi ·cré·er ·ai·mée");
  assert.equal(show("quel guerre payer"), "quel ·guer·re ·pa·yer");
});

test("apostrophes : élision collée au mot suivant, ou « e » élidé écrit", () => {
  assert.equal(show("l'amour d’aimer"), "l'a·mour ·d’ai·mer");
  // « terr’ sainte » : l'apostrophe termine le mot, le « e » n'est pas chanté.
  assert.equal(show("Ô Marie, terr’ sainte où"), "Ô ·Ma·rie, ·terr’ ·sain·te ·où");
});

test("le « e » écrit est chanté, même devant une voyelle et en fin de ligne", () => {
  assert.equal(show("sainte où des tempêtes"), "sain·te ·où ·des ·tem·pê·tes");
});

test("ligne sans voyelle, ligne vide, ponctuation", () => {
  assert.deepEqual(syllables(""), []);
  assert.deepEqual(syllables("... !"), []);
  assert.deepEqual(syllables("Ah !"), [0]);
});

// Couplets réels alignés à la main : les accords du couplet 1, reportés par
// rang de syllabe, doivent retrouver les positions choisies à la main.
// Limites connues, documentées ici (licences du chanteur, non devinables) :
// « mi-ne » chanté en une syllabe, diérèse « mi-li-eu », « Vier-ge é- »
// élidé sans apostrophe, « t’ai-me ô », « ay-ons ».
const clemens = new URL("../../../songs/_inconnu/o-clemens-maria.cho", import.meta.url).pathname;
test("O clemens Maria : report par syllabe sur les couplets 2 à 4", { skip: !existsSync(clemens) }, () => {
  const verses = parse(readFileSync(clemens, "utf8")).items.filter((i) => i.kind === "verse");
  const lyrics = (v) => v.lines.filter((l) => l.type === "lyrics");
  const ranks = (l) => {
    const st = syllables(l.text);
    return l.chords.map((c) => st.indexOf(c.pos)); // -1 : pas sur un début de syllabe
  };
  const ref = lyrics(verses[0]).map(ranks);
  assert.deepEqual(ref, [[0, 6], [1, 7], [1, 4], [1, 2, 5, 8, 11], [2, 5, 7, 8], [1, 2, 4, 5, 8, 11], [1, 2, 3, 4, 5, 8, 10, 11]]);
  let same = 0, total = 0;
  const misses = [];
  verses.slice(1).forEach((v, k) => {
    lyrics(v).forEach((l, i) => {
      const got = ranks(l);
      if (ref[i] && got.length === ref[i].length) {
        total++;
        if (got.every((r, j) => r === ref[i][j])) same++;
        else misses.push(`couplet ${k + 2}, ligne ${i + 1}`);
      }
    });
  });
  // 14 lignes sur 18 comparables retrouvent exactement l'alignement manuel ;
  // les 4 autres sont les limites connues ci-dessus.
  assert.deepEqual(misses, ["couplet 2, ligne 6", "couplet 2, ligne 7", "couplet 4, ligne 3", "couplet 4, ligne 6"]);
  assert.equal(same, total - 4);
});
