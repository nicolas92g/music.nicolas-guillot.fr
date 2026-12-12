// Tests de la position de la séance de défilement partagé :
// lancer `node --test` à la racine du dépôt.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readPosition, targetScroll } from "../static/seance-ancre.js";

// Même partition sur deux écrans : un ordinateur (lignes de 30 px, en-tête
// de 300 px) et un téléphone (texte replié : certaines lignes font deux
// rangées, police plus petite, en-tête de 420 px).
const heights = { pc: [20, 30, 30, 30, 20, 30, 30], tel: [18, 50, 25, 50, 18, 25, 50] };
function layout(hs, start, hidden = []) {
  let y = start;
  return hs.map((h, i) => {
    if (hidden.includes(i)) return { top: y, height: 0, visible: false };
    const a = { top: y, height: h, visible: true };
    y += h;
    return a;
  });
}
const pc = layout(heights.pc, 300);
const tel = layout(heights.tel, 420);

test("lecture : premier repère dont le bas dépasse le haut de l'écran", () => {
  // pc : repère 0 de 300 à 320, repère 1 de 320 à 350, repère 2 de 350 à 380
  assert.deepEqual(readPosition(pc, 320), { ligne: 1, part: 0 });
  assert.deepEqual(readPosition(pc, 335), { ligne: 1, part: 0.5 });
  assert.deepEqual(readPosition(pc, 350), { ligne: 2, part: 0 });
});

test("lecture : en-tête de la page, puis bas de page", () => {
  assert.deepEqual(readPosition(pc, 0), { ligne: 0, part: 0 });
  assert.deepEqual(readPosition(pc, 299), { ligne: 0, part: 0 });
  assert.deepEqual(readPosition(pc, 5000), { ligne: 6, part: 1 });
  assert.equal(readPosition([], 10), null);
});

test("même endroit du texte sur deux écrans différents", () => {
  for (const y of [300, 333, 365, 410, 459, 520]) {
    const p = readPosition(pc, y);
    const back = readPosition(tel, targetScroll(tel, p));
    assert.equal(back.ligne, p.ligne, `à ${y}px`);
    assert.ok(Math.abs(back.part - p.part) < 1e-9, `à ${y}px : ${back.part} ≠ ${p.part}`);
  }
});

test("cible : début de la partition et bornes", () => {
  // Début : la première ligne en haut de l'écran, l'en-tête (boutons) au-dessus.
  assert.equal(targetScroll(tel, { ligne: 0, part: 0 }), 420);
  assert.equal(targetScroll(pc, readPosition(pc, 0)), 300);
  assert.equal(targetScroll(layout(heights.tel, 420, [0]), { ligne: 0, part: 0 }), 420); // premier repère masqué : le suivant
  assert.equal(targetScroll(tel, { ligne: 1, part: 0.5 }), 420 + 18 + 25);
  assert.equal(targetScroll(tel, { ligne: 99, part: 0 }), tel[6].top); // partition plus courte : dernier repère
  assert.equal(targetScroll(tel, { ligne: 2, part: 7 }), tel[2].top + tel[2].height);
  assert.equal(targetScroll([], { ligne: 2, part: 0 }), null);
});

test("repère masqué : le repère visible suivant, à son début", () => {
  const masque = layout(heights.tel, 420, [3, 4]); // une ligne d'accords seuls masquée
  assert.equal(targetScroll(masque, { ligne: 3, part: 0.8 }), masque[5].top);
  assert.equal(readPosition(masque, masque[5].top).ligne, 5); // les repères masqués sont sautés
  const finMasquee = layout(heights.tel, 420, [6]);
  assert.equal(targetScroll(finMasquee, { ligne: 6, part: 0.2 }), finMasquee[5].top + finMasquee[5].height);
});
