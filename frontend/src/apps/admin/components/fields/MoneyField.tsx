import { FieldProps, useRecordContext } from "react-admin";
import { Typography } from "@mui/material";
import { useAppConfig } from "@core/config/useConfig";
import { formatMoney } from "@core/money/money";

export interface MoneyFieldProps extends FieldProps {
  source: string;
}

// Shows an amount in minor units in the instance's locale and currency.
export const MoneyField = ({ source }: MoneyFieldProps) => {
  const record = useRecordContext<Record<string, unknown>>();
  const { locale } = useAppConfig();

  if (!record) return null;

  const value = record[source];
  return (
    <Typography component="span" variant="body2" sx={{ whiteSpace: "nowrap" }}>
      {typeof value === "number"
        ? formatMoney(value, locale.number_locale, locale.currency)
        : ""}
    </Typography>
  );
};
