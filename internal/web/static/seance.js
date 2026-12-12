// Séance de défilement partagé, sur les pages de lecture du site (chargé
// seulement pour un participant : <body data-seance="pilote|suiveur">).
//
// - Flux d'événements (EventSource) de la chanson ouverte : positions des
//   pilotes, nombre de présents, chanson du pilote, fin de séance. Hors
//   chanson (accueil, listes), seulement la chanson du pilote et la fin.
// - Suiveur qui n'est pas sur la chanson du pilote : « Rejoindre le pilote ».
// - Pilote : son défilement est envoyé (au plus toutes les 100 ms) ; il suit
//   aussi les autres pilotes, sauf pendant qu'il fait lui-même défiler.
// - Suiveur : son écran suit ; s'il fait défiler lui-même, le suivi se met en
//   pause jusqu'à « Reprendre le suivi ».
// - Écran maintenu allumé (Wake Lock) tant que la page est visible.
// Les positions sont calées sur les repères de la partition (seance-ancre.js).
import { readPosition, targetScroll } from "./seance-ancre.js";

const body = document.body;
const isAdmin = "seanceAdmin" in body.dataset;
// Identifiant de la chanson ouverte (« artiste/titre »), vide hors chanson.
const song = document.querySelector("article.song[data-chanson]")?.dataset.chanson || "";
const anchors = [...document.querySelectorAll("[data-r]")];

const SEND_EVERY = 100; // ms entre deux envois d'un pilote
const GESTURE_GRACE = 1000; // ms pendant lesquels un geste local l'emporte
const SETTLE = 150; // ms sans défilement : un défilement appliqué est fini

let role = body.dataset.seance;
let source = null;
let ended = false;
let present = 0;
let pilot = { chanson: "" }; // chanson du pilote : { chanson, titre }
let latest = null; // dernière position reçue
let paused = false;
let applying = false;
let settleTimer = 0;
let lastGesture = 0;
let sendTimer = 0;
let lastSent = "";
let lock = null;
let wakeUnsupported = !("wakeLock" in navigator);

// --- Mesure et application des positions ----------------------------------------

function measure() {
  return anchors.map((el) => {
    const rects = el.getClientRects();
    if (rects.length === 0) return { top: 0, height: 0, visible: false };
    const r = el.getBoundingClientRect();
    return { top: r.top + window.scrollY, height: r.height, visible: true };
  });
}

function settled() {
  applying = false;
}

function apply(pos) {
  const target = targetScroll(measure(), pos);
  if (target === null) return;
  const max = document.documentElement.scrollHeight - window.innerHeight;
  // Arrondi au pixel supérieur : le navigateur tronque un défilement
  // fractionnaire (mise en page à fractions de pixel, taille A−/A+…), ce qui
  // laisserait le suiveur un pixel avant la ligne du pilote.
  const top = Math.max(0, Math.min(Math.ceil(target), max));
  const delta = Math.abs(top - window.scrollY);
  if (delta < 1) return;
  applying = true;
  clearTimeout(settleTimer);
  settleTimer = setTimeout(settled, delta < window.innerHeight ? 600 : SETTLE * 2);
  window.scrollTo({ top, behavior: delta < window.innerHeight ? "smooth" : "instant" });
}

// Début du suivi sans position reçue (aucun pilote n'a encore défilé) :
// le début de la partition, en haut de l'écran.
const START = { ligne: 0, part: 0 };

function receive(pos) {
  latest = pos;
  if (role === "suiveur" && paused) return;
  if (role === "pilote" && Date.now() - lastGesture < GESTURE_GRACE) return;
  apply(pos);
}

// --- Défilement local ----------------------------------------------------------------

// Un geste de l'utilisateur interrompt un défilement appliqué : ce qui suit
// est son propre défilement.
function gesture() {
  lastGesture = Date.now();
  if (applying) { applying = false; clearTimeout(settleTimer); }
}
for (const type of ["touchstart", "touchmove", "wheel"]) {
  window.addEventListener(type, gesture, { passive: true });
}
window.addEventListener("pointerdown", (e) => {
  // Un clic sur la pastille, le panneau, un accord ou sa bulle de doigté
  // n'est pas un défilement.
  if (!e.target.closest(".seance-dock, .seance-panel, .doigte, .c")) gesture();
}, { passive: true });
window.addEventListener("keydown", (e) => {
  if (["ArrowUp", "ArrowDown", "PageUp", "PageDown", "Home", "End", " "].includes(e.key)) gesture();
});

