// Historique après les formulaires d'administration (éditeur, suppression).
//
// Un formulaire classique laisse sa page dans l'historique : après
// « Enregistrer », le retour ramenait à l'éditeur (ancien texte) ou à
// « Nouvelle chanson », d'où un second envoi créait un doublon. Ici, un
// formulaire [data-sortie] est envoyé en arrière-plan ; une fois l'action
// réussie, sa page quitte l'historique :
//   - si la page précédente est celle du formulaire (data-sortie="/chanson",
//     ouverte depuis la chanson), on y revient, et elle se recharge pour
//     montrer la version enregistrée ; si la chanson a changé d'adresse, elle
//     cède la place à la nouvelle ; après une suppression, on recule encore
//     jusqu'à l'accueil s'il précède (sinon l'accueil remplace la chanson) ;
//   - sinon (nouvelle chanson…), la page de destination remplace le
//     formulaire.
// Un échec (texte invalide, conflit, session expirée) repasse par l'envoi
// classique : le serveur réaffiche sa page d'erreur, comme sans script.
//
// Les liens [data-retour] (« Annuler ») reviennent en arrière quand la page
// précédente est leur destination, plutôt que d'empiler une page de plus.

const KEY = "partitions:sortie";
const TTL = 10_000; // ms : au-delà, la consigne de retour est périmée

/** Chemin (+ requête) de l'entrée précédente de l'historique, si connue. */
function previous() {
  const nav = window.navigation;
  if (nav?.currentEntry && typeof nav.entries === "function") {
    // Ne liste que les entrées du site : rien avant une arrivée de l'extérieur.
    const i = nav.currentEntry.index;
    const prev = i > 0 ? nav.entries()[i - 1] : null;
    return prev?.url ? path(prev.url) : null;
  }
  // Sans l'API Navigation : la page d'où l'on vient, si elle est du site.
  if (history.length < 2 || !document.referrer) return null;
  const ref = new URL(document.referrer);
  return ref.origin === location.origin ? ref.pathname + ref.search : null;
}

const path = (url) => { const u = new URL(url, location.href); return u.pathname + u.search; };

/** Quitte le formulaire réussi pour next, sans le laisser dans l'historique. */
function leave(subject, next) {
  if (subject && previous() === subject) goBack(subject, next);
  else location.replace(next);
}

/** Revient à la page précédente (from), qui ouvrira next à son arrivée. */
function goBack(from, next) {
  sessionStorage.setItem(KEY, JSON.stringify({ from, next, at: Date.now() }));
  history.back();
  // Retour sans effet (bloqué par le navigateur) : on remplace. Le délai
  // laisse le temps au serveur de répondre sur un réseau lent ; la page mise
  // en cache par le retour ne doit pas le faire si on y revient plus tard.
  const timer = setTimeout(() => location.replace(next), 5000);
  window.addEventListener("pagehide", () => clearTimeout(timer), { once: true });
}

// Arrivée sur une page (chargement ou retour depuis le cache) : consigne
// laissée par leave().
window.addEventListener("pageshow", (event) => {
  // Page de formulaire revenue du cache (bouton Suivant) : de nouveau utilisable.
  if (event.persisted) for (const f of document.querySelectorAll("form[data-envoi]")) delete f.dataset.envoi;
  const raw = sessionStorage.getItem(KEY);
  if (!raw) return;
  sessionStorage.removeItem(KEY);
  let order;
  try { order = JSON.parse(raw); } catch { return; }
  if (Date.now() - order.at > TTL || path(location.href) !== order.from) return;
  if (path(order.next) === order.from) location.reload(); // version enregistrée
  else if (previous() === path(order.next)) goBack(order.next, order.next); // suppression : la page d'avant est la destination
  else location.replace(order.next);
});

document.addEventListener("submit", async (event) => {
  const form = event.target;
  if (!(form instanceof HTMLFormElement) || !("sortie" in form.dataset)) return;
  if (form.dataset.classique) { delete form.dataset.classique; return; } // repli : envoi normal
  if (event.defaultPrevented) return; // refusé avant l'envoi (accord invalide…)
  event.preventDefault();
  if (form.dataset.envoi) return; // déjà en cours
  form.dataset.envoi = "1";
  const submitter = event.submitter;
  const classic = () => {
    form.dataset.classique = "1";
    delete form.dataset.envoi;
    form.requestSubmit(submitter && submitter.form === form ? submitter : undefined);
  };
  let response;
  try {
    response = await fetch(form.action, {
      method: "POST", credentials: "same-origin", headers: { Accept: "application/json" },
      body: new URLSearchParams(new FormData(form, submitter)),
    });
  } catch {
    delete form.dataset.envoi;
    showError(form, "Connexion impossible : rien n'a été enregistré. Vérifiez la connexion, puis réessayez.");
    form.dispatchEvent(new CustomEvent("sortie:echec"));
    return;
  }
  const json = (response.headers.get("Content-Type") || "").includes("application/json");
  if (!response.ok || !json) return classic();
  let next;
  try { ({ suite: next } = await response.json()); } catch { return classic(); }
  if (typeof next !== "string" || !next.startsWith("/") || next.startsWith("//")) return classic();
  leave(form.dataset.sortie, next);
});

function showError(form, text) {
  let box = form.querySelector(".sortie-erreur");
  if (!box) {
    box = document.createElement("p");
    box.className = "error sortie-erreur";
    box.setAttribute("role", "alert");
    form.prepend(box);
  }
  box.textContent = text;
  box.scrollIntoView({ block: "center" });
}

document.addEventListener("click", (event) => {
  const link = event.target instanceof Element ? event.target.closest("a[data-retour]") : null;
  if (!link || event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  if (previous() !== path(link.href)) return;
  event.preventDefault();
  history.back();
});
