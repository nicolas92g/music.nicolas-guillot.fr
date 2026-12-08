// Tests du schéma de doigté (static/doigte-schema.js).
import { test } from "node:test";
import assert from "node:assert/strict";
import { describe, layout } from "../static/doigte-schema.js";
import { parseTab, placeFingers } from "../static/accords.js";

const voicing = (t) => {
  const frets = parseTab(t);
  const h = placeFingers(frets);
  return { frets, fingers: h.fingers, barres: h.barres };
};

test("accord ouvert : sillet, ○ et ×, une pastille par case appuyée", () => {
  const g = layout(voicing("x02210"));
  assert.equal(g.start, 1);
  assert.equal(g.nut, true);
  assert.equal(g.label, null);
  assert.equal(g.strings.length, 6);
  assert.equal(g.frets.length, 6);
  assert.deepEqual(g.markers.map((m) => m.kind), ["muted", "open", "open"]);
  assert.deepEqual(g.dots.map((d) => d.finger), [2, 3, 1]);
  assert.equal(g.barres.length, 0);
  // La pastille du doigt 1 (case 1, corde de si) est au-dessus des cases 2.
  const [d2, , d1] = g.dots;
  assert.ok(d1.y < d2.y);
  assert.ok(d1.x > d2.x);
});

test("barré haut : case de départ, pas de sillet, barré et pastilles", () => {
  const g = layout(voicing("x 10 12 12 12 10"));
  assert.equal(g.start, 10);
  assert.equal(g.nut, false);
  assert.equal(g.label.text, "10 fr");
  assert.equal(g.barres.length >= 1, true);
  const b = g.barres[0];
  assert.equal(b.finger, 1);
  assert.ok(b.width > 60, "le barré couvre 5 cordes");
  for (const d of g.dots) assert.ok(d.y > b.y, "les cases 12 sont sous le barré");
});

test("schéma dans son cadre", () => {
  for (const t of ["x02210", "133211", "x 10 12 12 12 10", "8x887x", "xx0232"]) {
    const g = layout(voicing(t));
    for (const d of g.dots) {
      assert.ok(d.x > 0 && d.x < g.width && d.y > 0 && d.y < g.height, `${t} : pastille hors cadre`);
    }
  }
});

test("description pour les lecteurs d'écran", () => {
  const text = describe("Lam", voicing("x02210"));
  assert.match(text, /^Lam : mi grave étouffée ; la à vide ; ré case 2, majeur ; sol case 2, annulaire ; si case 1, index ; mi aigu à vide$/);
  assert.match(describe("Fa", voicing("133211")), /barré index case 1/);
});
