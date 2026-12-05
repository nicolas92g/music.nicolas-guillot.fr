// Menu « burger » de l'en-tête sur petit écran. Script classique chargé dans
// <head> : la classe « js » est posée avant l'affichage, donc sans JavaScript
// le menu reste simplement affiché en entier (voir style.css).
document.documentElement.classList.add("js");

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
