// Page « Créer avec l'IA » : photos et fichiers en liste ordonnée (vignettes,
// ▲▼ pour réordonner, ✕ pour retirer), captures d'écran collées (Ctrl+V ou
// bouton « Coller ») ou fichiers glissés, réduction des photos dans le
// navigateur, envoi en arrière-plan puis suivi des étapes de la génération.
// Le formulaire n'est jamais vidé : après une erreur, ou après avoir arrêté
// l'IA partie dans une mauvaise direction, il suffit de préciser la consigne
// et de relancer. Le modèle choisi est mémorisé dans le navigateur.
// Sans JavaScript, le formulaire est envoyé tel quel et la page de suivi se
// rafraîchit seule.

const MAX_SIDE = 2000; // côté le plus long d'une photo réduite, en pixels
const QUALITY = 0.85; // qualité JPEG des photos réduites
const POLL_MS = 1500;
const MODEL_KEY = "ia-modele";

const form = document.querySelector("form[data-ia]");
if (form) init(form);

function h(tag, props = {}, ...kids) {
  const el = document.createElement(tag);
  if (tag === "button") el.type = "button";
  for (const [k, v] of Object.entries(props)) {
    if (v === null || v === undefined || v === false) continue;
    if (k === "class") el.className = v;
    else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else el.setAttribute(k, v === true ? "" : v);
  }
  for (const c of kids.flat()) if (c !== null && c !== undefined && c !== false) el.append(c);
  return el;
}

