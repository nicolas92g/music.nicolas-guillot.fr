// Étoiles des favoris (administrateur) : le formulaire est envoyé en
// arrière-plan et seule l'étoile change, sans recharger la page. Sans
// JavaScript, le formulaire fonctionne normalement (rechargement).
// La liste n'est pas réordonnée sur place : l'ordre (favorites en tête) est
// appliqué au prochain affichage.

const LABELS = { true: "Retirer des favoris", false: "Ajouter aux favoris" };

function show(form, fav) {
  const button = form.querySelector("button.star");
  form.querySelector('input[name="favori"]').value = fav ? "0" : "1";
  button.classList.toggle("off", !fav);
  button.setAttribute("aria-pressed", String(fav));
  button.setAttribute("aria-label", LABELS[fav]);
  button.title = LABELS[fav];
}

document.addEventListener("submit", async (event) => {
  const form = event.target.closest("form.star-form");
  if (!form) return;
  event.preventDefault();
  const button = form.querySelector("button.star");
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
    const { favori } = await response.json();
    show(form, favori);
  } catch {
    button.classList.add("error");
    button.title = "Échec : le favori n'a pas été modifié. Réessayez.";
  } finally {
    button.removeAttribute("aria-busy");
  }
});
