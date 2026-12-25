import { useAppConfig } from "@core/config/useConfig";
import { formatMoney } from "@core/money/money";
import { parseTypedAmount } from "@core/image/downscale";

// Formats minor units in the instance's currency, exactly (lists that are matched against receipts).
export const useMoney = () => {
  const { locale } = useAppConfig();
  return (cents: number | null | undefined) =>
    formatMoney(cents ?? 0, locale.number_locale, locale.currency);
};

// Formats minor units rounded to whole currency units, for the overview (result, checks, decision): there
// the cents only distract. Stored values and the Excel export stay exact.
export const useWholeMoney = () => {
  const { locale } = useAppConfig();
  const format = new Intl.NumberFormat(locale.number_locale, {
    style: "currency",
    currency: locale.currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  });
  return (cents: number | null | undefined) =>
    format.format((cents ?? 0) / 100);
};

// Text of an amount for an input field: "1200" for whole amounts, "1234,50" otherwise (German locales).
export const amountText = (cents: number, numberLocale: string) =>
  (cents / 100).toLocaleString(numberLocale, {
    minimumFractionDigits: cents % 100 === 0 ? 0 : 2,
    maximumFractionDigits: 2,
    useGrouping: false,
  });

// A typed amount in minor units; null when it cannot be read.
export const typedAmount = (text: string) =>
  text.trim() === "" ? 0 : parseTypedAmount(text);
