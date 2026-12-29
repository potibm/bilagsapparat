import { useGetOne, useTranslate } from "react-admin";
import { Box, Typography } from "@mui/material";
import type { Expense } from "./types";

interface Profile {
  id: number;
  payout_iban: string;
  payout_name: string;
  payout_paypal: string;
}

const Line = ({ label, value }: { label: string; value: string }) => (
  <Typography variant="body2" sx={{ overflowWrap: "anywhere" }}>
    {label}: <strong>{value}</strong>
  </Typography>
);

// Where a reimbursement goes: the payout details copied when it was submitted. A member who had not entered any
// by then may have done so since, so the profile is shown in that case.
export const PayoutDetails = ({ record }: { record: Expense }) => {
  const translate = useTranslate();
  const snapshot = record.payout_snapshot;
  const hasSnapshot = Boolean(snapshot?.iban || snapshot?.paypal);
  const { data: profile } = useGetOne<Profile>(
    "users",
    { id: record.submitted_by_id ?? 0 },
    { enabled: !hasSnapshot && record.submitted_by_id != null },
  );

  const iban = hasSnapshot ? snapshot?.iban : profile?.payout_iban;
  const paypal = hasSnapshot ? snapshot?.paypal : profile?.payout_paypal;
  const name =
    (hasSnapshot ? snapshot?.name : profile?.payout_name) ||
    record.submitted_by_name;

  return (
    <Box>
      <Typography variant="body2">
        <strong>{translate("app.expense.pay_to")}</strong> {name}
      </Typography>
      {iban && <Line label="IBAN" value={iban} />}
      {paypal && <Line label="PayPal" value={paypal} />}
      {!iban && !paypal && (
        <Typography variant="body2" color="warning.main">
          {translate("app.expense.payout_missing")}
        </Typography>
      )}
      {!hasSnapshot && (iban || paypal) && (
        <Typography variant="caption" color="text.secondary">
          {translate("app.expense.payout_from_profile")}
        </Typography>
      )}
    </Box>
  );
};