window.addEventListener("scroll", () => {
  if (applying) {
    // Défilement provoqué ici : jamais renvoyé. Fini après un court calme
    // (ou à « scrollend » quand le navigateur le connaît).
    clearTimeout(settleTimer);
    settleTimer = setTimeout(settled, SETTLE);
    return;
  }
  if (ended || source === null || !song) return;
  if (Date.now() - lastGesture > GESTURE_GRACE) {
    // Sans geste : le navigateur a corrigé la position après un changement de
    // mise en page (accords masqués, taille, transposition) ; pas un défilement.
    relayout();
    return;
  }
  lastGesture = Date.now(); // inertie du défilement au doigt
  if (role === "pilote") scheduleSend();
  else if (!paused && present > 1) setPaused(true);
}, { passive: true });

// Après un changement de mise en page, le suiveur se recale sur la dernière
// position reçue : la ligne suivie a pu bouger.
let relayoutTimer = 0;
function relayout() {
  clearTimeout(relayoutTimer);
  relayoutTimer = setTimeout(() => {
    if (!ended && role === "suiveur" && !paused && latest) apply(latest);
  }, SETTLE);
}
const article = document.querySelector("article.song");
if (article && "ResizeObserver" in window) new ResizeObserver(relayout).observe(article);
window.addEventListener("scrollend", () => { if (applying) { clearTimeout(settleTimer); settled(); } });

function scheduleSend() {
  if (sendTimer) return;
  sendTimer = setTimeout(() => { sendTimer = 0; sendPosition(); }, SEND_EVERY);
}

async function sendPosition(force = false) {
  if (ended || role !== "pilote" || !song) return;
  const p = readPosition(measure(), window.scrollY);
  if (p === null) return;
  const payload = JSON.stringify({ chanson: song, ligne: p.ligne, part: Math.round(p.part * 10000) / 10000 });
  if (payload === lastSent && !force) return;
  lastSent = payload;
  const res = await post("/seance/position", payload);
  if (res && res.status === 401) end();
}

function post(url, payload) {
  return fetch(url, { method: "POST", headers: { "Content-Type": "application/json" }, body: payload, credentials: "same-origin" })
    .catch(() => null);
}

// --- Flux d'événements -------------------------------------------------------------

function connect() {
  if (ended) return;
  source = new EventSource("/seance/flux?chanson=" + encodeURIComponent(song));
  source.addEventListener("position", (e) => {
    try { receive(JSON.parse(e.data)); } catch { /* ignoré */ }
  });
  source.addEventListener("presence", (e) => {
    const n = Number(e.data);
    // Quelqu'un arrive sur la chanson : un pilote lui donne sa position.
    if (role === "pilote" && n > present && present > 0) sendPosition(true);
    present = n;
    render();
  });
  source.addEventListener("pilote", (e) => {
    try { pilot = JSON.parse(e.data); } catch { pilot = { chanson: "" }; }
    render();
  });
  source.addEventListener("fin", (e) => {
    if (e.data === "remplace") {
      // Le même participant a ouvert la séance ailleurs (autre onglet).
      source.close();
      source = null;
      render();
    } else {
      end();
    }
  });
  source.addEventListener("error", () => {
    // Coupure : EventSource se reconnecte seul. Refus (séance inconnue,
    // serveur redémarré) : le flux est fermé, la séance est finie.
    if (source && source.readyState === EventSource.CLOSED) end();
  });
}

function end() {
  ended = true;
  if (source) source.close();
  source = null;
  release();
  body.removeAttribute("data-seance");
  dock.remove();
  panel.remove();
}

// --- Écran allumé ------------------------------------------------------------------

