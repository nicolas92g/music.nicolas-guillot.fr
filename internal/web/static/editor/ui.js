// Éditeur visuel de partition (page de modification et page /nouvelle).
//
// La zone de texte ChordPro du formulaire reste la seule donnée envoyée : cet
// éditeur la lit (parse), la montre sous forme de sections, de lignes et
// d'accords, et la réécrit (serialize) au changement d'onglet et à l'envoi.
// Le texte n'est réécrit que si quelque chose a été modifié dans l'éditeur
// visuel : ouvrir puis enregistrer ne reformate pas le fichier.
//
// Deux modes : « Accords » (toucher une lettre pour poser un accord, toucher
// un accord pour le renommer, le déplacer ou le supprimer) et « Paroles »
// (un champ par ligne). La logique (modèle, syllabes, synchronisation) est
// dans les modules voisins, testés avec node --test.

import { parse, serialize, clone } from "./model.js";
import { remapChords } from "./lyrics.js";
import { syllables } from "./syllables.js";
import {
  syncVerses, syncChoruses, markCorrections, clearCorrections, versesWouldChange,
  differentChoruses, verses, lyricLines,
} from "./sync.js";
import { parseChord, parseKey, toUS, translateChord, translateKey } from "../transpose.js";
import { initRetouche } from "./retouche.js";

const NOTATION_KEY = "partitions.notation"; // partagé avec la page chanson
const NO_CHORD = "N.C.";
const KINDS = { verse: "Couplet", chorus: "Refrain", bridge: "Pont", none: "Sans section" };
const finePointer = window.matchMedia("(pointer: fine)").matches;

// --- Petits outils -------------------------------------------------------------------

/** Crée un élément : h("button", { class: "x", onclick: f }, "texte"). */
function h(tag, props = {}, ...kids) {
  const el = document.createElement(tag);
  if (tag === "button") el.type = "button"; // jamais d'envoi du formulaire
  for (const [k, v] of Object.entries(props)) {
    if (v === null || v === undefined || v === false) continue;
    if (k === "class") el.className = v;
    else if (k === "text") el.textContent = v;
    else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else if (k in el && !k.includes("-")) el[k] = v;
    else el.setAttribute(k, v === true ? "" : v);
  }
  for (const c of kids.flat()) if (c !== null && c !== undefined && c !== false) el.append(c);
  return el;
}

function loadNotation() {
  try {
    const v = localStorage.getItem(NOTATION_KEY);
    if (v === "fr" || v === "us") return v;
  } catch { /* stockage indisponible */ }
  return "fr";
}

function saveNotation(v) {
  try { localStorage.setItem(NOTATION_KEY, v); } catch { /* stockage indisponible */ }
}

const isValidChord = (name) => name === NO_CHORD || parseChord(name) !== null;

/** Saisie d'un accord (français ou américain) → écriture du fichier, ou null. */
function readChord(input) {
  const s = String(input).trim();
  if (/^n\.?\s*c\.?$/iu.test(s)) return NO_CHORD;
  return toUS(s);
}

/** Saisie d'un temps de grille : prolongation « . » ou accord. */
function readBeat(t) {
  if (t === "." || t === "/") return ".";
  return readChord(t) ?? t; // inconnu : gardé tel quel, surligné
}

// --- Éditeur -------------------------------------------------------------------------

const form = document.querySelector("form[data-editor]");
if (form) init(form);

