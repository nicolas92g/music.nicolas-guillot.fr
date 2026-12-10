// Réduction des photos dans le navigateur, avant envoi à l'IA (création et
// retouche) : JPEG, 2000 pixels au plus sur le grand côté, orientation de
// l'appareil photo (EXIF) appliquée.

export const MAX_SIDE = 2000; // côté le plus long d'une photo réduite, en pixels
const QUALITY = 0.85; // qualité JPEG

/** Réencode une image en JPEG réduit ; rejette si le navigateur ne la lit pas. */
export async function reduce(file) {
  const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
  const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  canvas.getContext("2d").drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  const blob = await new Promise((ok) => canvas.toBlob(ok, "image/jpeg", QUALITY));
  if (!blob) throw new Error("conversion impossible");
  return blob;
}

/** Images d'un collage (presse-papiers), ou liste vide. */
export function pastedImages(event) {
  return [...(event.clipboardData?.files || [])].filter((f) => f.type.startsWith("image/"));
}
