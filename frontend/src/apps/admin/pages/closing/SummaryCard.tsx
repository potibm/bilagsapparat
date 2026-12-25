import { Link } from "react-router";
import {
  Box,
  Card,
  CardContent,
  Divider,
  Link as MuiLink,
  Stack,
  Typography,
} from "@mui/material";
import { useTranslate } from "react-admin";
import type { Closing } from "./types";
import { useClosingLabels } from "./labels";
import { useWholeMoney } from "./money";

const expensesLink = (filter: Record<string, unknown>) =>
  `/expenses?filter=${encodeURIComponent(JSON.stringify(filter))}`;

const Row = ({
  label,
  value,
  strong,
}: {
  label: string;
  value: string;
  strong?: boolean;
}) => (
  <Stack direction="row" sx={{ justifyContent: "space-between", gap: 2 }}>
    <Typography variant="body2" sx={{ fontWeight: strong ? 700 : undefined }}>
      {label}
    </Typography>
    <Typography
      variant="body2"
      sx={{ fontWeight: strong ? 700 : undefined, whiteSpace: "nowrap" }}
    >
      {value}
    </Typography>
  </Stack>
);

// Income, expenses and the surplus, at the configured amount basis; plus what is still open.
export const SummaryCard = ({ closing }: { closing: Closing }) => {
  const money = useWholeMoney();
  const translate = useTranslate();
  const labels = useClosingLabels();
  const { summary, event } = closing;
  const basis = translate(
    closing.amount_basis === "gross"
      ? "app.event.basis.gross"
      : "app.event.basis.net",
  );

  return (
    <Card>
      <CardContent>
        <Typography variant="h6" gutterBottom>
          {translate("app.closing.summary.result", { basis })}
        </Typography>
        <Stack spacing={0.5}>
          {Object.entries(summary.income_by_kind).map(([kind, amount]) => (
            <Row
              key={kind}
              label={translate("app.closing.summary.kind_gross", {
                kind: labels.kind(kind),
              })}
              value={money(amount)}
            />
          ))}
          <Row
            label={translate("app.closing.summary.income", { basis })}
            value={money(summary.income)}
          />
          <Row
            label={translate("app.closing.summary.expenses", {
              basis,
              fees: money(summary.fees),
            })}
            value={`− ${money(summary.expenses)}`}
          />
          <Divider />
          <Row
            label={translate(
              summary.surplus >= 0
                ? "app.closing.summary.surplus"
                : "app.closing.summary.deficit",
            )}
            value={money(summary.surplus)}
            strong
          />
        </Stack>

        <Box sx={{ mt: 2 }}>
          {!summary.has_income && (
            <Typography variant="body2" color="warning.main">
              {translate("app.closing.summary.no_income")}
            </Typography>
          )}
          {summary.open_transfers > 0 && (
            <Typography variant="body2">
              {translate("app.closing.summary.to_transfer")}{" "}
              <MuiLink
                component={Link}
                to={expensesLink({ to_transfer: true, event_id: event.id })}
              >
                {translate("app.closing.summary.to_transfer_link", {
                  smart_count: summary.open_transfers,
                  sum: money(summary.open_transfer_sum),
                })}
              </MuiLink>{" "}
              {translate("app.closing.summary.to_transfer_after")}
            </Typography>
          )}
          {summary.unreviewed > 0 && (
            <Typography variant="body2">
              {translate("app.closing.summary.unreviewed")}{" "}
              <MuiLink
                component={Link}
                to={expensesLink({
                  review_status: "submitted",
                  event_id: event.id,
                })}
              >
                {translate("app.home.expense_count", {
                  smart_count: summary.unreviewed,
                })}
              </MuiLink>
            </Typography>
          )}
        </Box>
      </CardContent>
    </Card>
  );
};
