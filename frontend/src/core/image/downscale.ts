// Phone photos are 4–12 MB; receipts stay readable at 2000 px. Downscaling happens in the browser before the
// upload, so capture stays fast on a weak festival connection.

export const MAX_EDGE = 2000;
export const JPEG_QUALITY = 0.82;

export const fitWithin = (
  width: number,
  height: number,
  maxEdge = MAX_EDGE,
) => {
  const scale = Math.min(1, maxEdge / Math.max(width, height));
  return {
    width: Math.round(width * scale),
    height: Math.round(height * scale),
  };
};

const jpegName = (name: string) =>
  `${name.replace(/\.[^.]+$/, "") || "receipt"}.jpg`;

// Returns a downscaled JPEG, or the original file when it is not an image the browser can decode
// (PDF, XML, HEIC on browsers without HEIC support) or when it is already small enough.
export const downscaleImage = async (file: File): Promise<File> => {
  if (
    !file.type.startsWith("image/") ||
    typeof createImageBitmap !== "function"
  ) {
    return file;
  }

  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file);
  } catch {
    return file;
  }

  const target = fitWithin(bitmap.width, bitmap.height);
  if (target.width === bitmap.width && file.type === "image/jpeg") {
    bitmap.close();
    return file;
  }

  const canvas = document.createElement("canvas");
  canvas.width = target.width;
  canvas.height = target.height;
  canvas.getContext("2d")?.drawImage(bitmap, 0, 0, target.width, target.height);
  bitmap.close();

  const blob = await new Promise<Blob | null>((resolve) =>
    canvas.toBlob(resolve, "image/jpeg", JPEG_QUALITY),
  );
  if (!blob) return file;

  return new File([blob], jpegName(file.name), { type: "image/jpeg" });
};

// Amount as typed on a phone: "12,50", "12.50", "1.234,50" → minor units (1250, 1250, 123450).
export const parseTypedAmount = (value: string): number | null => {
  const cleaned = value.trim().replace(/\s|€/g, "");
  if (cleaned === "") return null;

  const lastComma = cleaned.lastIndexOf(",");
  const lastDot = cleaned.lastIndexOf(".");
  const decimalSeparator = lastComma > lastDot ? "," : ".";
  const thousands = decimalSeparator === "," ? /\./g : /,/g;
  const normalized = cleaned
    .replace(thousands, "")
    .replace(decimalSeparator, ".");

  if (!/^\d+(\.\d{0,2})?$/.test(normalized)) return null;
  return Math.round(Number(normalized) * 100);
};
