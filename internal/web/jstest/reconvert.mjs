// Relit puis réécrit des partitions avec le modèle de l'éditeur visuel.
// Utilisé par le test Go TestEditeurVisuelAffichageIdentique :
//   node reconvert.mjs fichier.cho… → JSON { chemin: texte réécrit }
import { readFileSync } from "node:fs";
import { parse, serialize } from "../static/editor/model.js";

const out = {};
for (const path of process.argv.slice(2)) out[path] = serialize(parse(readFileSync(path, "utf8")));
process.stdout.write(JSON.stringify(out));
