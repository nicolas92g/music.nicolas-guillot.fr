// Pages « Séance » (administrateur) et « Rejoindre la séance ».

// --- Séance : partager le lien d'invitation ---------------------------------------
const share = document.querySelector(".seance-share");
const link = document.getElementById("seance-lien");
if (share && link) {
  const canShare = typeof navigator.share === "function";
  share.textContent = canShare ? "Partager le lien" : "Copier le lien";
  share.hidden = false;
  share.addEventListener("click", async () => {
    if (canShare) {
      try { await navigator.share({ title: "Séance de défilement partagé", url: link.value }); } catch { /* annulé */ }
      return;
    }
    try {
      await navigator.clipboard.writeText(link.value);
      share.textContent = "Lien copié";
    } catch {
      link.select(); // copie à la main
    }
  });
  link.addEventListener("focus", () => link.select());
}

// --- Rejoindre : le code est après « # », jamais envoyé dans une adresse -------------
const form = document.querySelector("form.seance-join");
if (form) {
  const code = decodeURIComponent(location.hash.slice(1));
  // Retiré de la barre d'adresse et de l'historique dès la lecture.
  if (location.hash) history.replaceState(null, "", location.pathname + location.search);
  const error = form.querySelector(".seance-error");
  const button = form.querySelector("button[type=submit]");
  const fail = (msg) => {
    error.textContent = msg;
    error.hidden = false;
    button.disabled = false;
  };
  if (!code) fail("Lien incomplet : scannez le QR code ou ouvrez le lien complet reçu.");
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    if (!code) return;
    error.hidden = true;
    button.disabled = true;
    const role = form.querySelector("input[name=role]:checked")?.value || form.dataset.role;
    let res;
    try {
      res = await fetch("/seance/rejoindre", {
        method: "POST", headers: { "Content-Type": "application/json" }, credentials: "same-origin",
        body: JSON.stringify({ code, role }),
      });
    } catch {
      fail("Le site ne répond pas : vérifiez la connexion et réessayez.");
      return;
    }
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      fail(data.erreur || "Impossible de rejoindre la séance.");
      return;
    }
    location.assign(data.suite || "/");
  });
}
