import { useAppConfig } from "@core/config/useConfig";

// Axis labels: compact amounts ("12K €") from minor units.
export const useCompactMoney = () => {
  const { locale } = useAppConfig();
  const format = new Intl.NumberFormat(locale.number_locale, {
    style: "currency",
    currency: locale.currency,
    notation: "compact",
    maximumFractionDigits: 1,
  });
  return (cents: number) => format.format(cents / 100);
};

// A change in percent with its sign ("+12 %", "−3 %").
export const usePercent = () => {
  const { locale } = useAppConfig();
  const format = new Intl.NumberFormat(locale.number_locale, {
    maximumFractionDigits: 0,
    signDisplay: "exceptZero",
  });
  return (percent: number) => `${format.format(percent)} %`;
};
