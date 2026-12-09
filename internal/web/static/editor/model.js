// Modèle de chanson pour l'éditeur visuel : conversion texte ChordPro ↔
// modèle, sans perte. Logique pure, sans accès au DOM (testée par node --test).
//
// La lecture suit exactement le parseur Go (internal/chordpro/parse.go), pour
// que la page affichée soit la même avant et après un passage par l'éditeur.
// Tout ce que l'éditeur ne représente pas (# commentaires, directives
// inconnues…) devient une ligne « brute », recopiée telle quelle à sa place.
//
// Modèle :
//   { meta: { title, artist, styles[], capo, key, favorite, retired, syncChorus, syncVerses },
//     items: [Section | Grid | Recall | Raw] }
//   Section = { type: "section", kind: "verse"|"chorus"|"bridge"|"none", label, lines: [Line] }
//             (kind "none" : lignes hors de toute section, sans directive)
//   Line    = { type: "lyrics", text, chords: [{ pos, name }] }   pos en points de code
//           | { type: "comment", text, directive } | { type: "empty" } | { type: "raw", text }
//   Grid    = { type: "grid", label, rows: [Row] }
//   Row     = { measures: [[beat]], note }   beat : accord, ou "." (prolongation)
//           | { raw: text } | { comment: text, directive }
//   Recall  = { type: "recall", label }       rappel du refrain : {chorus}
//   Raw     = { type: "raw", text }
//
// Numéros de ligne : parse note sur chaque ligne, rangée et élément son
// numéro dans le texte lu (propriété « src », non énumérable : absente des
// comparaisons et des copies) ; serialize(model, numbers) donne ceux du texte
// produit. L'éditeur les affiche dans la marge.

export const SYNC_CHORUS = "refrains";
export const SYNC_VERSES = "couplets";

const OPEN = {
  start_of_verse: "verse", sov: "verse",
  start_of_chorus: "chorus", soc: "chorus",
  start_of_bridge: "bridge", sob: "bridge",
};
const OPEN_GRID = new Set(["start_of_grid", "sog"]);
const CLOSE = new Set(["end_of_verse", "eov", "end_of_chorus", "eoc", "end_of_bridge", "eob", "end_of_grid", "eog"]);
const COMMENT = new Set(["comment", "c", "comment_italic", "ci", "comment_box", "cb", "highlight"]);
const KIND_NAME = { verse: "verse", chorus: "chorus", bridge: "bridge" };

/** Nombre de points de code (et non d'unités UTF-16) d'un texte. */
export const length = (s) => Array.from(s).length;

/** Sépare « nom: valeur » ou « nom valeur » (comme splitDirective en Go). */
function splitDirective(inner) {
  inner = inner.trim();
  const colon = inner.indexOf(":");
  if (colon >= 0) return [inner.slice(0, colon).trim().toLowerCase(), inner.slice(colon + 1).trim()];
  const m = /[ \t]/.exec(inner);
  if (m) return [inner.slice(0, m.index).toLowerCase(), inner.slice(m.index + 1).trim()];
  return [inner.toLowerCase(), ""];
}

function splitMeta(value) {
  value = value.trim();
  const m = /[ \t]/.exec(value);
  if (!m) return [value.toLowerCase(), ""];
  return [value.slice(0, m.index).toLowerCase(), value.slice(m.index + 1).trim()];
}

/** Ligne de paroles « Quand le so[Em]leil » → { text, chords } (comme parseLyrics en Go). */
export function parseLyricsLine(raw) {
  let s = raw.replaceAll("\t", " ").replace(/ +$/u, "");
  let text = "";
  const chords = [];
  while (s !== "") {
    const open = s.indexOf("[");
    if (open < 0) { text += s; break; }
    const end = s.indexOf("]", open);
    if (end < 0) { text += s; break; }
    text += s.slice(0, open);
    const name = s.slice(open + 1, end).trim();
    if (name !== "") chords.push({ pos: length(text), name });
    s = s.slice(end + 1);
  }
  return { type: "lyrics", text, chords };
}

/** Ligne de grille « | G . . . | Em . . . | x2 » (comme parseGridRow en Go). */
function parseGridRow(line) {
  const parts = line.split("|");
  if (parts.length === 1) return { measures: [parseMeasure(parts[0])], note: "" };
  const measures = [];
  const notes = [];
  parts.forEach((part, i) => {
    if (i === 0 || i === parts.length - 1) {
      const t = part.trim().replace(/^:+|:+$/gu, "").trim();
      if (t !== "") notes.push(t);
      return;
    }
    const m = parseMeasure(part);
    if (m.length > 0) measures.push(m);
  });
  return { measures, note: notes.join(" ") };
}

