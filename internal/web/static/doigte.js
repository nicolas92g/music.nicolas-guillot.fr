// Bulle de doigté sur la page chanson : toucher un accord (ou le survoler à
// la souris) montre son schéma de doigté, avec les autres doigtés à parcourir.
// Le doigté est celui de l'accord affiché (transposé) : song.js écrit
// l'accord joué, en notation américaine, dans data-joue.
import { normalizeSuffix, voicings } from "./accords.js";
import { DOT_R, describe, layout } from "./doigte-schema.js";
import { parseChord } from "./transpose.js";

const STORAGE_KEY = "partitions.doigtes";
const OPEN_DELAY = 250; // ms de survol avant l'ouverture
const CLOSE_GRACE = 300; // ms pour passer de l'accord à la bulle
const SVG = "http://www.w3.org/2000/svg";

const article = document.querySelector("article.song");

// --- Choix mémorisés --------------------------------------------------------

function loadChoices() {
  try {
    const v = JSON.parse(localStorage.getItem(STORAGE_KEY) || "{}");
    return v && typeof v === "object" ? v : {};
  } catch {
    return {};
  }
}

function saveChoice(key, tab) {
  try {
    const all = loadChoices();
    all[key] = tab;
    localStorage.setItem(STORAGE_KEY, JSON.stringify(all));
  } catch {
    /* stockage indisponible : le choix vaut pour la page */
  }
}

// Clé d'un accord : écriture américaine, suffixe sans parenthèses.
function choiceKey(name) {
  if (!parseChord(name)) return name;
  const m = /^([A-G][#b]?)(.*?)(\/[A-G][#b]?)?$/.exec(name);
  return m ? m[1] + normalizeSuffix(m[2]) + (m[3] || "") : name;
}

// --- Schéma SVG -------------------------------------------------------------------

function svg(tag, attrs, text) {
  const e = document.createElementNS(SVG, tag);
  for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, String(v));
  if (text !== undefined) e.textContent = text;
  return e;
}

function diagram(name, v) {
  const g = layout(v);
  const root = svg("svg", {
    class: "doigte-schema",
    viewBox: `0 0 ${g.width} ${g.height}`,
    width: g.width,
    height: g.height,
    role: "img",
    "aria-label": describe(name, v),
  });
  for (const l of g.frets) root.append(svg("line", { ...l, class: "d-fret" }));
  if (g.nut) root.append(svg("line", { ...g.frets[0], class: "d-nut" }));
  for (const l of g.strings) root.append(svg("line", { ...l, class: "d-string" }));
  if (g.label) root.append(svg("text", { x: g.label.x, y: g.label.y, class: "d-label", "text-anchor": "end", "dominant-baseline": "central" }, g.label.text));
  for (const m of g.markers) {
    if (m.kind === "open") root.append(svg("circle", { cx: m.x, cy: m.y, r: 4, class: "d-open" }));
    else {
      root.append(svg("line", { x1: m.x - 4, y1: m.y - 4, x2: m.x + 4, y2: m.y + 4, class: "d-muted" }));
      root.append(svg("line", { x1: m.x - 4, y1: m.y + 4, x2: m.x + 4, y2: m.y - 4, class: "d-muted" }));
    }
  }
  for (const b of g.barres) {
    root.append(svg("rect", { x: b.x, y: b.y, width: b.width, height: b.height, rx: b.height / 2, class: "d-dot" }));
    root.append(svg("text", { x: b.tx, y: b.ty, class: "d-finger", "text-anchor": "middle", "dominant-baseline": "central" }, b.finger));
  }
  for (const d of g.dots) {
    root.append(svg("circle", { cx: d.x, cy: d.y, r: DOT_R, class: "d-dot" }));
    root.append(svg("text", { x: d.x, y: d.y, class: "d-finger", "text-anchor": "middle", "dominant-baseline": "central" }, d.finger));
  }
  return root;
}

// --- Bulle ----------------------------------------------------------------------------

const bubble = document.createElement("div");
bubble.className = "doigte";
bubble.setAttribute("role", "dialog");
bubble.hidden = true;
document.body.append(bubble);

let current = null; // { el, name, title, list, index, pinned }
let openTimer = 0;
let closeTimer = 0;

function el(tag, props = {}, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k === "class") e.className = v;
    else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else e.setAttribute(k, v);
  }
  e.append(...kids);
  return e;
}

