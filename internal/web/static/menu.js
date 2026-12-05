// Script classique chargé dans <head>, donc exécuté avant l'affichage :
// - classe « js » : sans JavaScript, le menu reste affiché en entier (voir
//   style.css) ;
// - classe « sans-accords » si le visiteur a masqué les accords (song.js) :
//   posée avant l'affichage, les accords n'apparaissent pas un instant ;
// - menu « burger » de l'en-tête sur petit écran.
document.documentElement.classList.add("js");
try {
  if (localStorage.getItem("partitions.accords") === "masques") {
    document.documentElement.classList.add("sans-accords");
  }
} catch {
  /* stockage indisponible : accords affichés */
}

document.addEventListener("DOMContentLoaded", () => {
  const button = document.querySelector("header.site .burger");
  const menu = document.getElementById("menu");
  if (!button || !menu) return;

  const set = (open) => {
    menu.classList.toggle("open", open);
    button.setAttribute("aria-expanded", String(open));
  };
  button.addEventListener("click", () => set(!menu.classList.contains("open")));
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && menu.classList.contains("open")) {
      set(false);
      button.focus();
    }
  });
  document.addEventListener("click", (e) => {
    if (menu.classList.contains("open") && !menu.contains(e.target) && !button.contains(e.target)) set(false);
  });
});