function init(form) {
  const textarea = form.querySelector("textarea[name=texte]");
  const rawBox = form.querySelector(".raw-text");
  const initialText = textarea.value;
  // Proposition de l'IA (data-unsaved) : rien n'existe encore sur le disque.
  const unsaved = "unsaved" in form.dataset;

  // Styles déjà utilisés sur le site (liste fournie par la page).
  const knownStyles = [...document.querySelectorAll("#styles-connus option")].map((o) => o.value);
  let notation = loadNotation();
  let tab = "visual";
  let mode = "chords";
  let model = null;
  let baseline = ""; // texte du modèle à l'ouverture de l'onglet Visuel
  let flagged = new Map(); // ligne → raison (« courte », « en plus »)
  let sel = null; // { kind: "letter"|"chord", item, line, pos, name? }
  let submitting = false;
  let focusNext = null; // { line, at } : champ à activer après le rendu
  let lineRefs = new Map(); // clé data-k → { item, line }
  let drag = null;
  let lineNo = () => undefined; // numéro de ligne d'un objet du modèle (recalculé au rendu)
  let onLine = () => {}; // la ligne visée a peut-être changé (retouche)
  const lineChanged = () => onLine();

  // --- Squelette de la page ---

  const tabVisual = h("button", { role: "tab", class: "ve-tab", onclick: () => showTab("visual") }, "Visuel");
  const tabText = h("button", { role: "tab", class: "ve-tab", onclick: () => showTab("text") }, "Texte .cho");
  const dirtyMark = h("span", { class: "ve-dirty", hidden: true }, "Modifications non enregistrées");
  const tabs = h("div", { class: "ve-tabs", role: "tablist" }, tabVisual, tabText, dirtyMark);

  const problems = h("div", { class: "error ve-problems", role: "alert", hidden: true });
  const meta = h("fieldset", { class: "ve-meta" });
  const options = h("fieldset", { class: "ve-options" });
  const modeChords = h("button", { class: "ve-seg", onclick: () => setMode("chords") }, "Accords");
  const modeLyrics = h("button", { class: "ve-seg", onclick: () => setMode("lyrics") }, "Paroles");
  const notFr = h("button", { class: "ve-seg", onclick: () => setNotation("fr") }, "Do Ré Mi");
  const notUs = h("button", { class: "ve-seg", onclick: () => setNotation("us") }, "C D E");
  const modes = h("div", { class: "ve-modes" },
    h("span", { class: "ve-group", role: "group", "aria-label": "Mode d'édition" }, modeChords, modeLyrics),
    h("span", { class: "ve-group", role: "group", "aria-label": "Notation des accords" }, notFr, notUs));
  const hint = h("p", { class: "ve-hint" });
  const body = h("div", { class: "ve-body" });
  const settings = h("details", { class: "ve-settings" }, h("summary", {}, "Titre, artiste, styles et synchronisation"), meta, options);
  const visual = h("div", { class: "ve" }, problems, settings, modes, hint, body);
  const bar = h("div", { class: "ve-bar", hidden: true, role: "toolbar", "aria-label": "Accord" });

  rawBox.before(tabs, visual);
  form.append(bar);
  rawBox.hidden = true;

  // Onglet texte : ligne du curseur, comme dans un éditeur de code.
  const cursorInfo = h("p", { class: "ve-cursor" });
  rawBox.append(cursorInfo);
  let textLine = 1;
  const updateCursor = () => {
    textLine = textarea.value.slice(0, textarea.selectionStart).split("\n").length;
    cursorInfo.textContent = `Ligne ${textLine}`;
    lineChanged();
  };
  for (const ev of ["keyup", "click", "input", "focus", "select"]) textarea.addEventListener(ev, updateCursor);
  document.addEventListener("selectionchange", () => { if (document.activeElement === textarea) updateCursor(); });

  // --- Onglets, modes, état modifié ---

  const visualChanged = () => model !== null && serialize(model) !== baseline;
  const isDirty = () => unsaved || textarea.value !== initialText || (tab === "visual" && visualChanged());
  const updateDirty = () => { dirtyMark.hidden = !isDirty(); };

  function showTab(t) {
    if (t === tab) return;
    if (t === "text") {
      if (visualChanged()) textarea.value = serialize(model);
    } else {
      load();
    }
    tab = t;
    visual.hidden = t !== "visual";
    rawBox.hidden = t !== "text";
    sel = null;
    renderTabs();
    renderBar();
    updateDirty();
  }

  function renderTabs() {
    tabVisual.setAttribute("aria-selected", String(tab === "visual"));
    tabText.setAttribute("aria-selected", String(tab === "text"));
    modeChords.setAttribute("aria-pressed", String(mode === "chords"));
    modeLyrics.setAttribute("aria-pressed", String(mode === "lyrics"));
    notFr.setAttribute("aria-pressed", String(notation === "fr"));
    notUs.setAttribute("aria-pressed", String(notation === "us"));
    hint.textContent = mode === "chords"
      ? "Touchez une lettre pour y poser un accord, ou un accord pour le modifier. Un accord se fait aussi glisser."
      : "Modifiez les paroles : les accords suivent leurs lettres. Entrée coupe la ligne.";
  }

  function setMode(m) {
    mode = m;
    sel = null;
    renderTabs();
    render();
  }

  function setNotation(n) {
    notation = n;
    saveNotation(n);
    renderTabs();
    renderMeta();
    render();
  }

  const show = (name) => translateChord(name, notation);

  // --- Chargement et modifications ---

  function load() {
    model = parse(textarea.value);
    baseline = serialize(model);
    sel = null;
    flagged = new Map();
    if (model.meta.syncVerses) markCorrections(model);
    applySync();
    renderMeta();
    if (model.meta.title === "") settings.open = true;
    render();
    updateDirty();
  }

  function applySync() {
    flagged = new Map();
    if (model.meta.syncVerses) {
      const vs = verses(model);
      for (const f of syncVerses(model)) {
        const line = lyricLines(vs[f.verse - 1])[f.line - 1];
        if (line) flagged.set(line, f.reason);
      }
    }
    if (model.meta.syncChorus) syncChoruses(model);
  }

  /** Après une modification du modèle : synchronisation, rendu, état. */
  function changed() {
    applySync();
    render();
    updateDirty();
  }

  const lockedVerse = (item) => model.meta.syncVerses && verses(model).indexOf(item) > 0;
  const firstChorus = () => model.items.find((i) => i.type === "section" && i.kind === "chorus");

  // --- Métadonnées et options ---

  function field(label, input, note) {
    return h("label", { class: "ve-field" }, h("span", {}, label), input, note ? h("small", {}, note) : null);
  }

  function renderMeta() {
    const m = model.meta;
    const title = h("input", { value: m.title, autocomplete: "off", "aria-required": "true",
      oninput: () => { m.title = title.value.trim(); title.classList.toggle("ve-invalid", m.title === ""); updateDirty(); } });
    title.classList.toggle("ve-invalid", m.title === "");
    const artist = h("input", { value: m.artist, autocomplete: "off",
      oninput: () => { m.artist = artist.value.trim(); updateDirty(); } });
    const styles = h("div", { class: "ve-styles" });
    renderStyles(styles);
    const capo = h("input", { type: "number", min: "0", max: "24", inputMode: "numeric", value: m.capo > 0 ? String(m.capo) : "",
      oninput: () => { const n = Number.parseInt(capo.value, 10); m.capo = n > 0 ? n : 0; updateDirty(); } });
    const key = h("input", { value: m.key ? translateKey(m.key, notation) : "", autocomplete: "off", placeholder: "Sol, Mim, G, Em…",
      onchange: () => {
        const v = key.value.trim();
        const us = v === "" ? "" : toUS(v);
        const ok = v === "" || (us !== null && parseKey(us) !== null);
        m.key = ok ? us : v;
        key.classList.toggle("ve-invalid", !ok);
        if (ok) key.value = m.key ? translateKey(m.key, notation) : "";
        updateDirty();
      } });
    key.classList.toggle("ve-invalid", m.key !== "" && parseKey(m.key) === null);
    // Favori et retrait s'excluent : cocher l'un décoche l'autre.
    const fav = h("input", { type: "checkbox", checked: m.favorite, onchange: () => {
      m.favorite = fav.checked;
      if (fav.checked) { m.retired = false; retired.checked = false; }
      updateDirty();
    } });
    const retired = h("input", { type: "checkbox", checked: m.retired, onchange: () => {
      m.retired = retired.checked;
      if (retired.checked) { m.favorite = false; fav.checked = false; }
      updateDirty();
    } });
    meta.replaceChildren(
      h("legend", {}, "Chanson"),
      field("Titre", title),
      field("Artiste", artist),
      h("div", { class: "ve-field" }, h("span", { id: "ve-styles-label" }, "Styles"), styles),
      h("div", { class: "ve-pair" }, field("Capo", capo), field("Tonalité", key)),
      h("label", { class: "ve-check" }, fav, " Favori"),
      h("label", { class: "ve-check", title: "Jamais proposée au hasard, en fin de liste" }, retired, " En retrait"),
    );

    const chorusBox = h("input", { type: "checkbox", checked: m.syncChorus, onchange: () => toggleChorusSync(chorusBox) });
    const versesBox = h("input", { type: "checkbox", checked: m.syncVerses, onchange: () => toggleVersesSync(versesBox) });
    options.replaceChildren(
      h("legend", {}, "Synchronisation"),
      h("label", { class: "ve-check" }, chorusBox, " Synchroniser les refrains",
        h("small", {}, "le premier refrain est rappelé après chaque couplet")),
      h("label", { class: "ve-check" }, versesBox, " Synchroniser les accords des couplets",
        h("small", {}, "les accords du couplet 1 sont reportés sur les autres, syllabe par syllabe")),
    );
  }

  /**
   * Styles de la chanson : une étiquette par style (× pour le retirer) et une
   * liste déroulante des styles déjà utilisés sur le site, avec « Nouveau
   * style… » pour en saisir un autre.
   */
  function renderStyles(box, typing = false) {
    const m = model.meta;
    const has = (s) => m.styles.some((o) => o.toLowerCase() === s.toLowerCase());
    const add = (list) => {
      for (const s of list.map((x) => x.trim()).filter(Boolean)) if (!has(s)) m.styles.push(s);
      updateDirty();
    };
    const chips = m.styles.map((s, i) => h("span", { class: "ve-style" }, s,
      h("button", { class: "ve-style-del", title: `Retirer « ${s} »`, "aria-label": `Retirer le style ${s}`,
        onclick: () => { m.styles.splice(i, 1); updateDirty(); renderStyles(box); box.querySelector("select")?.focus(); } }, "×")));

    if (typing) {
      const input = h("input", { autocomplete: "off", placeholder: "Nom du style", "aria-label": "Nouveau style",
        onkeydown: (e) => {
          if (e.key === "Enter") { e.preventDefault(); ok(); }
          else if (e.key === "Escape") { e.preventDefault(); renderStyles(box); }
        } });
      const ok = () => { add(input.value.split(",")); renderStyles(box); box.querySelector("select")?.focus(); };
      box.replaceChildren(...chips, h("span", { class: "ve-style-new" }, input,
        h("button", { onclick: ok }, "Ajouter"),
        h("button", { onclick: () => renderStyles(box) }, "Annuler")));
      input.focus();
      return;
    }
    const NEW = "\u0000nouveau";
    const select = h("select", { "aria-labelledby": "ve-styles-label",
      onchange: () => {
        if (select.value === NEW) { renderStyles(box, true); return; }
        if (select.value !== "") add([select.value]);
        renderStyles(box);
        box.querySelector("select")?.focus();
      } },
      h("option", { value: "" }, m.styles.length > 0 ? "Ajouter un style…" : "Choisir un style…"),
      knownStyles.filter((s) => !has(s)).map((s) => h("option", { value: s }, s)),
      h("option", { value: NEW }, "Nouveau style…"));
    box.replaceChildren(...chips, select);
  }

  function toggleChorusSync(box) {
    if (box.checked) {
      const diff = differentChoruses(model);
      if (diff.length > 0 && !confirm(`${diff.length} refrain(s) diffèrent du premier. Ils seront remplacés par un rappel du premier refrain. Continuer ?`)) {
        box.checked = false;
        return;
      }
      model.meta.syncChorus = true;
    } else {
      model.meta.syncChorus = false;
    }
    changed();
  }

  function toggleVersesSync(box) {
    if (box.checked) {
      if (versesWouldChange(model) && !confirm("Les accords des couplets 2 et suivants seront remplacés par ceux du couplet 1, placés automatiquement. Continuer ?")) {
        box.checked = false;
        return;
      }
      clearCorrections(model);
      model.meta.syncVerses = true;
    } else {
      model.meta.syncVerses = false;
      clearCorrections(model);
    }
    sel = null;
    changed();
  }

  // --- Rendu des sections ---

  /**
   * Numéros de ligne du texte qui serait enregistré : celui du modèle s'il a
   * été modifié dans l'éditeur visuel, sinon le texte d'origine.
   */
  function numbering() {
    if (!visualChanged()) return (o) => o.src;
    const nums = new Map();
    serialize(model, nums);
    return (o) => nums.get(o);
  }

  /** Ligne précédée de son numéro, dans la marge. */
  const numbered = (obj, el) => h("div", { class: "ve-nl" },
    h("span", { class: "ve-num", "aria-hidden": "true" }, String(lineNo(obj) ?? "")), el);

  let keySeq = 0;
  function render() {
    lineRefs = new Map();
    keySeq = 0;
    lineNo = numbering();
    const kids = [];
    model.items.forEach((item, i) => {
      kids.push(insertBar(i, false));
      kids.push(renderItem(item, i));
    });
    kids.push(insertBar(model.items.length, true));
    body.replaceChildren(...kids);
    renderBar();
    if (sel) lineChanged();
    if (focusNext) {
      const { line, at } = focusNext;
      focusNext = null;
      for (const [k, ref] of lineRefs) {
        if (ref.line !== line) continue;
        const input = body.querySelector(`input[data-k="${k}"]`);
        if (input) { input.focus(); input.setSelectionRange(at, at); }
      }
    }
  }

  function insertBar(index, last) {
    const add = (kind) => () => addItem(kind, index);
    const choices = h("div", { class: "ve-choices" },
      h("button", { onclick: add("verse") }, "+ Couplet"),
      h("button", { onclick: add("chorus") }, "+ Refrain"),
      h("button", { onclick: add("bridge") }, "+ Pont"),
      h("button", { onclick: add("grid") }, "+ Grille"),
      firstChorus() ? h("button", { onclick: add("recall") }, "+ Rappel du refrain") : null);
    if (last) return h("div", { class: "ve-insert ve-last" }, choices);
    return h("details", { class: "ve-insert" }, h("summary", { title: "Ajouter une section ici", "aria-label": "Ajouter une section ici" }, "+"), choices);
  }

  function addItem(kind, index) {
    let item;
    if (kind === "grid") item = { type: "grid", label: "", rows: [{ measures: [[]], note: "" }] };
    else if (kind === "recall" || (kind === "chorus" && model.meta.syncChorus && firstChorus())) item = { type: "recall", label: "" };
    else item = { type: "section", kind, label: "", lines: [{ type: "lyrics", text: "", chords: [] }] };
    model.items.splice(index, 0, item);
    if (item.type === "section") {
      mode = "lyrics";
      renderTabs();
      focusNext = { line: item.lines[0], at: 0 };
    }
    changed();
  }

  function moveItem(i, delta) {
    const j = i + delta;
    if (j < 0 || j >= model.items.length) return;
    [model.items[i], model.items[j]] = [model.items[j], model.items[i]];
    changed();
  }

  function deleteItem(i) {
    const item = model.items[i];
    const hasContent = item.type === "grid" ? item.rows.length > 0
      : item.type === "section" ? item.lines.some((l) => l.type !== "empty" && (l.text ?? "") !== "") : false;
    if (item === firstChorus()) {
      const next = model.items.findIndex((it, k) => k > i && it.type === "recall");
      if (next >= 0) {
        if (!confirm("Ce refrain est rappelé plus loin. Le premier rappel deviendra le refrain complet. Supprimer ce refrain ?")) return;
        const copy = clone(item);
        copy.label = model.items[next].label || item.label;
        model.items[next] = copy;
      } else if (hasContent && !confirm("Supprimer ce refrain ?")) return;
    } else if (hasContent && !confirm("Supprimer cette section et son contenu ?")) {
      return;
    }
    model.items.splice(i, 1);
    sel = null;
    changed();
  }

  function itemTools(i, { canDelete = true } = {}) {
    return h("span", { class: "ve-tools" },
      h("button", { class: "ve-icon", title: "Monter", "aria-label": "Monter", disabled: i === 0, onclick: () => moveItem(i, -1) }, "▲"),
      h("button", { class: "ve-icon", title: "Descendre", "aria-label": "Descendre", disabled: i === model.items.length - 1, onclick: () => moveItem(i, 1) }, "▼"),
      canDelete ? h("button", { class: "ve-icon ve-del", title: "Supprimer", "aria-label": "Supprimer", onclick: () => deleteItem(i) }, "✕") : null);
  }

  function renderItem(item, i) {
    switch (item.type) {
      case "section": return renderSection(item, i);
      case "grid": return renderGrid(item, i);
      case "recall": return renderRecall(item, i);
      default: return numbered(item, h("div", { class: "ve-raw", title: "Modifiable dans l'onglet Texte .cho" }, item.text));
    }
  }

  function renderSection(item, i) {
    const kind = h("select", { "aria-label": "Type de section",
      onchange: () => {
        if (kind.value === "chorus" && model.meta.syncChorus && firstChorus() && firstChorus() !== item &&
            !confirm("Les refrains sont synchronisés : cette section deviendra un rappel du premier refrain. Continuer ?")) {
          kind.value = item.kind;
          return;
        }
        item.kind = kind.value;
        changed();
      } },
    ...Object.entries(KINDS).map(([v, label]) => h("option", { value: v, selected: v === item.kind }, label)));
    const label = h("input", { class: "ve-label", value: item.label, placeholder: "Libellé (facultatif)", "aria-label": "Libellé",
      oninput: () => { item.label = label.value.trim(); updateDirty(); } });
    const vIndex = verses(model).indexOf(item);
    let badge = null;
    if (model.meta.syncVerses && vIndex === 0) badge = "référence des accords";
    else if (model.meta.syncVerses && vIndex > 0) badge = "accords synchronisés";
    else if (model.meta.syncChorus && item === firstChorus()) badge = "refrain rappelé";
    const sec = h("section", { class: `ve-sec ve-${item.kind}` },
      h("div", { class: "ve-head" }, kind, label, badge ? h("span", { class: "ve-badge" }, badge) : null, itemTools(i)));
    item.lines.forEach((line, li) => sec.append(renderLine(item, line, li)));
    if (mode === "lyrics") {
      sec.append(h("button", { class: "ve-add", onclick: () => {
        const line = { type: "lyrics", text: "", chords: [] };
        item.lines.push(line);
        focusNext = { line, at: 0 };
        changed();
      } }, "+ Ligne"));
    }
    return sec;
  }

  function renderRecall(item, i) {
    const ref = firstChorus();
    const first = ref ? ref.lines.find((l) => l.type === "lyrics") : null;
    const label = h("input", { class: "ve-label", value: item.label, placeholder: "Libellé (facultatif)", "aria-label": "Libellé du rappel",
      oninput: () => { item.label = label.value.trim(); updateDirty(); } });
    return h("div", { class: "ve-recall" },
      h("div", { class: "ve-head" }, h("span", { class: "ve-num", "aria-hidden": "true" }, String(lineNo(item) ?? "")),
        h("span", { class: "ve-kind" }, "↻ Refrain"), label,
        itemTools(i, { canDelete: !model.meta.syncChorus })),
      h("p", { class: "ve-preview" }, ref ? `« ${first ? first.text : ref.label || "Refrain"} … »` : "Aucun refrain à rappeler : ajoutez un refrain avant."));
  }

  // --- Lignes ---

  function renderLine(item, line, li) {
    const k = String(++keySeq);
    lineRefs.set(k, { item, line });
    return numbered(line, lineContent(item, line, li, k));
  }

  function lineContent(item, line, li, k) {
    if (line.type === "raw") return h("div", { class: "ve-raw", title: "Modifiable dans l'onglet Texte .cho" }, line.text);
    if (mode === "chords") {
      if (line.type === "comment") return h("div", { class: "ve-comment" }, line.text);
      if (line.type === "empty") return h("div", { class: "ve-gap" });
      return chordLine(item, line, k);
    }
    return lyricRow(item, line, li, k);
  }

  function flagNote(line) {
    const reason = flagged.get(line);
    if (!reason) return null;
    return h("span", { class: "ve-flagnote" }, reason === "courte"
      ? "À vérifier : ligne plus courte que dans le couplet 1"
      : "À vérifier : ligne en plus, sans accord");
  }

  /**
   * Mode Accords : la ligne lettre par lettre, accords au-dessus. Comme sur la
   * page chanson, la ligne est coupée en colonnes qui commencent chacune à un
   * accord (accord en haut, lettres en bas) : un accord large n'écarte pas les
   * lettres qui le suivent. Les mots sont insécables ; la ligne se replie aux
   * espaces.
   */
  function chordLine(item, line, k) {
    const chars = Array.from(line.text);
    const starts = new Set(syllables(line.text));
    const div = h("div", { class: "ve-line", "data-k": k });
    if (flagged.has(line)) div.classList.add("ve-flag");
    const chordsAt = new Map();
    line.chords.forEach((c, idx) => {
      const p = Math.min(c.pos, chars.length);
      if (!chordsAt.has(p)) chordsAt.set(p, []);
      chordsAt.get(p).push([c, idx]);
    });
    const chip = ([c, idx]) => {
      let cls = "ve-c";
      if (!isValidChord(c.name)) cls += " ve-invalid";
      if (c.fixed) cls += " ve-fixed";
      if (sel && sel.kind === "chord" && sel.line === line && sel.pos === c.pos && sel.name === c.name) cls += " ve-csel";
      return h("span", { class: cls, "data-i": String(idx), title: c.fixed ? "Placé à la main" : null }, show(c.name));
    };
    const letter = (pos, ch, extra = "") => {
      let cls = "ve-l" + extra;
      if (starts.has(pos) && pos > 0 && !/\s/u.test(chars[pos - 1] ?? " ")) cls += " ve-sylstart";
      if (sel && sel.kind === "letter" && sel.line === line && sel.pos === pos) cls += " ve-sel";
      return h("span", { class: cls, "data-pos": String(pos) }, ch);
    };
    let word = null; // mot en cours (insécable)
    let col = null; // colonne en cours : { top, bottom }
    const newCol = (pos, parent) => {
      const top = h("span", { class: "ve-top" }, (chordsAt.get(pos) || []).map(chip));
      const bottom = h("span", { class: "ve-bottom" });
      parent.append(h("span", { class: "ve-col" }, top, bottom));
      col = { bottom };
    };
    chars.forEach((ch, i) => {
      if (/\s/u.test(ch)) {
        word = null;
        newCol(i, div);
        col.bottom.append(letter(i, "\u00a0", " ve-space"));
        col = null;
        return;
      }
      if (!word) { word = h("span", { class: "ve-w" }); div.append(word); col = null; }
      if (!col || chordsAt.has(i)) newCol(i, word);
      col.bottom.append(letter(i, ch));
    });
    newCol(chars.length, div);
    col.bottom.append(letter(chars.length, chars.length === 0 ? "(ligne vide)" : "+", " ve-end"));
    if (!flagged.has(line)) return div;
    return h("div", {}, div, flagNote(line));
  }

  /** Mode Paroles : un champ par ligne, accords en aperçu au-dessus. */
  function lyricRow(item, line, li, k) {
    const remove = h("button", { class: "ve-icon ve-del", title: "Supprimer la ligne", "aria-label": "Supprimer la ligne",
      onclick: () => { item.lines.splice(item.lines.indexOf(line), 1); changed(); } }, "✕");
    if (line.type === "comment") {
      const input = h("input", { class: "ve-text ve-italic", value: line.text, "data-k": k, "aria-label": "Commentaire",
        oninput: () => { line.text = input.value; updateDirty(); },
        onchange: () => { if (line.text.trim() === "") { line.type = "empty"; delete line.text; delete line.directive; changed(); } } });
      return h("div", { class: "ve-lrow" }, h("div", { class: "ve-field-line" }, input, remove));
    }
    const preview = h("div", { class: "ve-prev", "data-k": k, "aria-hidden": "true" });
    fillPreview(preview, line);
    const input = h("input", { class: "ve-text", value: line.type === "lyrics" ? line.text : "", "data-k": k,
      "aria-label": `Ligne ${li + 1}`, spellcheck: true, autocomplete: "off" });
    input.addEventListener("input", () => {
      if (line.type !== "lyrics") { line.type = "lyrics"; line.text = ""; line.chords = []; }
      line.chords = remapChords(line.text, input.value, line.chords);
      line.text = input.value;
      applySync();
      refreshPreviews();
      updateDirty();
    });
    input.addEventListener("keydown", (e) => lyricKeys(e, item, line, input));
    const row = h("div", { class: "ve-lrow" + (flagged.has(line) ? " ve-flag" : ""), "data-k": k },
      preview, h("div", { class: "ve-field-line" }, input, remove));
    const note = flagNote(line);
    if (note) row.append(note);
    return row;
  }

  function fillPreview(el, line) {
    const chords = line.type === "lyrics" ? line.chords : [];
    let end = -1; // fin du dernier accord écrit : deux accords proches ne se chevauchent pas
    el.replaceChildren(...chords.map((c) => {
      const name = show(c.name);
      const left = Math.max(c.pos, end + 1);
      end = left + Array.from(name).length;
      const span = h("span", { class: "ve-pc" + (isValidChord(c.name) ? "" : " ve-invalid") }, name);
      span.style.left = `${left}ch`;
      return span;
    }));
  }

  function refreshPreviews() {
    for (const [k, ref] of lineRefs) {
      const el = body.querySelector(`.ve-prev[data-k="${k}"]`);
      if (el) fillPreview(el, ref.line);
      const row = body.querySelector(`.ve-lrow[data-k="${k}"]`);
      if (row) row.classList.toggle("ve-flag", flagged.has(ref.line));
    }
  }

  // Entrée coupe la ligne au curseur ; Retour arrière en début de ligne la
  // fusionne avec la précédente. Les accords suivent leurs lettres.
  function lyricKeys(e, item, line, input) {
    const at = Array.from(input.value.slice(0, input.selectionStart)).length;
    const idx = item.lines.indexOf(line);
    if (e.key === "Enter") {
      e.preventDefault();
      if (line.type !== "lyrics") { line.type = "lyrics"; line.text = ""; line.chords = []; }
      const chars = Array.from(line.text);
      const next = {
        type: "lyrics",
        text: chars.slice(at).join(""),
        chords: line.chords.filter((c) => c.pos >= at && at < chars.length).map((c) => ({ ...c, pos: c.pos - at })),
      };
      line.chords = line.chords.filter((c) => !(c.pos >= at && at < chars.length));
      line.text = chars.slice(0, at).join("");
      item.lines.splice(idx + 1, 0, next);
      focusNext = { line: next, at: 0 };
      changed();
    } else if (e.key === "Backspace" && input.selectionStart === 0 && input.selectionEnd === 0 && idx > 0) {
      const prev = item.lines[idx - 1];
      if (prev.type !== "lyrics" && prev.type !== "empty") return;
      e.preventDefault();
      if (prev.type === "empty") { item.lines.splice(idx - 1, 1); focusNext = { line, at: 0 }; changed(); return; }
      const join = Array.from(prev.text).length;
      if (line.type === "lyrics") {
        prev.chords = prev.chords.concat(line.chords.map((c) => ({ ...c, pos: c.pos + join })));
        prev.text += line.text;
      }
      item.lines.splice(idx, 1);
      focusNext = { line: prev, at: prev.text.length - (Array.from(prev.text).length - join) };
      changed();
    }
  }

  // --- Grilles ---

  function renderGrid(item, i) {
    const label = h("input", { class: "ve-label", value: item.label, placeholder: "Libellé (facultatif)", "aria-label": "Libellé de la grille",
      oninput: () => { item.label = label.value.trim(); updateDirty(); } });
    const box = h("section", { class: "ve-sec ve-grid" },
      h("div", { class: "ve-head" }, h("span", { class: "ve-kind" }, "Grille"), label, itemTools(i)));
    item.rows.forEach((row, ri) => box.append(numbered(row, renderRow(item, row, ri))));
    box.append(h("button", { class: "ve-add", onclick: () => { item.rows.push({ measures: [[]], note: "" }); changed(); } }, "+ Rangée"));
    return box;
  }

  function renderRow(item, row, ri) {
    const remove = h("button", { class: "ve-icon ve-del", title: "Supprimer la rangée", "aria-label": "Supprimer la rangée",
      onclick: () => { item.rows.splice(ri, 1); changed(); } }, "✕");
    if ("raw" in row) return h("div", { class: "ve-raw", title: "Modifiable dans l'onglet Texte .cho" }, row.raw);
    if ("comment" in row) {
      const input = h("input", { class: "ve-text ve-italic", value: row.comment, "aria-label": "Commentaire",
        oninput: () => { row.comment = input.value; updateDirty(); } });
      return h("div", { class: "ve-field-line" }, input, remove);
    }
    const line = h("div", { class: "ve-grow" });
    row.measures.forEach((m, mi) => {
      const invalid = m.some((b) => b !== "." && !isValidChord(b));
      const input = h("input", { class: "ve-meas" + (invalid ? " ve-invalid" : ""), value: m.map((b) => (b === "." ? "." : show(b))).join(" "),
        placeholder: "Sol . . .", "aria-label": `Mesure ${mi + 1}`, autocomplete: "off",
        onchange: () => {
          row.measures[mi] = input.value.split(/\s+/u).filter(Boolean).map(readBeat);
          if (row.measures[mi].length === 0 && row.measures.length > 1) row.measures.splice(mi, 1);
          changed();
        } });
      line.append(h("span", { class: "ve-bar-sep" }, "|"), input);
    });
    const note = h("input", { class: "ve-note", value: row.note, placeholder: "x2", "aria-label": "Annotation",
      oninput: () => { row.note = note.value.trim(); updateDirty(); } });
    line.append(h("span", { class: "ve-bar-sep" }, "|"),
      h("button", { class: "ve-icon", title: "Ajouter une mesure", "aria-label": "Ajouter une mesure",
        onclick: () => { row.measures.push([]); changed(); } }, "+"),
      note, remove);
    return line;
  }

  // --- Mode Accords : sélection, barre d'outils, clavier, glisser ---

  function chordIndex() {
    return sel.line.chords.findIndex((c) => c.pos === sel.pos && c.name === sel.name);
  }

  function selectLetter(ref, pos) {
    sel = { kind: "letter", item: ref.item, line: ref.line, pos };
    render();
  }

  function selectChord(ref, c) {
    sel = { kind: "chord", item: ref.item, line: ref.line, pos: c.pos, name: c.name };
    render();
  }

  function addChord(name) {
    sel.line.chords.push({ pos: sel.pos, name });
    sel.line.chords.sort((a, b) => a.pos - b.pos);
    sel = { ...sel, kind: "chord", name };
    changed();
  }

  function renameChord(name) {
    const i = chordIndex();
    if (i < 0) return;
    sel.line.chords[i].name = name;
    sel.name = name;
    changed();
  }

  function deleteChord() {
    const i = chordIndex();
    if (i < 0) return;
    sel.line.chords.splice(i, 1);
    sel = { ...sel, kind: "letter" };
    changed();
  }

  function moveChordTo(pos) {
    const i = chordIndex();
    if (i < 0) return;
    const len = Array.from(sel.line.text).length;
    pos = Math.max(0, Math.min(pos, len));
    const c = sel.line.chords[i];
    c.pos = pos;
    if (lockedVerse(sel.item)) c.fixed = true; // correction manuelle
    sel.line.chords.sort((a, b) => a.pos - b.pos);
    sel.pos = pos;
    changed();
  }

  function stepPos(pos, dir, bySyllable) {
    const len = Array.from(sel.line.text).length;
    if (!bySyllable) return Math.max(0, Math.min(len, pos + dir));
    const starts = syllables(sel.line.text);
    if (dir > 0) return starts.find((s) => s > pos) ?? len;
    return [...starts].reverse().find((s) => s < pos) ?? 0;
  }

  function resetChord() {
    const i = chordIndex();
    if (i < 0) return;
    delete sel.line.chords[i].fixed;
    sel = null;
    changed();
  }

  function usedChords() {
    const count = new Map();
    const add = (n) => { if (isValidChord(n)) count.set(n, (count.get(n) || 0) + 1); };
    for (const it of model.items) {
      if (it.type === "section") for (const l of it.lines) if (l.type === "lyrics") l.chords.forEach((c) => add(c.name));
      if (it.type === "grid") for (const r of it.rows) for (const m of r.measures || []) m.forEach((b) => b !== "." && add(b));
    }
    return [...count.entries()].sort((a, b) => b[1] - a[1]).slice(0, 10).map(([n]) => n);
  }

  function renderBar() {
    const open = sel !== null && mode === "chords" && tab === "visual";
    bar.hidden = !open;
    document.body.classList.toggle("ve-bar-open", open);
    if (!open) { bar.replaceChildren(); return; }
    const locked = lockedVerse(sel.item);
    const close = h("button", { class: "ve-icon", title: "Fermer", "aria-label": "Fermer", onclick: () => { sel = null; render(); } }, "✕");
    const chars = Array.from(sel.line.text);
    const where = sel.pos < chars.length ? `« ${chars.slice(sel.pos, sel.pos + 6).join("").trim() || "␣"} »` : "fin de ligne";
    const message = h("span", { class: "ve-msg", "aria-live": "polite" });

    if (sel.kind === "letter") {
      if (locked) {
        bar.replaceChildren(h("span", { class: "ve-bar-title" }, "Couplet synchronisé : ses accords viennent du couplet 1. Touchez un accord pour corriger sa place."), close);
        return;
      }
      const input = h("input", { class: "ve-chord-input", placeholder: "Sol, Rém…", autocomplete: "off", autocapitalize: "off", "aria-label": "Accord à ajouter" });
      const submit = () => {
        const name = readChord(input.value);
        if (!name) { message.textContent = "Accord non reconnu"; input.classList.add("ve-invalid"); return; }
        addChord(name);
      };
      input.addEventListener("keydown", (e) => { if (e.key === "Enter") { e.preventDefault(); submit(); } if (e.key === "Escape") { sel = null; render(); } });
      const chips = usedChords().map((n) => h("button", { class: "ve-chip", onclick: () => addChord(n) }, show(n)));
      bar.replaceChildren(
        h("div", { class: "ve-bar-row" }, h("span", { class: "ve-bar-title" }, `Accord sur ${where}`), close),
        h("div", { class: "ve-bar-row" }, input, h("button", { class: "ve-primary", onclick: submit }, "Ajouter"), message),
        chips.length ? h("div", { class: "ve-chips" }, chips) : null);
      if (finePointer) input.focus();
      return;
    }

    const i = chordIndex();
    if (i < 0) { sel = null; renderBar(); return; }
    const c = sel.line.chords[i];
    const name = h("input", { class: "ve-chord-input" + (isValidChord(c.name) ? "" : " ve-invalid"), value: show(c.name), disabled: locked,
      autocomplete: "off", autocapitalize: "off", "aria-label": "Nom de l'accord" });
    const rename = () => {
      const n = readChord(name.value);
      if (!n) { message.textContent = "Accord non reconnu"; name.classList.add("ve-invalid"); return; }
      if (n !== c.name) renameChord(n);
    };
    name.addEventListener("keydown", (e) => { if (e.key === "Enter") { e.preventDefault(); rename(); } });
    name.addEventListener("change", rename);
    const mv = (dir, syl, label, text) => h("button", { class: "ve-icon", title: label, "aria-label": label,
      onclick: () => moveChordTo(stepPos(sel.pos, dir, syl)) }, text);
    bar.replaceChildren(
      h("div", { class: "ve-bar-row" }, h("span", { class: "ve-bar-title" }, `Accord ${show(c.name)} sur ${where}`),
        c.fixed ? h("span", { class: "ve-badge" }, "placé à la main") : null, close),
      h("div", { class: "ve-bar-row" },
        name,
        mv(-1, true, "Syllabe précédente", "⏮"), mv(-1, false, "Lettre précédente", "◀"),
        mv(1, false, "Lettre suivante", "▶"), mv(1, true, "Syllabe suivante", "⏭"),
        c.fixed ? h("button", { onclick: resetChord, title: "Revenir au placement automatique" }, "Replacer") : null,
        locked ? null : h("button", { class: "ve-danger", onclick: deleteChord }, "Supprimer"),
        message));
  }

  body.addEventListener("focusin", (e) => { if (e.target.dataset.k) lineChanged(); });

  /** Ligne visée : curseur de l'onglet texte, accord ou lettre sélectionné, champ de paroles actif. */
  function currentLine() {
    if (tab === "text") return textLine;
    if (sel) return lineNo(sel.line) ?? null;
    const a = document.activeElement;
    const ref = a && body.contains(a) && a.dataset.k ? lineRefs.get(a.dataset.k) : null;
    return ref ? lineNo(ref.line) ?? null : null;
  }

  body.addEventListener("click", (e) => {
    if (mode !== "chords" || e.target.closest(".ve-c")) return;
    const l = e.target.closest(".ve-l");
    if (!l) return;
    const ref = lineRefs.get(l.closest(".ve-line").dataset.k);
    selectLetter(ref, Number(l.dataset.pos));
  });

  body.addEventListener("pointerdown", (e) => {
    const chip = e.target.closest(".ve-c");
    if (!chip || mode !== "chords" || e.button > 0) return;
    const lineEl = chip.closest(".ve-line");
    const ref = lineRefs.get(lineEl.dataset.k);
    const c = ref.line.chords[Number(chip.dataset.i)];
    drag = { ref, chord: c, x: e.clientX, y: e.clientY, moved: false, target: null, lineEl };
    chip.setPointerCapture(e.pointerId);
    e.preventDefault();
  });

  body.addEventListener("pointermove", (e) => {
    if (!drag) return;
    if (Math.hypot(e.clientX - drag.x, e.clientY - drag.y) > 6) drag.moved = true;
    if (!drag.moved) return;
    const over = document.elementFromPoint(e.clientX, e.clientY)?.closest(".ve-l");
    for (const el of drag.lineEl.querySelectorAll(".ve-drop")) el.classList.remove("ve-drop");
    if (over && drag.lineEl.contains(over)) {
      over.classList.add("ve-drop");
      drag.target = Number(over.dataset.pos);
    } else {
      drag.target = null;
    }
  });

  const endDrag = (e) => {
    if (!drag) return;
    const d = drag;
    drag = null;
    if (e.type === "pointercancel") { render(); return; }
    sel = { kind: "chord", item: d.ref.item, line: d.ref.line, pos: d.chord.pos, name: d.chord.name };
    if (d.moved && d.target !== null && d.target !== d.chord.pos) moveChordTo(d.target);
    else render();
  };
  body.addEventListener("pointerup", endDrag);
  body.addEventListener("pointercancel", endDrag);

  document.addEventListener("keydown", (e) => {
    if (!sel || tab !== "visual" || mode !== "chords") return;
    const active = document.activeElement;
    if (active && active.matches("input, select, textarea")) return;
    if (e.key === "Escape") { sel = null; render(); return; }
    if (e.key !== "ArrowLeft" && e.key !== "ArrowRight" && e.key !== "Delete" && e.key !== "Backspace") return;
    e.preventDefault();
    const dir = e.key === "ArrowLeft" ? -1 : 1;
    if (sel.kind === "letter") {
      if (e.key.startsWith("Arrow")) { sel.pos = stepPos(sel.pos, dir, e.shiftKey); render(); }
      return;
    }
    if (e.key.startsWith("Arrow")) moveChordTo(stepPos(sel.pos, dir, e.shiftKey));
    else if (!lockedVerse(sel.item)) deleteChord();
  });

  // --- Envoi ---

  function clientProblems() {
    const out = [];
    if (model.meta.title === "") { out.push("Le titre est obligatoire."); settings.open = true; }
    const bad = new Set();
    for (const it of model.items) {
      if (it.type === "section") for (const l of it.lines) if (l.type === "lyrics") l.chords.forEach((c) => isValidChord(c.name) || bad.add(c.name));
      if (it.type === "grid") for (const r of it.rows) for (const m of r.measures || []) m.forEach((b) => b === "." || isValidChord(b) || bad.add(b));
    }
    for (const b of bad) out.push(`Accord invalide : « ${b} » (surligné en rouge).`);
    return out;
  }

  form.addEventListener("submit", (e) => {
    // Proposition de l'IA ni acceptée ni refusée : l'enregistrer sans elle
    // passerait inaperçu.
    if (retouche?.blockSave()) {
      e.preventDefault();
      return;
    }
    if (tab === "visual") {
      const list = clientProblems();
      if (list.length > 0) {
        e.preventDefault();
        problems.replaceChildren(h("p", {}, "La chanson n'a pas été enregistrée :"), h("ul", {}, list.map((p) => h("li", {}, p))));
        problems.hidden = false;
        problems.scrollIntoView({ block: "center" });
        return;
      }
      if (visualChanged()) textarea.value = serialize(model);
    }
    submitting = true;
  });
  // Envoi en arrière-plan (navigation.js) impossible : rien n'est enregistré.
  form.addEventListener("sortie:echec", () => { submitting = false; });

  window.addEventListener("beforeunload", (e) => {
    if (submitting || !isDirty()) return;
    e.preventDefault();
    e.returnValue = "";
  });

  // --- Retouche par l'IA ---

  /** Texte qui serait enregistré : même règle que l'envoi du formulaire. */
  const currentText = () => (tab === "visual" && visualChanged() ? serialize(model) : textarea.value);

  const retouche = initRetouche({
    h,
    place: (el) => tabs.after(el),
    currentText,
    currentLine,
    csrf: form.querySelector("input[name=csrf]").value,
    apply: (text) => {
      textarea.value = text;
      if (tab === "visual") load();
      else updateCursor();
      updateDirty();
    },
  });
  if (retouche) onLine = retouche.lineChanged;

  renderTabs();
  load();
}
