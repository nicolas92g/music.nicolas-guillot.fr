// Séance de défilement partagé : position calée sur les repères de la
// partition (attributs data-r posés par le serveur, numérotés de 0 dans
// l'ordre du document). Fonctions pures, testées avec node --test.
//
// Un repère est décrit par { top, height, visible } en coordonnées du
// document (pixels depuis le haut de la page). Une position est
// { ligne, part } : le repère en haut de l'écran et la part de sa hauteur
// déjà passée (0 à 1). Comme elle désigne un endroit du texte et non des
// pixels, elle est juste quels que soient la largeur d'écran, la police,
// la notation ou l'affichage des accords.

/**
 * Position de l'écran dont le haut est à `scrollTop`, ou null sans repère
 * visible. Avant le premier repère (en-tête de la page) : { ligne: 0, part: 0 }.
 */
export function readPosition(anchors, scrollTop) {
  let lastVisible = -1;
  for (let i = 0; i < anchors.length; i++) {
    const a = anchors[i];
    if (!a.visible) continue;
    if (lastVisible < 0 && scrollTop <= a.top) return { ligne: 0, part: 0 };
    lastVisible = i;
    if (a.top + a.height > scrollTop) {
      const part = a.height > 0 ? (scrollTop - a.top) / a.height : 0;
      return { ligne: i, part: clamp01(part) };
    }
  }
  return lastVisible < 0 ? null : { ligne: lastVisible, part: 1 };
}

/**
 * Défilement (scrollTop) qui amène la position en haut de l'écran, ou null
 * sans repère visible. Un repère masqué (accords masqués) est remplacé par
 * le repère visible suivant, pris à son début ; à défaut, le précédent.
 * { ligne: 0, part: 0 } (pilote en tête de page, ou début du suivi) amène le
 * début de la partition en haut de l'écran, sans l'en-tête ni ses boutons :
 * l'intro, les premiers accords et paroles occupent tout l'écran.
 */
export function targetScroll(anchors, pos) {
  if (anchors.length === 0) return null;
  if (pos.ligne <= 0 && pos.part <= 0) pos = { ligne: 0, part: 0 };
  const i = Math.min(Math.max(Math.trunc(pos.ligne), 0), anchors.length - 1);
  for (let j = i; j < anchors.length; j++) {
    const a = anchors[j];
    if (!a.visible) continue;
    const part = j === i ? clamp01(pos.part) : 0;
    return a.top + part * a.height;
  }
  for (let j = i - 1; j >= 0; j--) {
    const a = anchors[j];
    if (a.visible) return a.top + a.height;
  }
  return null;
}

function clamp01(x) {
  return Number.isFinite(x) ? Math.min(Math.max(x, 0), 1) : 0;
}
