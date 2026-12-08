// Page chanson : affichage des accords, transposition, choix de la notation et
// taille de la partition.
// Sans JavaScript, la page reste lisible (accords affichés, en notation
// américaine, telle que stockée) et le bloc de commandes reste masqué.
//
// Pour chaque accord on enchaîne : original (data-chord) -> transposition ->
// traduction. On repart toujours de l'original : aucune dérive possible.
import { normalizeOffset, transposeChord, transposeKey, translateChord, translateKey } from "./transpose.js";

const STORAGE_KEY = "partitions.notation";
// Lu aussi par menu.js, qui applique le choix avant l'affichage.
const CHORDS_KEY = "partitions.accords";
const DEFAULT_NOTATION = "fr";
// Taille de la partition (facteur), appliquée aussi par menu.js avant l'affichage.
const SIZE_KEY = "partitions.taille";
const SIZE_MIN = 0.6, SIZE_MAX = 1.6, SIZE_STEP = 0.1;

// Le choix est mémorisé dans le navigateur ; si le stockage est indisponible
// (navigation privée, par exemple), il est simplement conservé pour la page.
function loadNotation() {
  try {
    const v = localStorage.getItem(STORAGE_KEY);
    if (v === "fr" || v === "us") return v;
  } catch {
    /* stockage indisponible */
  }
  return DEFAULT_NOTATION;
}

function saveNotation(value) {
  try {
    localStorage.setItem(STORAGE_KEY, value);
  } catch {
    /* stockage indisponible */
  }
}

// Accords masqués : classe « sans-accords » sur <html> (voir style.css).
function setChordsHidden(hidden) {
  document.documentElement.classList.toggle("sans-accords", hidden);
  try {
    if (hidden) localStorage.setItem(CHORDS_KEY, "masques");
    else localStorage.removeItem(CHORDS_KEY);
  } catch {
    /* stockage indisponible */
  }
}

function loadSize() {
  try {
    const v = Number(localStorage.getItem(SIZE_KEY));
    if (v >= SIZE_MIN && v <= SIZE_MAX) return v;
  } catch {
    /* stockage indisponible */
  }
  return 1;
}

function saveSize(value) {
  document.documentElement.style.setProperty("--scale", String(value));
  try {
    if (value === 1) localStorage.removeItem(SIZE_KEY);
    else localStorage.setItem(SIZE_KEY, String(value));
  } catch {
    /* stockage indisponible */
  }
}

const panel = document.querySelector(".transpose");
if (panel) {
  const chords = document.querySelectorAll("[data-chord]");
  const key = document.querySelector("[data-key]");
  const keyName = key ? key.dataset.key : null;
  const display = panel.querySelector(".offset");
  const notationButtons = panel.querySelectorAll("button[data-notation]");
  const chordsButtons = panel.querySelectorAll("button[data-chords]");
  let offset = 0;
  let notation = loadNotation();
  let size = loadSize();
  const sizeOut = panel.querySelector(".size");
  const sizeButtons = panel.querySelectorAll("button[data-size]");

  const apply = () => {
    for (const el of chords) {
      const played = transposeChord(el.dataset.chord, offset, keyName);
      // Accord joué, en notation américaine : lu par la bulle de doigté.
      el.dataset.joue = played;
      el.textContent = translateChord(played, notation);
    }
    if (key) key.textContent = translateKey(transposeKey(keyName, offset), notation);
    display.textContent = offset === 0 ? "" : (offset > 0 ? "+" : "−") + Math.abs(offset);
    for (const b of notationButtons) b.setAttribute("aria-pressed", String(b.dataset.notation === notation));
    const hidden = document.documentElement.classList.contains("sans-accords");
    for (const b of chordsButtons) b.setAttribute("aria-pressed", String((b.dataset.chords === "off") === hidden));
    sizeOut.textContent = `${Math.round(size * 100)} %`;
    for (const b of sizeButtons) {
      const n = Number(b.dataset.size);
      b.disabled = (n < 0 && size <= SIZE_MIN) || (n > 0 && size >= SIZE_MAX);
    }
    document.dispatchEvent(new CustomEvent("partitions:accords"));
  };

  panel.addEventListener("click", (e) => {
    const step = e.target.closest("button[data-step]");
    if (step) {
      const n = Number(step.dataset.step);
      offset = n === 0 ? 0 : normalizeOffset(offset + n);
      apply();
      return;
    }
    const resize = e.target.closest("button[data-size]");
    if (resize) {
      const n = Number(resize.dataset.size);
      // Arrondi au dixième : pas de dérive des additions successives.
      size = Math.min(SIZE_MAX, Math.max(SIZE_MIN, Math.round((size + n * SIZE_STEP) * 10) / 10));
      saveSize(size);
      apply();
      return;
    }
    const toggle = e.target.closest("button[data-chords]");
    if (toggle) {
      setChordsHidden(toggle.dataset.chords === "off");
      apply();
      return;
    }
    const choice = e.target.closest("button[data-notation]");
    if (choice) {
      notation = choice.dataset.notation;
      saveNotation(notation);
      apply();
    }
  });

  apply();
  panel.hidden = false;
}