function render() {
  const { title, list, index } = current;
  bubble.setAttribute("aria-label", `Doigté de ${title}`);
  const kids = [el("p", { class: "doigte-nom" }, title)];
  if (list.length === 0) {
    kids.push(el("p", { class: "doigte-vide" }, "Doigté non disponible"));
  } else {
    const v = list[index];
    kids.push(diagram(title, v), el("p", { class: "doigte-tab" }, v.tab));
    if (list.length > 1) {
      kids.push(el("div", { class: "doigte-nav" },
        el("button", { type: "button", "aria-label": "Doigté précédent", onclick: () => step(-1) }, "‹"),
        el("span", { class: "doigte-pos", "aria-live": "polite" }, `${index + 1}/${list.length}`),
        el("button", { type: "button", "aria-label": "Doigté suivant", onclick: () => step(1) }, "›")));
    }
  }
  bubble.replaceChildren(...kids);
}

function place() {
  const r = current.el.getBoundingClientRect();
  const w = bubble.offsetWidth;
  const h = bubble.offsetHeight;
  const margin = 8;
  let left = r.left + r.width / 2 - w / 2;
  left = Math.max(margin, Math.min(left, document.documentElement.clientWidth - w - margin));
  // Sous l'accord, ou au-dessus s'il n'y a pas la place en bas de l'écran.
  let top = r.bottom + 6;
  if (top + h > window.innerHeight - margin && r.top - 6 - h > margin) top = r.top - 6 - h;
  bubble.style.left = `${left + window.scrollX}px`;
  bubble.style.top = `${top + window.scrollY}px`;
}

function open(chordEl, pinned) {
  const name = chordEl.dataset.joue || chordEl.dataset.chord;
  const key = choiceKey(name);
  const list = voicings(name);
  const saved = loadChoices()[key];
  const index = Math.max(0, list.findIndex((v) => v.tab === saved));
  current = { el: chordEl, name, key, title: chordEl.textContent.trim(), list, index, pinned };
  render();
  bubble.hidden = false;
  place();
}

function close() {
  clearTimeout(openTimer);
  clearTimeout(closeTimer);
  bubble.hidden = true;
  current = null;
}

function step(d) {
  if (!current || current.list.length === 0) return;
  const n = current.list.length;
  current.index = (current.index + d + n) % n;
  current.pinned = true;
  saveChoice(current.key, current.list[current.index].tab);
  render();
  place();
}

// Un accord jouable : ni silence, ni accord invalide.
function chordFrom(target) {
  const c = target.closest?.(".c[data-chord]");
  if (!c || !article?.contains(c) || c.dataset.chord === "N.C.") return null;
  return c;
}

if (article) {
  document.documentElement.classList.add("doigtes");

  article.addEventListener("click", (e) => {
    const c = chordFrom(e.target);
    if (!c) return;
    if (current && current.el === c && current.pinned) close();
    else open(c, true);
  });

  // Survol : seulement à la souris (pointerType), ce qui vaut aussi pour un
  // ordinateur à écran tactile ; au doigt, le toucher passe par click.
  {
    article.addEventListener("pointerover", (e) => {
      const c = chordFrom(e.target);
      if (!c || e.pointerType !== "mouse") return;
      clearTimeout(closeTimer);
      if (current && current.el === c) return;
      clearTimeout(openTimer);
      openTimer = setTimeout(() => {
        if (!current || !current.pinned) open(c, false);
      }, OPEN_DELAY);
    });
    article.addEventListener("pointerout", (e) => {
      const c = chordFrom(e.target);
      if (!c || e.pointerType !== "mouse") return;
      clearTimeout(openTimer);
      if (current && !current.pinned) closeTimer = setTimeout(close, CLOSE_GRACE);
    });
    bubble.addEventListener("pointerenter", (e) => {
      if (e.pointerType === "mouse") clearTimeout(closeTimer);
    });
    bubble.addEventListener("pointerleave", (e) => {
      if (e.pointerType === "mouse" && current && !current.pinned) closeTimer = setTimeout(close, CLOSE_GRACE);
    });
  }

  // Toucher ailleurs ferme la bulle.
  document.addEventListener("pointerdown", (e) => {
    if (!current || bubble.contains(e.target) || chordFrom(e.target)) return;
    close();
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && current) close();
  });
  // Transposition, notation, taille : l'accord affiché a changé.
  document.addEventListener("partitions:accords", () => {
    if (current) close();
  });
  window.addEventListener("resize", () => {
    if (current) place();
  });
}
