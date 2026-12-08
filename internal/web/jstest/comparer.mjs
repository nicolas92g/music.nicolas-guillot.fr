// Compare les doigtés calculés (static/accords.js) à la base de référence
// (testdata/doigtes-reference.json, extraite de chords-db, licence MIT).
//
//   node internal/web/jstest/comparer.mjs            rapport résumé
//   node internal/web/jstest/comparer.mjs --details  avec chaque écart
//
// Mesures :
// - en tête : le premier doigté de la base est notre premier (ou dans nos 3
//   premiers) ; seuls comptent les accords dont ce doigté respecte nos règles ;
// - rappel : part des doigtés de la base conformes à nos règles qui sont parmi
//   nos propositions ;
// - écarts : pour chaque doigté de la base absent, la règle qui l'écarte, ou
//   « classé trop loin ».
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { chordFormula, evaluate, parseTab, voicings } from "../static/accords.js";

// Types d'accords courants (majeur, mineur, septièmes simples, sixtes,
// suspendus, add9, 9), mesurés à part : ce sont ceux qu'on joue le plus.
export const COMMON = /^[A-G][#b]?(|m|7|m7|maj7|6|m6|sus4|sus2|7sus4|add9|9)$/;

export function compare() {
  const ref = JSON.parse(readFileSync(new URL("testdata/doigtes-reference.json", import.meta.url), "utf8"));
  const r = { chords: 0, headComparable: 0, first: 0, top3: 0, commonComparable: 0, commonFirst: 0, conforming: 0, recalled: 0, rejected: {}, far: [], headMisses: [] };
  for (const [name, list] of Object.entries(ref.chords)) {
    const f = chordFormula(name);
    const ours = voicings(name).map((v) => v.tab);
    r.chords++;
    list.forEach((t, i) => {
      const e = evaluate(parseTab(t), f);
      if (!e.ok) {
        (r.rejected[e.reason] ||= []).push(`${name} ${t}`);
        return;
      }
      r.conforming++;
      if (ours.includes(t)) r.recalled++;
      else r.far.push(`${name} ${t} (nous : ${ours.slice(0, 4).join("  ")})`);
      if (i === 0) {
        r.headComparable++;
        if (ours[0] === t) r.first++;
        if (COMMON.test(name)) {
          r.commonComparable++;
          if (ours[0] === t) r.commonFirst++;
        }
        if (ours.slice(0, 3).includes(t)) r.top3++;
        else r.headMisses.push(`${name} : base ${t} | nous ${ours.slice(0, 4).join("  ")}`);
      }
    });
  }
  r.firstRate = r.first / r.headComparable;
  r.commonFirstRate = r.commonFirst / r.commonComparable;
  r.top3Rate = r.top3 / r.headComparable;
  r.recall = r.recalled / r.conforming;
  return r;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const r = compare();
  const pc = (x) => `${(100 * x).toFixed(0)} %`;
  console.log(`${r.chords} accords de la base de référence`);
  console.log(`premier doigté identique : ${r.first}/${r.headComparable} (${pc(r.firstRate)})`);
  console.log(`  dont accords courants : ${r.commonFirst}/${r.commonComparable} (${pc(r.commonFirstRate)})`);
  console.log(`premier doigté de la base dans nos 3 premiers : ${r.top3}/${r.headComparable} (${pc(r.top3Rate)})`);
  console.log(`rappel des doigtés conformes à nos règles : ${r.recalled}/${r.conforming} (${pc(r.recall)})`);
  console.log("doigtés de la base écartés par nos règles :");
  for (const [reason, l] of Object.entries(r.rejected).sort((a, b) => b[1].length - a[1].length)) {
    console.log(`  ${reason} : ${l.length}${process.argv.includes("--details") ? "\n    " + l.join("\n    ") : ""}`);
  }
  if (process.argv.includes("--details")) {
    console.log("premiers doigtés de la base hors de nos 3 premiers :\n  " + r.headMisses.join("\n  "));
    console.log("doigtés conformes classés trop loin :\n  " + r.far.join("\n  "));
  }
}
