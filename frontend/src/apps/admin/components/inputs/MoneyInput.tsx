import { NumberInput, NumberInputProps } from "react-admin";
import { useAppConfig } from "@core/config/useConfig";
import { centsToUnits, unitsToCents } from "@core/money/money";

// Edits an amount stored in minor units: the user types units (e.g. 1500.50), the record keeps cents.
export const MoneyInput = (props: NumberInputProps) => {
  const { locale } = useAppConfig();

  return (
    <NumberInput
      step={0.01}
      min={0}
      helperText={locale.currency}
      {...props}
      format={(value: number | null | undefined) => centsToUnits(value)}
      parse={(value: string) => unitsToCents(value)}
    />
  );
};
