import {
  Card,
  CardContent,
  Chip,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Typography,
} from "@mui/material";
import { useTranslate } from "react-admin";
import type { CheckResult } from "./types";
import { useClosingLabels } from "./labels";
import { useWholeMoney } from "./money";

// The configured reconciliation checks: two sums and their difference against the tolerance.
export const ChecksCard = ({ checks }: { checks: CheckResult[] }) => {
  const money = useWholeMoney();
  const translate = useTranslate();
  const labels = useClosingLabels();
  if (checks.length === 0) return null;

  const side = (terms: CheckResult["left"]) =>
    terms.map((t) => `${labels.term(t.key)} ${money(t.amount)}`).join(" + ");

  return (
    <Card>
      <CardContent>
        <Typography variant="h6" gutterBottom>
          {translate("app.closing.checks.title")}
        </Typography>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>{translate("app.closing.checks.check")}</TableCell>
              <TableCell>{translate("app.closing.checks.compares")}</TableCell>
              <TableCell align="right">
                {translate("app.closing.checks.difference")}
              </TableCell>
              <TableCell />
            </TableRow>
          </TableHead>
          <TableBody>
            {checks.map((check) => (
              <TableRow key={check.key}>
                <TableCell>{labels.check(check.key)}</TableCell>
                <TableCell>
                  <Stack>
                    <Typography variant="body2">
                      {side(check.left)} = {money(check.left_sum)}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      {translate("app.closing.checks.vs")} {side(check.right)} ={" "}
                      {money(check.right_sum)}
                    </Typography>
                  </Stack>
                </TableCell>
                <TableCell align="right" sx={{ whiteSpace: "nowrap" }}>
                  {money(check.difference)}
                  {check.difference_percent !== null &&
                    ` (${check.difference_percent.toFixed(1)} %)`}
                </TableCell>
                <TableCell>
                  {!check.available ? (
                    <Chip
                      size="small"
                      label={translate("app.closing.checks.no_data")}
                    />
                  ) : check.ok ? (
                    <Chip
                      size="small"
                      color="success"
                      label={translate("app.closing.checks.ok")}
                    />
                  ) : (
                    <Chip
                      size="small"
                      color="error"
                      label={translate("app.closing.checks.over", {
                        percent: check.tolerance_percent,
                      })}
                    />
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  );
};