function parseMeasure(s) {
  const beats = [];
  for (let tok of s.split(/\s+/u)) {
    tok = tok.replace(/^\[+|\]+$/gu, "");
    if (tok === "" || tok === ":") continue;
    beats.push(tok === "." || tok === "/" ? "." : tok);
  }
  return beats;
}

/** Note le numéro de ligne source d'un objet du modèle (non énumérable). */
function mark(obj, n) {
  Object.defineProperty(obj, "src", { value: n, writable: true, configurable: true, enumerable: false });
  return obj;
}

/** Analyse un texte ChordPro. Ne lève jamais d'exception. */
export function parse(input) {
  const meta = { title: "", artist: "", styles: [], capo: 0, key: "", favorite: false, retired: false, syncChorus: false, syncVerses: false };
  const items = [];
  let cur = null; // section ou grille en cours
  let explicit = false; // ouverte par une directive start_of_*

  const flush = () => {
    const b = cur;
    cur = null;
    explicit = false;
    if (!b) return;
    if (b.type === "section") {
      trimEmpty(b.lines);
      if (b.lines.length === 0 && (b.kind === "none" || b.label === "") && !b.explicit) return;
      delete b.explicit;
    }
    items.push(b);
  };
  const section = () => {
    if (!cur || cur.type !== "section") {
      flush();
      cur = mark({ type: "section", kind: "none", label: "", lines: [] }, n);
      explicit = false;
    }
    return cur;
  };
  // Ligne que l'éditeur ne représente pas : recopiée à sa place.
  const raw = (text) => {
    if (cur && cur.type === "section") cur.lines.push(mark({ type: "raw", text }, n));
    else if (cur && cur.type === "grid") cur.rows.push(mark({ raw: text }, n));
    else items.push(mark({ type: "raw", text }, n));
  };

  const lines = input.replace(/^﻿/u, "").split("\n").map((l) => l.replace(/\r$/u, ""));
  if (lines.length > 0 && lines[lines.length - 1] === "") lines.pop(); // fin de fichier
  let n = 0; // numéro de la ligne en cours (à partir de 1)
  for (const line of lines) {
    n++;
    const t = line.trim();
    if (t.startsWith("#")) { raw(line); continue; }
    if (t.startsWith("{") && t.endsWith("}")) {
      const [name, value] = splitDirective(t.slice(1, -1));
      directive(name, value, line);
      continue;
    }
    if (t === "") {
      if (cur && cur.type === "section") cur.lines.push(mark({ type: "empty" }, n));
      continue;
    }
    if (cur && cur.type === "grid") { cur.rows.push(mark(parseGridRow(t), n)); continue; }
    section().lines.push(mark(parseLyricsLine(line), n));
  }
  flush();
  return { meta, items };

  function directive(name, value, line) {
    switch (name) {
      case "title": case "t":
        if (meta.title === "") meta.title = value; else raw(line);
        return;
      case "artist":
        if (meta.artist === "") meta.artist = value; else raw(line);
        return;
      case "key":
        if (meta.key === "") meta.key = value; else raw(line);
        return;
      case "capo": {
        const n = /^[+-]?\d+$/u.test(value) ? Number(value) : NaN;
        if (n > 0) meta.capo = n; // comme en Go : la dernière valeur valide l'emporte
        return;
      }
      case "meta": {
        const [k, v] = splitMeta(value);
        if (k === "style" && v !== "") {
          if (!meta.styles.some((s) => s.toLowerCase() === v.toLowerCase())) meta.styles.push(v);
        } else if (k === "favori") {
          meta.favorite = true;
          meta.retired = false; // les deux marques s'excluent : favorite
        } else if (k === "retrait") {
          meta.retired = !meta.favorite;
        } else if (k === "synchro" && v.toLowerCase() === SYNC_CHORUS) {
          meta.syncChorus = true;
        } else if (k === "synchro" && v.toLowerCase() === SYNC_VERSES) {
          meta.syncVerses = true;
        } else {
          raw(line);
        }
        return;
      }
    }
    if (name in OPEN) {
      flush();
      cur = mark({ type: "section", kind: OPEN[name], label: value, lines: [], explicit: true }, n);
      explicit = true;
      return;
    }
    if (OPEN_GRID.has(name)) {
      flush();
      cur = mark({ type: "grid", label: value, rows: [] }, n);
      explicit = true;
      return;
    }
    if (CLOSE.has(name)) {
      if (explicit) flush(); else raw(line);
      return;
    }
    if (name === "chorus") {
      if (explicit) { raw(line); return; } // ignoré dans une section ouverte
      flush();
      items.push(mark({ type: "recall", label: value }, n));
      return;
    }
    if (COMMENT.has(name)) {
      if (value === "") { raw(line); return; }
      if (cur && cur.type === "grid") { cur.rows.push(mark({ comment: value, directive: name }, n)); return; }
      section().lines.push(mark({ type: "comment", text: value, directive: name }, n));
      return;
    }
    raw(line);
  }
}

