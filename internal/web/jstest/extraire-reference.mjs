// Produit testdata/doigtes-reference.json, la base de doigtés de référence
// des tests, depuis la base libre chords-db (licence MIT) :
//
//   curl -sSfLO https://cdn.jsdelivr.net/npm/@tombatossals/chords-db@0.5.1/lib/guitar.json
//   node internal/web/jstest/extraire-reference.mjs guitar.json
//
// Seuls les accords dont le type est connu du site sont gardés, avec leurs
// doigtés en tablature compacte (cases absolues), dans l'ordre de la base : le
// premier est le doigté usuel.
import { readFileSync, writeFileSync } from "node:fs";
import { chordFormula, tab } from "../static/accords.js";

const SOURCE = "https://github.com/tombatossals/chords-db (version 0.5.1, lib/guitar.json)";
const LICENSE = `MIT License

Copyright (c) 2016 David Rubert

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.`;

// Suffixes de la base -> suffixes du site.
const SUFFIX = {
  major: "", minor: "m", dim: "dim", dim7: "dim7", sus2: "sus2", sus4: "sus4", "7sus4": "7sus4",
  aug: "aug", 6: "6", 69: "69", 7: "7", "7b5": "7b5", aug7: "7#5", 9: "9", "7b9": "7b9", "7#9": "7#9",
  11: "11", 13: "13", maj7: "maj7", maj9: "maj9", m6: "m6", m69: "m69", m7: "m7", m7b5: "m7b5",
  m9: "m9", m11: "m11", mmaj7: "mmaj7", add9: "add9", madd9: "madd9",
};

const db = JSON.parse(readFileSync(process.argv[2], "utf8"));
const chords = {};
for (const [key, list] of Object.entries(db.chords)) {
  const root = key.replace("sharp", "#");
  for (const c of list) {
    let name;
    if (c.suffix in SUFFIX) name = root + SUFFIX[c.suffix];
    else if (/^m?\/[A-G][#b]?$/.test(c.suffix)) name = root + c.suffix; // basse : « /E », « m/B »
    else continue;
    if (!chordFormula(name)) throw new Error(`type inconnu du site : ${name}`);
    chords[name] = c.positions.map((p) => tab(p.frets.map((f) => (f <= 0 ? f : f + p.baseFret - 1))));
  }
}
const out = { source: SOURCE, license: LICENSE, chords };
writeFileSync(new URL("testdata/doigtes-reference.json", import.meta.url), JSON.stringify(out, null, 1) + "\n");
console.log(`${Object.keys(chords).length} accords, ${Object.values(chords).flat().length} doigtés`);
