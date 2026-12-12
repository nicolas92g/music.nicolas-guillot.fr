// Retouche par l'IA dans l'éditeur : une consigne d'une ligne (« enlève tous
// les Lam ligne 12 »), envoyée avec la chanson telle qu'elle est dans
// l'éditeur ; la proposition s'affiche en différences, à accepter ou refuser.
// Des images peuvent être jointes (photo prise ou choisie, capture collée) :
// « corrige les accords d'après la photo ».
// Rien n'est enregistré : « Accepter » remplace seulement le texte de
// l'éditeur, comme une modification à la main. Tant qu'une proposition
// attend « Accepter » ou « Refuser », « Enregistrer » est retenu (blockSave) :
// sinon l'ancien texte serait enregistré sans elle, sans que rien ne le
// signale — piège fréquent quand la différence est longue et que
// « Accepter » est loin en bas. Les boutons restent d'ailleurs collés au bas
// de l'écran pendant la lecture de la différence.

import { diffLines, fold, hasChanges } from "./diff.js";
import { pastedImages, reduce } from "../image.js";

const MAX_INSTRUCTION = 500;
const MAX_IMAGES = 4;

/**
 * Installe la barre de retouche. Renvoie null si la page ne la propose pas
 * (aucune clé d'IA configurée).
 *   h            : fabrique d'éléments de l'éditeur
 *   place(el)    : insère la barre dans la page
 *   currentText(): texte qui serait enregistré
 *   apply(text)  : remplace le texte de l'éditeur
 *   currentLine(): ligne visée (numéro) ou null
 *   csrf         : jeton anti-falsification
 */