function size(bytes) {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} Kio`;
  return `${(bytes / 1024 / 1024).toFixed(1).replace(".", ",")} Mio`;
}

// Nombre de jetons avec des espaces fines (« 12 345 ») ; coût à la française.
const tokens = (n) => String(n).replace(/\B(?=(\d{3})+(?!\d))/g, "\u202f");
const cost = (d) => `${d.toFixed(4).replace(".", ",")} $`;

function kindOf(file) {
  if (file.type.startsWith("image/") || /\.(heic|heif|jpe?g|png|webp|gif)$/i.test(file.name)) return "image";
  if (file.type === "application/pdf" || /\.pdf$/i.test(file.name)) return "pdf";
  return "text";
}

// reduce réencode une photo en JPEG, réduite à MAX_SIDE pixels au plus ;
// l'orientation de l'appareil photo (EXIF) est appliquée.
async function reduce(file) {
  const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
  const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  canvas.getContext("2d").drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  const blob = await new Promise((ok) => canvas.toBlob(ok, "image/jpeg", QUALITY));
  if (!blob) throw new Error("conversion impossible");
  return blob;
}

function init(form) {
  const maxPieces = Number(form.dataset.maxPieces);
  const maxBytes = Number(form.dataset.maxBytes);
  const maxMiB = form.dataset.maxMib;
  const list = form.querySelector(".ia-list");
  const errorBox = document.querySelector(".ia-error");
  const submit = form.querySelector("button[type=submit]");
  const cancel = form.querySelector(".ia-cancel");
  const status = form.querySelector(".ia-status");
  const steps = form.querySelector(".ia-steps");
  const csrf = form.querySelector("input[name=csrf]").value;
  const usage = form.querySelector(".ia-usage");
  const model = form.querySelector(".ia-model");
  const modelNote = form.querySelector(".ia-model-note");
  const consigne = form.elements.consigne;

  form.classList.add("ia-js");
  let pieces = []; // { name, kind, blob (envoyé), url (vignette), ready (Promise), error }
  let job = null; // { id, timer, started }

  // --- Erreurs ---

  function showError(msg, extra) {
    errorBox.replaceChildren(h("p", {}, msg));
    if (extra) errorBox.append(extra);
    errorBox.hidden = false;
    errorBox.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }
  function clearError() {
    errorBox.hidden = true;
    errorBox.replaceChildren();
  }

  // --- Liste des pièces ---

  function add(files) {
    clearError();
    for (const file of files) {
      if (pieces.length >= maxPieces) {
        showError(`${maxPieces} photos ou fichiers au maximum.`);
        break;
      }
      const p = { name: file.name || "photo.jpg", kind: kindOf(file), blob: file, url: null, error: null };
      if (p.kind === "image") {
        p.ready = reduce(file).then(
          (blob) => {
            p.blob = blob;
            p.name = p.name.replace(/\.[^.]*$/, "") + ".jpg";
            p.url = URL.createObjectURL(blob);
          },
          () => { p.error = "Image illisible par le navigateur : retirez-la ou convertissez-la en JPEG."; },
        ).then(render);
      } else {
        p.ready = Promise.resolve();
      }
      pieces.push(p);
    }
    render();
  }

  function move(i, delta) {
    const j = i + delta;
    if (j < 0 || j >= pieces.length) return;
    [pieces[i], pieces[j]] = [pieces[j], pieces[i]];
    render();
    list.children[j]?.querySelector(delta < 0 ? ".ia-up" : ".ia-down")?.focus();
  }

  function remove(i) {
    const [p] = pieces.splice(i, 1);
    if (p.url) URL.revokeObjectURL(p.url);
    render();
  }

  function render() {
    list.hidden = pieces.length === 0;
    list.replaceChildren(...pieces.map((p, i) => {
      const thumb = p.url
        ? h("img", { src: p.url, alt: "", class: "ia-thumb" })
        : h("span", { class: "ia-thumb ia-icon", "aria-hidden": "true" },
          p.error ? "⚠" : p.kind === "image" ? "…" : p.kind === "pdf" ? "PDF" : "TXT");
      const label = p.kind === "image" ? `Page ${pieces.slice(0, i + 1).filter((q) => q.kind === "image").length}` : p.name;
      return h("li", { class: p.error ? "ia-piece ia-bad" : "ia-piece" },
        thumb,
        h("span", { class: "ia-name" },
          h("strong", {}, label),
          h("small", {}, p.error || (p.kind === "image" && !p.url ? "Préparation…" : `${p.name} · ${size(p.blob.size)}`))),
        h("span", { class: "ia-tools" },
          h("button", { class: "ia-up", "aria-label": `Monter ${label}`, title: "Monter", disabled: i === 0, onclick: () => move(i, -1) }, "▲"),
          h("button", { class: "ia-down", "aria-label": `Descendre ${label}`, title: "Descendre", disabled: i === pieces.length - 1, onclick: () => move(i, 1) }, "▼"),
          h("button", { class: "ia-remove", "aria-label": `Retirer ${label}`, title: "Retirer", onclick: () => remove(i) }, "✕")));
    }));
  }

  for (const input of form.querySelectorAll("input[type=file]")) {
    input.addEventListener("change", () => {
      add([...input.files]);
      input.value = ""; // les pièces sont gardées par le script, pas par le champ
    });
  }

  // --- Captures d'écran collées et fichiers glissés (ordinateur) ---

  let pasted = 0;
  // Une image du presse-papiers n'a pas de vrai nom (« image.png ») : on la
  // numérote pour la reconnaître dans la liste.
  const named = (file) => {
    if (!file.type.startsWith("image/")) return file;
    const ext = (file.type.split("/")[1] || "png").replace("jpeg", "jpg");
    return new File([file], `capture-${++pasted}.${ext}`, { type: file.type });
  };
  const textField = (el) => el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement && el.type !== "file");

  document.addEventListener("paste", (event) => {
    if (job) return;
    const data = event.clipboardData;
    const files = [...(data?.files || [])].filter((f) => kindOf(f) !== "text" || f.name);
    if (files.length === 0) return;
    // Dans un champ de texte, du texte copié (avec son image, depuis une page
    // web par exemple) est collé comme texte, normalement.
    if (textField(event.target) && data.getData("text/plain").trim()) return;
    event.preventDefault();
    add(files.map(named));
  });

  const pasteBtn = form.querySelector(".ia-paste");
  if (pasteBtn && navigator.clipboard?.read) {
    pasteBtn.hidden = false;
    pasteBtn.addEventListener("click", async () => {
      clearError();
      try {
        const files = [];
        for (const item of await navigator.clipboard.read()) {
          const type = item.types.find((t) => t.startsWith("image/"));
          if (type) files.push(new File([await item.getType(type)], "image", { type }));
        }
        if (files.length === 0) return showError("Le presse-papiers ne contient pas d'image : faites une capture d'écran, puis réessayez.");
        add(files.map(named));
      } catch {
        showError("Le navigateur refuse l'accès au presse-papiers : collez la capture avec Ctrl+V (⌘V sur Mac).");
      }
    });
  }

  const drop = form.querySelector(".ia-pieces");
  drop.addEventListener("dragover", (event) => {
    if (!event.dataTransfer?.types.includes("Files")) return;
    event.preventDefault();
    drop.classList.add("ia-drop");
  });
  drop.addEventListener("dragleave", (event) => {
    if (!drop.contains(event.relatedTarget)) drop.classList.remove("ia-drop");
  });
  drop.addEventListener("drop", (event) => {
    drop.classList.remove("ia-drop");
    if (!event.dataTransfer?.files.length) return;
    event.preventDefault();
    add([...event.dataTransfer.files]);
  });

  // --- Modèle ---

  if (model) {
    const saved = localStorage.getItem(MODEL_KEY);
    // Une relance garde le modèle de la génération reprise.
    if (saved && !document.querySelector(".ia-retry") && [...model.options].some((o) => o.value === saved)) model.value = saved;
    const note = () => { modelNote.textContent = model.selectedOptions[0]?.dataset.note || ""; };
    model.addEventListener("change", () => { localStorage.setItem(MODEL_KEY, model.value); note(); });
    note();
  }

  // --- Envoi et suivi ---

  function busy(on) {
    submit.disabled = on;
    submit.textContent = on ? "Création en cours…" : "Créer la partition";
    cancel.hidden = !on;
    cancel.disabled = false;
  }

  function showSteps(list, running) {
    status.hidden = false;
    steps.replaceChildren(...list.map((s, i) => h("li", { class: running && i === list.length - 1 ? "ia-current" : null }, s)));
  }

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (job) return;
    clearError();
    await Promise.all(pieces.map((p) => p.ready));
    const bad = pieces.find((p) => p.error);
    if (bad) return showError(`« ${bad.name} » : ${bad.error}`);
    const text = (name) => form.elements[name].value.trim();
    if (pieces.length === 0 && !text("lien") && !text("texte")) {
      return showError("Ajoutez au moins une source : photo, fichier, lien ou texte.");
    }
    const total = pieces.reduce((n, p) => n + p.blob.size, 0);
    if (total > maxBytes) return showError(`Demande trop volumineuse (${size(total)}) : ${maxMiB} Mio au maximum.`);

    const data = new FormData();
    data.append("csrf", csrf);
    for (const name of ["lien", "texte", "consigne"]) data.append(name, form.elements[name].value);
    if (model) data.append("modele", model.value);
    for (const p of pieces) data.append("pieces", p.blob, p.name);

    busy(true);
    cancel.hidden = true; // rien à annuler tant que l'envoi n'est pas fini
    usage.hidden = true;
    showSteps([pieces.length ? `Envoi de ${pieces.length} pièce${pieces.length > 1 ? "s" : ""} (${size(total)})` : "Envoi de la demande"], true);
    let res;
    try {
      const response = await fetch(form.action, { method: "POST", body: data, headers: { Accept: "application/json" }, credentials: "same-origin" });
      res = await response.json().catch(() => ({ error: `Erreur du serveur (${response.status}).` }));
      if (!response.ok) throw new Error(res.error || `Erreur du serveur (${response.status}).`);
    } catch (err) {
      busy(false);
      status.hidden = true;
      return showError(err instanceof TypeError ? "Envoi impossible : vérifiez la connexion, puis réessayez." : err.message);
    }
    job = { id: res.id, started: Date.now() };
    cancel.hidden = false;
    poll();
  });

  async function poll() {
    if (!job) return;
    let snap;
    try {
      const response = await fetch(`/ia/${job.id}`, { headers: { Accept: "application/json" }, credentials: "same-origin" });
      snap = await response.json();
      if (!response.ok) throw new Error(snap.error || `Erreur du serveur (${response.status}).`);
    } catch (err) {
      if (err instanceof TypeError) { // réseau coupé (veille du téléphone…) : on réessaie
        job.timer = setTimeout(poll, POLL_MS * 2);
        return;
      }
      return finish(err.message);
    }
    const seconds = Math.round((Date.now() - job.started) / 1000);
    showSteps(snap.done ? snap.steps : [...snap.steps.slice(0, -1), `${snap.steps.at(-1) ?? "Préparation"} (${seconds} s)`], !snap.done);
    usage.textContent = `${snap.model ? snap.model + " · " : ""}${tokens(snap.tokens || 0)} jetons · ${cost(snap.cost || 0)}`;
    usage.hidden = false;
    if (!snap.done) {
      job.timer = setTimeout(poll, POLL_MS);
      return;
    }
    if (snap.state === "terminée") {
      job = null;
      steps.append(h("li", {}, "Ouverture de l'éditeur"));
      window.location.href = `/nouvelle?ia=${encodeURIComponent(snap.id)}`;
      return;
    }
    if (snap.state === "invalide") {
      const id = job.id;
      return finish(snap.error, h("div", {},
        h("ul", {}, ...(snap.problems || []).map((p) => h("li", {}, p))),
        h("p", {}, h("a", { href: `/nouvelle?ia=${encodeURIComponent(id)}` }, "Ouvrir quand même dans l'éditeur"), " pour corriger vous-même.")));
    }
    if (snap.state === "arrêtée") {
      finish("IA arrêtée. Précisez dans la consigne ce qui n'allait pas, puis relancez : les photos, fichiers et champs sont gardés.");
      consigne.focus();
      return;
    }
    finish(snap.error || "La génération a échoué.");
  }

  function finish(msg, extra) {
    if (job?.timer) clearTimeout(job.timer);
    job = null;
    busy(false);
    showError(msg, extra);
  }

  cancel.addEventListener("click", async () => {
    if (!job) return;
    cancel.disabled = true;
    try {
      await fetch(`/ia/${job.id}/annuler`, {
        method: "POST", body: new URLSearchParams({ csrf }), headers: { Accept: "application/json" }, credentials: "same-origin",
      });
    } catch { /* l'état final arrive par le suivi */ }
    if (job?.timer) clearTimeout(job.timer);
    poll();
  });
}
