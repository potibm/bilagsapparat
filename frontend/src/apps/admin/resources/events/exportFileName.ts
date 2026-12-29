// Mirrors the server's file name ("Evoke" 2026 → "evoke-2026.xlsx").
export const exportFileName = (
  name: string,
  year: number,
  kind: "xlsx" | "zip",
) => {
  let base =
    name
      .toLowerCase()
      .replace(/[^\p{L}\p{N}._-]+/gu, "-")
      .replace(/^-+|(?<!-)-+$/g, "") || "event";
  if (!base.includes(String(year))) base = `${base}-${year}`;
  return `${base}.${kind}`;
};
