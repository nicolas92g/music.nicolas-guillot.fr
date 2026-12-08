// Différences entre deux textes, pour montrer la retouche proposée par l'IA
// avant de l'appliquer. Logique pure, sans accès au DOM (testée par node --test).
//
// diffLines(avant, après) → lignes :
//   { op: "same",   a, b }          a, b : { n, text } (n : numéro de ligne, à partir de 1)
//   { op: "del",    a }             ligne retirée
//   { op: "add",    b }             ligne ajoutée
//   { op: "change", a, b, parts }   ligne modifiée ; parts : morceaux { op: "same"|"del"|"add", text }
// fold(lignes) remplace les longues parties inchangées par { op: "fold", count }.

/** Lignes d'un texte, sans la ligne vide qui suit le dernier saut de ligne. */
export function splitLines(text) {
  const lines = text.replace(/\r\n?/gu, "\n").split("\n");
  if (lines.length > 0 && lines[lines.length - 1] === "") lines.pop();
  return lines;
}

/**
 * Plus longue sous-suite commune de deux listes : renvoie les opérations
 * « same », « del », « add » dans l'ordre, avec les indices dans a et b. Le
 * début et la fin communs sont retirés avant le calcul, qui reste en O(n·m)
 * sur la partie qui diffère.
 */
function lcs(a, b, eq = (x, y) => x === y) {
  let start = 0;
  while (start < a.length && start < b.length && eq(a[start], b[start])) start++;
  let endA = a.length, endB = b.length;
  while (endA > start && endB > start && eq(a[endA - 1], b[endB - 1])) { endA--; endB--; }
  const n = endA - start, m = endB - start;
  // len[i][j] : longueur commune de a[start+i..] et b[start+j..]
  const len = Array.from({ length: n + 1 }, () => new Uint32Array(m + 1));
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      len[i][j] = eq(a[start + i], b[start + j]) ? len[i + 1][j + 1] + 1 : Math.max(len[i + 1][j], len[i][j + 1]);
    }
  }
  const ops = [];
  for (let k = 0; k < start; k++) ops.push({ op: "same", i: k, j: k });
  let i = 0, j = 0;
  while (i < n || j < m) {
    if (i < n && j < m && eq(a[start + i], b[start + j])) { ops.push({ op: "same", i: start + i, j: start + j }); i++; j++; }
    else if (i < n && (j === m || len[i + 1][j] >= len[i][j + 1])) { ops.push({ op: "del", i: start + i }); i++; } // retrait d'abord
    else { ops.push({ op: "add", j: start + j }); j++; }
  }
  for (let k = 0; k < a.length - endA; k++) ops.push({ op: "same", i: endA + k, j: endB + k });
  return ops;
}

/** Morceaux d'une ligne : accords [..], espaces, mots (coupés avant un accord). */
export function tokens(line) {
  return line.match(/\[[^\]]*\]|\s+|[^\s[]+|\[/gu) || [];
}

/** Différence de deux lignes, morceau par morceau (morceaux voisins de même nature fusionnés). */
export function diffTokens(x, y) {
  const a = tokens(x), b = tokens(y);
  const parts = [];
  for (const o of lcs(a, b)) {
    const text = o.op === "add" ? b[o.j] : a[o.i];
    const last = parts[parts.length - 1];
    if (last && last.op === o.op) last.text += text;
    else parts.push({ op: o.op, text });
  }
  return parts;
}

/** Part du texte commun aux deux lignes (0 à 1), pour décider de les apparier. */
function similarity(parts) {
  let same = 0, total = 0;
  for (const p of parts) {
    const n = Array.from(p.text.trim()).length;
    total += n;
    if (p.op === "same") same += n;
  }
  return total === 0 ? 1 : (2 * same) / (total + same);
}

/** Différence ligne par ligne de deux textes. */
export function diffLines(before, after) {
  const a = splitLines(before), b = splitLines(after);
  const out = [];
  let dels = [], adds = [];
  const flush = () => {
    // Retraits et ajouts voisins : appariés en lignes modifiées s'ils se ressemblent.
    const k = Math.min(dels.length, adds.length);
    const paired = [];
    for (let p = 0; p < k; p++) {
      const parts = diffTokens(a[dels[p]], b[adds[p]]);
      paired.push(similarity(parts) >= 0.4 ? parts : null);
    }
    for (let p = 0; p < Math.max(dels.length, adds.length); p++) {
      if (p < k && paired[p]) {
        out.push({ op: "change", a: { n: dels[p] + 1, text: a[dels[p]] }, b: { n: adds[p] + 1, text: b[adds[p]] }, parts: paired[p] });
        continue;
      }
      if (p < dels.length) out.push({ op: "del", a: { n: dels[p] + 1, text: a[dels[p]] } });
      if (p < adds.length) out.push({ op: "add", b: { n: adds[p] + 1, text: b[adds[p]] } });
    }
    dels = [];
    adds = [];
  };
  for (const o of lcs(a, b)) {
    if (o.op === "del") { dels.push(o.i); continue; }
    if (o.op === "add") { adds.push(o.j); continue; }
    flush();
    out.push({ op: "same", a: { n: o.i + 1, text: a[o.i] }, b: { n: o.j + 1, text: b[o.j] } });
  }
  flush();
  return out;
}

/** Vrai si la différence contient au moins une ligne retirée, ajoutée ou modifiée. */
export const hasChanges = (lines) => lines.some((l) => l.op !== "same");

/**
 * Replie les parties inchangées de plus de `min` lignes : il en reste `context`
 * ligne de chaque côté d'une modification, le reste devient { op: "fold", count }.
 */
export function fold(lines, { context = 1, min = 3 } = {}) {
  const out = [];
  let i = 0;
  while (i < lines.length) {
    if (lines[i].op !== "same") { out.push(lines[i++]); continue; }
    let j = i;
    while (j < lines.length && lines[j].op === "same") j++;
    const run = lines.slice(i, j);
    const head = i > 0 ? context : 0; // contexte après la modification précédente
    const tail = j < lines.length ? context : 0; // contexte avant la suivante
    if (run.length > min && run.length > head + tail) {
      out.push(...run.slice(0, head), { op: "fold", count: run.length - head - tail }, ...run.slice(run.length - tail));
    } else {
      out.push(...run);
    }
    i = j;
  }
  return out;
}