export function initRetouche({ h, place, currentText, apply, currentLine, csrf }) {
  const list = document.getElementById("retouche-modeles");
  if (!list) return null;
  const models = [...list.querySelectorAll("option")].map((o) => ({ id: o.value, name: o.label, price: o.dataset.prix || "", fallback: "secours" in o.dataset }));
  if (models.length === 0) return null;
  const free = models[0];
  const paid = models.find((m) => m.fallback) || null; // proposé si le gratuit est saturé

  let target = null; // ligne visée
  let ctrl = null; // demande en cours
  let timer = 0;
  let preparing = false;
  let images = []; // { blob, url, ready } : images jointes, réduites en JPEG
  let pending = null; // proposition affichée, en attente de décision : { accept, remind }

  const input = h("input", { class: "rt-input", type: "text", maxLength: MAX_INSTRUCTION, autocomplete: "off",
    enterKeyHint: "send", placeholder: "Ex. : enlève tous les Lam ligne 12", "aria-label": "Consigne de retouche pour l'IA" });
  const go = h("button", { class: "rt-go", onclick: () => send() }, "Proposer");
  // Sans « capture », le téléphone propose l'appareil photo ou la galerie.
  const picker = h("input", { type: "file", accept: "image/*", multiple: true, class: "rt-file", tabIndex: -1, "aria-hidden": "true" });
  const photo = h("button", { class: "rt-photo", title: "Joindre une photo ou une image (ou collez une capture avec Ctrl+V)",
    "aria-label": "Joindre une photo ou une image", onclick: () => picker.click() }, "📷");
  const thumbs = h("div", { class: "rt-imgs", hidden: true });
  // Prix annoncé par million de jetons : lus / produits.
  const select = h("select", { class: "rt-model", "aria-label": "Modèle d'IA (prix par million de jetons : lus / produits)",
    title: "Prix par million de jetons : lus / produits" },
    models.map((m) => h("option", { value: m.id }, m.price ? `${m.name} — ${m.price}` : m.name)));
  const lineLabel = h("span");
  const lineChip = h("span", { class: "rt-line", hidden: true }, lineLabel,
    h("button", { class: "rt-x", "aria-label": "Ne plus viser cette ligne", title: "Ne plus viser cette ligne",
      onclick: () => { target = null; renderLine(); input.focus(); } }, "×"));
  const status = h("div", { class: "rt-status", "aria-live": "polite" });
  const panel = h("div", { class: "rt-panel", hidden: true });
  const shortcut = /Mac|iPhone|iPad/u.test(navigator.platform) ? "⌘K" : "Ctrl+K";
  const bar = h("div", { class: "rt", role: "region", "aria-label": "Retouche par l'IA" },
    h("label", { class: "rt-title", title: `Raccourci : ${shortcut}` }, "Retouche IA"),
    h("div", { class: "rt-row" }, input, photo, go, picker),
    thumbs,
    h("div", { class: "rt-row rt-opts" }, lineChip, select),
    status, panel);
  bar.querySelector(".rt-title").htmlFor = input.id = "retouche-consigne";
  place(bar);

  input.addEventListener("keydown", (e) => {
    if (e.key === "Enter") { e.preventDefault(); send(); } // jamais d'envoi du formulaire
    if (e.key === "Escape" && ctrl) { e.preventDefault(); ctrl.abort(); }
  });
  document.addEventListener("keydown", (e) => {
    if (!(e.ctrlKey || e.metaKey) || e.altKey || e.key.toLowerCase() !== "k") return;
    if (document.activeElement?.matches(".ve-chord-input")) return;
    e.preventDefault();
    input.focus();
    input.select();
  });

  // --- Images jointes ---

  picker.addEventListener("change", () => { attach([...picker.files]); picker.value = ""; });
  // Capture collée dans le champ de consigne, ou hors de tout champ de texte
  // (dans le texte de la chanson, un collage reste un collage de texte).
  document.addEventListener("paste", (e) => {
    const files = pastedImages(e);
    if (files.length === 0 || ctrl) return;
    const t = e.target;
    const inText = t !== input && (t.closest?.("textarea, [contenteditable]") || (t instanceof HTMLInputElement && t.type !== "file"));
    if (inText) return;
    if (t === input && e.clipboardData.getData("text/plain").trim()) return; // texte copié avec son image
    e.preventDefault();
    attach(files);
  });

  function attach(files) {
    for (const file of files) {
      if (!file.type.startsWith("image/") && !/\.(heic|heif|jpe?g|png|webp|gif)$/iu.test(file.name)) continue;
      if (images.length >= MAX_IMAGES) {
        setStatus(h("p", { class: "rt-error" }, `${MAX_IMAGES} images au maximum.`));
        break;
      }
      const img = { blob: null, url: null, error: false };
      img.ready = reduce(file).then(
        (blob) => { img.blob = blob; img.url = URL.createObjectURL(blob); },
        () => { img.error = true; },
      ).then(renderImages);
      images.push(img);
    }
    renderImages();
    input.focus();
  }

  function detach(img) {
    images = images.filter((i) => i !== img);
    if (img.url) URL.revokeObjectURL(img.url);
    renderImages();
  }

  function clearImages() {
    for (const img of images) if (img.url) URL.revokeObjectURL(img.url);
    images = [];
    renderImages();
  }

  function renderImages() {
    thumbs.hidden = images.length === 0;
    input.placeholder = images.length ? "Ex. : corrige les accords d'après la photo (facultatif)" : "Ex. : enlève tous les Lam ligne 12";
    thumbs.replaceChildren(...images.map((img, i) => h("span", { class: img.error ? "rt-img rt-bad" : "rt-img" },
      img.url ? h("img", { src: img.url, alt: `Image jointe ${i + 1}` })
        : h("span", { class: "rt-ph" }, img.error ? "⚠" : "…"),
      h("button", { class: "rt-x", "aria-label": `Retirer l'image ${i + 1}`, title: img.error ? "Image illisible : retirez-la" : "Retirer l'image",
        onclick: () => detach(img) }, "×"))));
  }

  function renderLine() {
    lineChip.hidden = target === null;
    lineLabel.textContent = target === null ? "" : `Ligne ${target}`;
  }

  /** La ligne du curseur ou de la sélection a peut-être changé. */
  function lineChanged() {
    const n = currentLine();
    if (n && n !== target) { target = n; renderLine(); }
  }

  function setStatus(...kids) {
    status.replaceChildren(...kids);
  }

  function busy(on) {
    go.disabled = on;
    input.readOnly = on;
    bar.classList.toggle("rt-busy", on);
  }

  async function send(model = select.value) {
    const instruction = input.value.trim();
    if (ctrl || preparing) return;
    if (!instruction && images.length === 0) {
      setStatus(h("p", { class: "rt-error" }, "Écrivez d'abord une consigne, ou joignez une photo."));
      input.focus();
      return;
    }
    preparing = true; // images encore en cours de réduction
    try { await Promise.all(images.map((i) => i.ready)); } finally { preparing = false; }
    if (images.some((i) => i.error)) {
      setStatus(h("p", { class: "rt-error" }, "Une image est illisible par le navigateur : retirez-la, ou convertissez-la en JPEG."));
      return;
    }
    const base = currentText();
    const chosen = models.find((m) => m.id === model) || free;
    select.value = chosen.id;
    panel.hidden = true;
    ctrl = new AbortController();
    busy(true);
    const started = Date.now();
    const waiting = h("span");
    const tick = () => { waiting.textContent = `Retouche en cours (${chosen.name}) … ${Math.round((Date.now() - started) / 1000)} s`; };
    tick();
    timer = setInterval(tick, 1000);
    setStatus(h("p", { class: "rt-wait" }, h("span", { class: "rt-spin", "aria-hidden": "true" }), waiting, " ",
      h("button", { class: "rt-cancel", onclick: () => ctrl?.abort() }, "Annuler")));
    const fields = { csrf, texte: base, consigne: instruction, modele: chosen.id, ligne: target ?? "" };
    let body = new URLSearchParams(fields);
    if (images.length) {
      body = new FormData();
      for (const [k, v] of Object.entries(fields)) body.append(k, v);
      images.forEach((img, i) => body.append("images", img.blob, `image-${i + 1}.jpg`));
    }
    try {
      const res = await fetch("/ia/retouche", { method: "POST", body, signal: ctrl.signal, headers: { Accept: "application/json" } });
      const raw = await res.text();
      let data;
      try { data = JSON.parse(raw); } catch { data = { erreur: raw.trim() || `Erreur ${res.status}.` }; }
      if (!res.ok || data.erreur) showError(data.erreur || `Erreur ${res.status}.`, data.sature);
      else if (!data.texte) setStatus(h("p", { class: "rt-answer" }, h("strong", {}, "IA : "), data.message || "Aucune réponse."));
      else showProposal(base, data);
    } catch (err) {
      if (err.name === "AbortError") setStatus(h("p", {}, "Retouche annulée : la chanson n'a pas changé."));
      else showError("Le site ne répond pas : vérifiez la connexion, puis réessayez.");
    } finally {
      clearInterval(timer);
      ctrl = null;
      busy(false);
    }
  }

  function showError(message, saturated = false) {
    const kids = [h("p", { class: "rt-error", role: "alert" }, message)];
    if (saturated && paid) {
      kids.push(h("button", { class: "rt-retry", onclick: () => send(paid.id) }, `Réessayer avec ${paid.name.split(" ")[0]}`));
    }
    setStatus(...kids);
  }

  function showProposal(base, data) {
    setStatus();
    const lines = diffLines(base, data.texte);
    const changed = hasChanges(lines);
    const kids = [];
    if (data.message) kids.push(h("p", { class: "rt-summary" }, data.message));
    if (data.problemes?.length) {
      kids.push(h("div", { class: "error rt-problems" },
        h("p", {}, "La proposition reste invalide ; vous pourrez corriger ces points avant d'enregistrer :"),
        h("ul", {}, data.problemes.map((p) => h("li", {}, p)))));
    }
    if (!changed) {
      kids.push(h("p", { class: "rt-same" }, "Aucune modification proposée."));
    } else {
      kids.push(h("div", { class: "rt-diff", role: "group", "aria-label": "Modifications proposées" }, fold(lines).flatMap(row)));
    }
    kids.push(h("p", { class: "rt-cost" }, `Coût : ${data.cout || "inconnu"}`));
    const stale = h("p", { class: "rt-stale", role: "alert", hidden: true },
      "La chanson a changé depuis la demande : cette proposition ne peut plus être acceptée. Refusez-la puis relancez la retouche.");
    const accept = h("button", { class: "rt-accept", onclick: () => {
      if (currentText() !== base) { stale.hidden = false; accept.disabled = true; return; }
      apply(data.texte);
      close();
      input.value = "";
      clearImages();
      setStatus(h("p", { class: "rt-done" }, "Retouche appliquée dans l'éditeur. Elle sera enregistrée avec « Enregistrer »."));
    } }, "Accepter");
    const refuse = h("button", { class: "rt-refuse", onclick: () => { close(); setStatus(); input.focus(); } }, changed ? "Refuser" : "Fermer");
    if (!changed) accept.hidden = true;
    if (currentText() !== base) { stale.hidden = false; accept.disabled = true; }
    const remind = h("p", { class: "rt-remind", role: "alert", hidden: true });
    kids.push(h("div", { class: "rt-foot" }, stale, remind, h("div", { class: "rt-actions" }, accept, refuse)));
    panel.replaceChildren(...kids);
    pending = changed ? { accept, refuse, remind } : null;
    panel.hidden = false;
    panel.scrollIntoView({ block: "nearest" });
    (accept.disabled || accept.hidden ? refuse : accept).focus({ preventScroll: true });
  }

  function close() {
    pending = null;
    panel.hidden = true;
    panel.replaceChildren();
  }

  /**
   * À l'envoi du formulaire : true (envoi à retenir) si une proposition
   * attend encore « Accepter » ou « Refuser ». Le message le dit, et les
   * boutons sont mis sous les yeux.
   */
  function blockSave() {
    if (!pending) return false;
    const { accept, refuse, remind } = pending;
    remind.textContent = accept.disabled
      ? "Rien n'a été enregistré : refusez d'abord la proposition de l'IA, qui ne peut plus être acceptée."
      : "Rien n'a été enregistré : la proposition de l'IA attend votre décision. « Accepter » l'applique au texte (puis « Enregistrer »), « Refuser » l'écarte.";
    remind.hidden = false;
    const target = accept.disabled ? refuse : accept;
    target.scrollIntoView({ block: "nearest" });
    target.focus({ preventScroll: true });
    return true;
  }

  /** Lignes affichées pour une entrée de la différence. */
  function row(l) {
    switch (l.op) {
      case "fold":
        return [h("div", { class: "rt-l rt-fold" }, h("span", { class: "rt-n" }), h("span", { class: "rt-s" }),
          h("span", { class: "rt-t" }, `… ${l.count} ligne${l.count > 1 ? "s" : ""} inchangée${l.count > 1 ? "s" : ""}`))];
      case "same":
        return [line("rt-eq", l.b.n, " ", [l.b.text])];
      case "del":
        return [line("rt-del", l.a.n, "−", [h("del", {}, l.a.text)], "Ligne retirée")];
      case "add":
        return [line("rt-add", l.b.n, "+", [h("ins", {}, l.b.text)], "Ligne ajoutée")];
      default: // change
        return [
          line("rt-del", l.a.n, "−", l.parts.filter((p) => p.op !== "add").map((p) => (p.op === "del" ? h("del", {}, p.text) : p.text)), "Avant"),
          line("rt-add", l.b.n, "+", l.parts.filter((p) => p.op !== "del").map((p) => (p.op === "add" ? h("ins", {}, p.text) : p.text)), "Après"),
        ];
    }
  }

  function line(cls, n, sign, content, label) {
    return h("div", { class: `rt-l ${cls}` },
      h("span", { class: "rt-n" }, String(n)),
      h("span", { class: "rt-s", "aria-label": label || null }, sign),
      h("span", { class: "rt-t" }, ...content));
  }

  return { lineChanged, blockSave };
}
