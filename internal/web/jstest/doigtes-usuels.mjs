// Doigtés usuels de référence, imposés par les tests (accords.test.js) et
// respectés par le réglage des poids du classement.
/**
 * Doigtés usuels de référence. « first » : doit être le premier proposé ;
 * « top3 » : parmi les trois premiers ; « listed » : parmi les propositions.
 */
export const REFERENCE = {
  first: {
    Am: "x02210", C: "x32010", D: "xx0232", E: "022100", G: "320003", A: "x02220", Em: "022000", Dm: "xx0231",
    E7: "020100", A7: "x02020", D7: "xx0212", G7: "320001", B7: "x21202",
    Am7: "x02010", Em7: "020000", Dm7: "xx0211", Cmaj7: "x32000", Bm: "x24432", "F#m": "244222",
    // Barrés longs à peu de doigts : préférés aux formes ouvertes bizarres.
    F: "133211", Fm: "133111", Fm7: "131111", Gm: "355333", Gm7: "353333", Bb: "x13331", Bbm: "x13321",
    Cm: "x35543", Cm7: "x35343",
  },
  top3: {
    B: "x24442", C7: "x32310", "C/E": "032010", Cm7b5: "x3434x", Bm7b5: "x2323x",
    Fmaj7: "xx3210",
  },
  listed: { Cm7b5: "8x887x", Am: "577555", Am7: "575555", Bm7: "x24232" },
};

