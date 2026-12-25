import type { CornerPoints, ScanicImageSource, Scanner } from "scanic";

// Neural corner detector of scanic, with its model and runtime served from our own origin (see
// vite.config.ts). It finds receipts on cluttered tables and in poor light far better than the classical
// edge detector, which stays the fallback when the model cannot be loaded.
const ML_OPTIONS = {
  detector: "ml",
  ml: { assetBaseUrl: "/scanic-ml/" },
} as const;

export interface ReceiptDetector {
  detect: (source: ScanicImageSource) => Promise<CornerPoints | null>;
}

const cornersOf = async (
  scanner: Scanner,
  source: ScanicImageSource,
): Promise<CornerPoints | null> => {
  const result = await scanner.scan(source, { mode: "detect" });
  return result.success ? (result.corners ?? null) : null;
};

// Loads scanic on first use. The first ML detection downloads about 2 MB once (then cached by the browser).
export const createReceiptDetector = async (): Promise<ReceiptDetector> => {
  const { Scanner: ScannerClass } = await import("scanic");
  const classical = new ScannerClass();
  let ml: Scanner | null = new ScannerClass(ML_OPTIONS);
  await Promise.all([ml.initialize(), classical.initialize()]);

  return {
    detect: async (source) => {
      if (ml) {
        try {
          return await cornersOf(ml, source);
        } catch {
          ml = null; // model or runtime unavailable: classical from now on
        }
      }
      return cornersOf(classical, source).catch(() => null);
    },
  };
};
