// Page chanson : affichage des accords, transposition et choix de la notation.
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

  const apply = () => {
    for (const el of chords) {
      el.textContent = translateChord(transposeChord(el.dataset.chord, offset, keyName), notation);
    }
    if (key) key.textContent = translateKey(transposeKey(keyName, offset), notation);
    display.textContent = offset === 0 ? "" : (offset > 0 ? "+" : "−") + Math.abs(offset);
    for (const b of notationButtons) b.setAttribute("aria-pressed", String(b.dataset.notation === notation));
    const hidden = document.documentElement.classList.contains("sans-accords");
    for (const b of chordsButtons) b.setAttribute("aria-pressed", String((b.dataset.chords === "off") === hidden));
  };

  panel.addEventListener("click", (e) => {
    const step = e.target.closest("button[data-step]");
    if (step) {
      const n = Number(step.dataset.step);
      offset = n === 0 ? 0 : normalizeOffset(offset + n);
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
