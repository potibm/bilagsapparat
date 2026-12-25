// Money is stored and transferred as integer minor units (cents). These helpers convert at the UI edge.

const MINOR_UNITS = 100;

export const centsToUnits = (
  cents: number | null | undefined,
): number | null =>
  cents === null || cents === undefined ? null : cents / MINOR_UNITS;

export const unitsToCents = (
  units: number | string | null | undefined,
): number | null => {
  if (units === null || units === undefined || units === "") return null;
  const value = typeof units === "number" ? units : Number(units);
  return Number.isFinite(value) ? Math.round(value * MINOR_UNITS) : null;
};

export const formatMoney = (
  cents: number | null | undefined,
  locale: string,
  currency: string,
): string => {
  const units = centsToUnits(cents);
  if (units === null) return "";
  return new Intl.NumberFormat(locale, { style: "currency", currency }).format(
    units,
  );
};