function trimEmpty(lines) {
  while (lines.length > 0 && lines[0].type === "empty") lines.shift();
  while (lines.length > 0 && lines[lines.length - 1].type === "empty") lines.pop();
}

/** Écrit une ligne de paroles : les accords sont insérés à leur position. */
export function serializeLyrics(line) {
  const chars = Array.from(line.text);
  const byPos = new Map();
  for (const c of line.chords) {
    const p = Math.max(0, Math.min(c.pos, chars.length));
    if (!byPos.has(p)) byPos.set(p, []);
    byPos.get(p).push(c.name);
  }
  let out = "";
  for (let i = 0; i <= chars.length; i++) {
    for (const name of byPos.get(i) || []) out += `[${name}]`;
    if (i < chars.length) out += chars[i];
  }
  return out.replace(/ +$/u, "");
}

function serializeRow(row) {
  if ("raw" in row) return row.raw;
  if ("comment" in row) return `{${row.directive || "comment"}: ${row.comment}}`;
  const measures = row.measures.filter((m) => m.length > 0); // mesure vidée dans l'éditeur
  if (measures.length === 0) return row.note ? `| ${row.note}` : "";
  let out = "| " + measures.map((m) => m.join(" ")).join(" | ") + " |";
  if (row.note) out += " " + row.note;
  return out;
}

function serializeLine(l) {
  switch (l.type) {
    case "lyrics": return serializeLyrics(l);
    case "comment": return `{${l.directive || "comment"}: ${l.text}}`;
    case "empty": return "";
    default: return l.text;
  }
}

const directiveWithLabel = (name, label) => (label ? `{${name}: ${label}}` : `{${name}}`);

/**
 * Écrit le modèle en texte ChordPro (terminé par un saut de ligne). Si
 * numbers (un Map) est fourni, il reçoit le numéro de ligne produit de chaque
 * élément, ligne et rangée du modèle.
 */
export function serialize(model, numbers = null) {
  const { meta, items } = model;
  const out = [];
  const put = (obj, text) => { out.push(text); if (numbers) numbers.set(obj, out.length); };
  // Commentaires personnels (#) du tout début : gardés en tête. Les autres
  // lignes brutes (dont un second {title}, ignoré par le site) viennent après
  // les métadonnées, pour ne jamais prendre leur place.
  let i = 0;
  for (; i < items.length && items[i].type === "raw" && items[i].text.trim().startsWith("#"); i++) put(items[i], items[i].text);

  if (meta.title) out.push(`{title: ${meta.title}}`);
  if (meta.artist) out.push(`{artist: ${meta.artist}}`);
  for (const s of meta.styles) out.push(`{meta: style ${s}}`);
  if (meta.capo > 0) out.push(`{capo: ${meta.capo}}`);
  if (meta.key) out.push(`{key: ${meta.key}}`);
  if (meta.favorite) out.push("{meta: favori}");
  else if (meta.retired) out.push("{meta: retrait}");
  if (meta.syncChorus) out.push(`{meta: synchro ${SYNC_CHORUS}}`);
  if (meta.syncVerses) out.push(`{meta: synchro ${SYNC_VERSES}}`);

  let prevRaw = false;
  for (; i < items.length; i++) {
    const it = items[i];
    // Une ligne vide sépare les blocs ; les lignes brutes consécutives restent groupées.
    if (!(it.type === "raw" && prevRaw)) out.push("");
    prevRaw = it.type === "raw";
    switch (it.type) {
      case "raw":
        put(it, it.text);
        break;
      case "recall":
        put(it, directiveWithLabel("chorus", it.label));
        break;
      case "grid":
        put(it, directiveWithLabel("start_of_grid", it.label));
        for (const r of it.rows) {
          const s = serializeRow(r);
          if (s !== "") put(r, s);
        }
        out.push("{end_of_grid}");
        break;
      case "section": {
        const lines = it.lines.slice();
        trimEmpty(lines);
        if (it.kind === "none") {
          if (numbers && lines.length > 0) numbers.set(it, out.length + 1);
          for (const l of lines) put(l, serializeLine(l));
        } else {
          const k = KIND_NAME[it.kind];
          put(it, directiveWithLabel(`start_of_${k}`, it.label));
          for (const l of lines) put(l, serializeLine(l));
          out.push(`{end_of_${k}}`);
        }
        break;
      }
    }
  }
  while (out.length > 0 && out[out.length - 1] === "") out.pop();
  return out.join("\n") + "\n";
}

/** Copie profonde d'un modèle (les modèles sont de simples données JSON). */
export const clone = (m) => JSON.parse(JSON.stringify(m));
