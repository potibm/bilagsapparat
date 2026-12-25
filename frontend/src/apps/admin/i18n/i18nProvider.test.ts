import { describe, expect, it } from "vitest";
import { createI18nProvider, mergeMessages } from "./i18nProvider";
import { en } from "./en";

// The admin app's sources as text (Vite's glob import, also in Vitest).
const sources = import.meta.glob<string>(
  ["../**/*.ts", "../**/*.tsx", "!../**/*.test.ts", "!../**/*.test.tsx"],
  { query: "?raw", import: "default", eager: true },
);

const has = (tree: unknown, key: string) =>
  key
    .split(".")
    .reduce<unknown>(
      (node, part) =>
        node && typeof node === "object"
          ? (node as Record<string, unknown>)[part]
          : undefined,
      tree,
    ) !== undefined;

describe("i18n", () => {
  it("translates react-admin and the app into German", () => {
    const provider = createI18nProvider("de");
    expect(provider.translate("ra.action.save")).toBe("Speichern");
    expect(provider.translate("app.menu.capture")).toBe("Beleg erfassen");
    expect(
      provider.translate("resources.expenses.name", { smart_count: 2 }),
    ).toBe("Ausgaben");
  });

  it("falls back to English for keys without a German text", () => {
    const merged = mergeMessages({ a: "A", b: { c: "C" } }, { b: {} });
    expect(merged).toEqual({ a: "A", b: { c: "C" } });
  });

  // Every literal app.* key used in the code must exist (de.ts has the same shape by type).
  it("knows every app key the code uses", () => {
    expect(Object.keys(sources).length).toBeGreaterThan(20);
    const missing = Object.entries(sources).flatMap(([file, text]) =>
      [...text.matchAll(/["'`](app\.[a-z0-9_.]+)["'`]/gi)]
        .map((match) => match[1])
        .filter((key) => !has(en, key))
        .map((key) => `${file}: ${key}`),
    );
    expect(missing).toEqual([]);
  });
});
