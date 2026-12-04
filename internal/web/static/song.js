// Page chanson : boutons de transposition. Sans JavaScript, la page reste
// lisible et les boutons restent masqués.
import { detectNotation, normalizeOffset, transposeChord } from "./transpose.js";

const panel = document.querySelector(".transpose");
if (panel) {
  const chords = document.querySelectorAll("[data-chord]");
  const key = document.querySelector("[data-key]");
  const display = panel.querySelector(".offset");
  // Notation (française ou anglo-saxonne) décidée une fois pour la chanson.
  const notation = detectNotation([...chords].map((el) => el.dataset.chord).concat(key ? [key.dataset.key] : []));
  let offset = 0;

  // Toujours recalculer depuis l'accord d'origine (data-chord), jamais depuis
  // l'affichage courant : aucune dérive, et la notation bémol est conservée.
  const apply = () => {
    for (const el of chords) el.textContent = transposeChord(el.dataset.chord, offset, notation);
    if (key) key.textContent = transposeChord(key.dataset.key, offset, notation);
    display.textContent = offset === 0 ? "" : (offset > 0 ? "+" : "−") + Math.abs(offset);
  };

  panel.addEventListener("click", (e) => {
    const btn = e.target.closest("button[data-step]");
    if (!btn) return;
    const step = Number(btn.dataset.step);
    offset = step === 0 ? 0 : normalizeOffset(offset + step);
    apply();
  });

  panel.hidden = false;
}
