import { JPEG_QUALITY } from "./downscale";

// File names of a scanned receipt and of the photo it was cut from ("IMG_1234.jpg" → "IMG_1234-scan.jpg").
export const scanFileName = (name: string) =>
  `${name.replace(/\.[^.]+$/, "") || "receipt"}-scan.jpg`;

export const originalFileName = (name: string) =>
  `${name.replace(/\.[^.]+$/, "") || "receipt"}-original.jpg`;

export const canvasToJpeg = async (
  canvas: HTMLCanvasElement,
  name: string,
): Promise<File | null> => {
  const blob = await new Promise<Blob | null>((resolve) =>
    canvas.toBlob(resolve, "image/jpeg", JPEG_QUALITY),
  );
  return blob ? new File([blob], name, { type: "image/jpeg" }) : null;
};
