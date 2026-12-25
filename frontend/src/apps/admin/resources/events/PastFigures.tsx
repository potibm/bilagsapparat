import { useAppConfig } from "@core/config/useConfig";
import { Box, Typography } from "@mui/material";
import { useTranslate } from "react-admin";
import { useClosingLabels } from "../../pages/closing/labels";
import { MoneyInput } from "../../components/inputs/MoneyInput";

// Figures of an event closed before the app, for the comparison in later closings. The expenses come from the
// imported expenses; the surplus is computed.
export const PastFigures = () => {
  const translate = useTranslate();
  const labels = useClosingLabels();
  const { tax, surplus_pots } = useAppConfig();
  const basis = translate(
    tax.amount_basis === "gross"
      ? "app.event.basis.gross"
      : "app.event.basis.net",
  );

  return (
    <Box sx={{ width: "100%", mt: 2 }}>
      <Typography variant="subtitle1">
        {translate("app.event.past_figures")}
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
        {translate("app.event.past_figures_hint")}
      </Typography>
      <MoneyInput
        source="legacy_summary.income"
        label={translate("app.event.past_income", { basis })}
      />
      <MoneyInput
        source="legacy_summary.sponsoring"
        label={translate("app.event.past_sponsoring", { basis })}
      />
      {surplus_pots.map((pot) => (
        <MoneyInput
          key={pot}
          source={`legacy_summary.allocations.${pot}`}
          label={labels.pot(pot)}
        />
      ))}
    </Box>
  );
};
