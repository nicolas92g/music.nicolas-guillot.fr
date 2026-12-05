// Modification des paroles d'une ligne : les accords restent sur leurs
// lettres. Logique pure (node --test).

/**
 * Reporte les accords d'une ligne dont le texte passe de oldText à newText.
 * On compare le début commun et la fin commune des deux textes (en points de
 * code). Un accord est ancré sur la lettre de sa position (ou sur la fin de
 * ligne) :
 * - lettre dans le début commun : position inchangée ;
 * - lettre dans la fin commune (ou fin de ligne) : décalée de la différence
 *   de longueur, l'accord suit sa lettre ;
 * - lettre effacée ou remplacée : l'accord va au début du texte inséré, ou
 *   sur la lettre qui suit si rien n'a été inséré. Il n'est jamais perdu.
 *   S'il était en début de mot, il reste en début du mot qui le remplace
 *   (« le [G]soleil » → « la lune » : l'accord passe sur « la », pas « a »).
 * Renvoie de nouveaux accords, dans l'ordre des positions.
 */
export function remapChords(oldText, newText, chords) {
  const a = Array.from(oldText);
  const b = Array.from(newText);
  let pre = 0;
  while (pre < a.length && pre < b.length && a[pre] === b[pre]) pre++;
  let suf = 0;
  while (suf < a.length - pre && suf < b.length - pre && a[a.length - 1 - suf] === b[b.length - 1 - suf]) suf++;
  const oldEnd = a.length - suf; // lettres remplacées : [pre, oldEnd) de l'ancien texte
  const delta = b.length - a.length;
  return chords
    .map((c) => {
      let pos;
      if (c.pos < pre) pos = c.pos;
      else if (c.pos >= oldEnd) pos = c.pos + delta;
      else {
        pos = pre;
        const inserted = b.length - suf > pre;
        if (inserted && wordStart(a, c.pos)) while (pos > 0 && isLetter(b[pos - 1])) pos--;
      }
      return { ...c, pos: Math.max(0, Math.min(pos, b.length)) };
    })
    .sort((x, y) => x.pos - y.pos);
}

const isLetter = (ch) => ch !== undefined && /[\p{L}\p{N}]/u.test(ch);
const wordStart = (chars, i) => !isLetter(chars[i - 1]);