async function wake() {
  // Écran allumé seulement sur une chanson : c'est là qu'on joue.
  if (!song || wakeUnsupported || ended || lock || document.visibilityState !== "visible") return;
  try {
    lock = await navigator.wakeLock.request("screen");
    lock.addEventListener("release", () => { lock = null; });
  } catch {
    wakeUnsupported = true;
    render();
  }
}

function release() {
  if (lock) lock.release().catch(() => {});
  lock = null;
}

document.addEventListener("visibilitychange", () => {
  if (document.visibilityState !== "visible") return;
  wake();
  if (!ended && source === null) { connect(); render(); }
});

// --- Pastille et panneau -------------------------------------------------------------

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

const pill = el("button", { type: "button", class: "seance-pill", "aria-expanded": "false", "aria-controls": "seance-panel" });
const resume = el("button", { type: "button", class: "seance-resume", onclick: () => setPaused(false) }, "Reprendre le suivi");
const joinPilot = el("a", { class: "seance-join-pilot" });
const panel = el("div", { class: "seance-panel", id: "seance-panel", role: "dialog", "aria-label": "Séance de défilement partagé" });
pill.addEventListener("click", () => {
  const open = panel.hidden;
  panel.hidden = !open;
  pill.setAttribute("aria-expanded", String(open));
});
panel.hidden = true;

function setPaused(p) {
  paused = p;
  if (!p) apply(latest || START);
  render();
}

async function setRole(r) {
  if (r === role) return;
  const res = await post("/seance/role", JSON.stringify({ role: r }));
  if (!res) return;
  if (res.status === 401) { end(); return; }
  if (!res.ok) return;
  role = r;
  body.dataset.seance = r;
  paused = false;
  if (r === "pilote") sendPosition(true);
  else apply(latest || START);
  render();
}

async function leave() {
  await post("/seance/quitter", "{}");
  end();
}

function render() {
  if (ended) return;
  const where = source === null ? "suivie dans un autre onglet"
    : !song ? "aucune chanson ouverte"
      : present > 1 ? `${present} sur cette chanson` : "seul sur cette chanson";
  pill.textContent = `⇅ ${role === "pilote" ? "Pilote" : "Suiveur"} · ${where}`;
  pill.classList.toggle("active", source !== null && present > 1);
  resume.hidden = !(role === "suiveur" && paused);
  // Suiveur ailleurs que sur la chanson du pilote : lien pour l'y rejoindre.
  const away = role === "suiveur" && source !== null && pilot.chanson && pilot.chanson !== song;
  joinPilot.hidden = !away;
  if (away) {
    joinPilot.href = "/" + pilot.chanson;
    joinPilot.textContent = `Rejoindre le pilote · ${pilot.titre || pilot.chanson}`;
  }

  const roles = el("div", { class: "seance-roles", role: "group", "aria-label": "Rôle" },
    ...["pilote", "suiveur"].map((r) => el("button", {
      type: "button", "aria-pressed": String(r === role), onclick: () => setRole(r),
    }, r === "pilote" ? "Pilote" : "Suiveur")));
  const help = role === "pilote"
    ? "Votre défilement est suivi par les autres participants de cette chanson."
    : "Votre écran suit les pilotes de cette chanson. Faire défiler vous-même met le suivi en pause.";
  const kids = [el("p", { class: "seance-help" }, help), roles];
  if (source === null) kids.push(el("button", { type: "button", onclick: () => { connect(); render(); } }, "Suivre ici"));
  if (wakeUnsupported) kids.push(el("p", { class: "seance-help" }, "Ce navigateur ne peut pas garder l'écran allumé : il peut se mettre en veille."));
  if (isAdmin) kids.push(el("a", { href: "/seance" }, "Gérer la séance (invitation, fin)"));
  kids.push(el("button", { type: "button", class: "seance-leave", onclick: leave }, "Quitter la séance"));
  panel.replaceChildren(...kids);
}

const dock = el("div", { class: "seance-dock" }, joinPilot, resume, pill);
document.body.append(panel, dock);
connect();
render();
wake();
// Suiveur qui ouvre une chanson : le début de la partition en haut de
// l'écran, en attendant la position du pilote.
if (role === "suiveur" && song && anchors.length) requestAnimationFrame(() => { if (!latest) apply(START); });
