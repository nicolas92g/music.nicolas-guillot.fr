// Étoile des favoris et flèche de mise en retrait (administrateur) : le
// formulaire est envoyé en arrière-plan et seuls les boutons changent, sans
// recharger la page. Sans JavaScript, le formulaire fonctionne normalement
// (rechargement). Les deux marques s'excluent : la réponse donne l'état des
// deux, et les deux boutons de la chanson sont mis à jour.
// La liste n'est pas réordonnée sur place : l'ordre (favorites en tête,
// chansons en retrait à la fin) est appliqué au prochain affichage.

const MARKS = {
  favori: { button: "button.star", on: "Retirer des favoris", off: "Ajouter aux favoris", fail: "le favori" },
  retrait: { button: "button.retrait", on: "Sortir du retrait", off: "Mettre en retrait", fail: "la mise en retrait" },
};

function show(form, name, on) {
  const m = MARKS[name];
  const button = form.querySelector(m.button);
  form.querySelector(`input[name="${name}"]`).value = on ? "0" : "1";
  button.classList.toggle("off", !on);
  button.classList.remove("error");
  button.setAttribute("aria-pressed", String(on));
  button.setAttribute("aria-label", on ? m.on : m.off);
  button.title = on ? m.on : m.off;
}

document.addEventListener("submit", async (event) => {
  const form = event.target.closest("form.mark-form");
  if (!form) return;
  event.preventDefault();
  const name = form.classList.contains("retrait-form") ? "retrait" : "favori";
  const button = form.querySelector(MARKS[name].button);
  if (button.getAttribute("aria-busy") === "true") return; // envoi déjà en cours
  button.setAttribute("aria-busy", "true");
  button.classList.remove("error");
  try {
    const response = await fetch(form.action, {
      method: "POST",
      body: new URLSearchParams(new FormData(form)),
      headers: { Accept: "application/json" },
      credentials: "same-origin",
    });
    if (!response.ok) throw new Error(`statut ${response.status}`);
    const state = await response.json();
    const group = form.closest(".marks") || form.parentElement;
    for (const other of group.querySelectorAll("form.mark-form")) {
      const n = other.classList.contains("retrait-form") ? "retrait" : "favori";
      if (n in state) show(other, n, state[n]);
    }
    form.closest("li")?.classList.toggle("is-retired", !!state.retrait);
  } catch {
    button.classList.add("error");
    button.title = `Échec : ${MARKS[name].fail} n'a pas été modifié. Réessayez.`;
  } finally {
    button.removeAttribute("aria-busy");
  }
});
