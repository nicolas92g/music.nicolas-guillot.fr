// Découpage d'une ligne de paroles en syllabes chantées, pour placer les
// accords automatiquement (synchronisation des couplets). Heuristique du
// français chanté ; les erreurs se corrigent à la main dans l'éditeur.
// Logique pure (node --test).
//
// Règles :
// - un mot est une suite de lettres ; une apostrophe suivie d'une lettre
//   colle l'élision au mot suivant (« l'amour » : une seule attaque, sur
//   « l ») ; suivie d'autre chose, elle termine le mot (« terr’ sainte » :
//   le « e » élidé est écrit, il ne compte pas) ; le trait d'union et les
//   espaces séparent les mots ;
// - les noyaux sont les groupes de voyelles (« oi », « eau », « ou »…), sauf :
//   « ou » + voyelle se coupe (« ré-jou-is »), « é » + voyelle aussi
//   (« cré-er ») ; le « u » de « qu » et de « gu » + e/i est une consonne ;
//   « y » entre deux voyelles est une consonne (« pa-yer ») ;
// - entre deux noyaux, une consonne seule va à la syllabe suivante ; dans un
//   groupe, la dernière consonne va à la suivante, sauf les groupes
//   inséparables (ch, ph, th, gn, consonne + l ou r : « ta-bleau ») ;
// - un « e » écrit est chanté, y compris en fin de mot devant une voyelle et
//   en fin de ligne (« tem-pê-tes ») : les élisions s'écrivent avec une
//   apostrophe. Vérifié sur des couplets alignés à la main (voir les tests).

const VOWELS = "aeiouyàâäéèêëîïôöùûüÿœæ";
const isVowelChar = (ch) => VOWELS.includes(ch);
const isLetter = (ch) => ch !== undefined && /\p{L}/u.test(ch);
const INSEPARABLE = new Set(["ch", "ph", "th", "gn"]);

/**
 * Renvoie les positions (en points de code) où commence chaque syllabe
 * chantée de la ligne, dans l'ordre. Une ligne sans voyelle n'a aucune
 * syllabe.
 */
export function syllables(text) {
  const chars = Array.from(text);
  const lower = chars.map((c) => c.toLowerCase());
  const words = findWords(lower);
  const starts = [];
  for (const w of words) for (const s of wordSyllables(lower, w)) starts.push(s);
  return starts;
}

// Mots : suites de lettres. Une élision (lettres + apostrophe) est rattachée
// au mot qui suit : elle n'a pas de voyelle chantée propre.
function findWords(lower) {
  const words = [];
  let i = 0;
  let pendingStart = -1; // début d'une élision en attente (« l' », « qu' »)
  while (i < lower.length) {
    if (!isLetter(lower[i])) { i++; continue; }
    const start = i;
    while (isLetter(lower[i])) i++;
    if ((lower[i] === "'" || lower[i] === "’") && isLetter(lower[i + 1])) {
      if (pendingStart < 0) pendingStart = start;
      i++;
      continue;
    }
    words.push({ start: pendingStart >= 0 ? pendingStart : start, letters: start, end: i });
    pendingStart = -1;
  }
  if (pendingStart >= 0) words.push({ start: pendingStart, letters: pendingStart, end: i });
  return words;
}

// Classe chaque lettre d'un mot : voyelle (true) ou consonne (false).
function vowelMask(lower, from, to) {
  const mask = [];
  for (let i = from; i < to; i++) {
    const ch = lower[i];
    let v = isVowelChar(ch);
    const prev = lower[i - 1];
    const next = lower[i + 1];
    if (ch === "u" && (prev === "q" || (prev === "g" && (next === "e" || next === "i" || next === "é" || next === "è")))) v = false;
    if (ch === "y" && i > from && isVowelChar(prev) && i + 1 < to && isVowelChar(next)) v = false;
    mask.push(v);
  }
  return mask;
}

// Débuts des syllabes d'un mot.
function wordSyllables(lower, w) {
  const { letters, end } = w;
  const mask = vowelMask(lower, letters, end);
  // Noyaux : [début, fin) relatifs au mot.
  const nuclei = [];
  for (let i = 0; i < mask.length; ) {
    if (!mask[i]) { i++; continue; }
    let j = i + 1;
    while (j < mask.length && mask[j]) {
      const a = lower[letters + j - 1];
      const b = lower[letters + j];
      const ou = a === "u" && lower[letters + j - 2] === "o" && j - 2 >= i && b !== "e";
      // « é » + voyelle se coupe (« cré-er »), sauf « ée(s) » final (« ai-mée »).
      const rest = lower.slice(letters + j + 1, end).join("");
      const eacute = a === "é" && !(b === "e" && (rest === "" || rest === "s"));
      if (ou || eacute) break; // « jou-is », « cré-a »
      j++;
    }
    nuclei.push([i, j]);
    i = j;
  }
  if (nuclei.length === 0) return [];

  const starts = [w.start]; // première syllabe : début du mot (élision comprise)
  for (let k = 1; k < nuclei.length; k++) {
    const consStart = nuclei[k - 1][1];
    const consEnd = nuclei[k][0]; // consonnes entre deux noyaux : [consStart, consEnd)
    const n = consEnd - consStart;
    let cut = consEnd; // début de la syllabe k
    if (n === 1) cut = consEnd - 1;
    else if (n >= 2) {
      const c1 = lower[letters + consEnd - 2];
      const c2 = lower[letters + consEnd - 1];
      const inseparable = INSEPARABLE.has(c1 + c2) || ((c2 === "l" || c2 === "r") && !"lr".includes(c1));
      cut = inseparable ? consEnd - 2 : consEnd - 1;
    }
    starts.push(letters + cut);
  }
  return starts;
}
