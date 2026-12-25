import { Link } from "react-router";
import { Title, useGetList, useTranslate } from "react-admin";
import {
  Button,
  Card,
  CardContent,
  Chip,
  List,
  ListItemButton,
  ListItemText,
  Stack,
  Typography,
} from "@mui/material";
import PhotoCameraOutlined from "@mui/icons-material/PhotoCameraOutlined";
import ReceiptOutlined from "@mui/icons-material/ReceiptOutlined";
import { useAppConfig } from "@core/config/useConfig";
import { formatMoney } from "@core/money/money";
import type { Expense } from "../resources/expenses/types";

const RECENT = 5;

const Status = ({ expense }: { expense: Expense }) => {
  const translate = useTranslate();
  const chip = (key: string, color?: "error" | "warning" | "success") => (
    <Chip
      size="small"
      color={color ?? "default"}
      label={translate(`app.home.status.${key}`)}
    />
  );

  if (expense.review_status === "rejected") return chip("rejected", "error");
  if (expense.payment_status === "reimbursement_pending") {
    return chip("reimbursement_pending", "warning");
  }
  if (expense.payment_status === "reimbursed") {
    return chip("reimbursed", "success");
  }
  if (expense.review_status === "submitted") return chip("in_review");
  return chip("done", "success");
};

// Landing page for members: capture a receipt, and see what happened to the own expenses.
export const MemberHome = () => {
  const { locale, modules } = useAppConfig();
  const translate = useTranslate();
  const money = (cents: number) =>
    formatMoney(cents, locale.number_locale, locale.currency);

  const { data = [], total } = useGetList<Expense>("my-expenses", {
    pagination: { page: 1, perPage: 50 },
    sort: { field: "id", order: "DESC" },
  });

  const pending = data.filter(
    (e) =>
      e.payment_status === "reimbursement_pending" &&
      e.review_status !== "rejected",
  );
  const pendingSum = pending.reduce((sum, e) => sum + e.gross_amount, 0);

  return (
    <Stack spacing={2} sx={{ mt: 2, maxWidth: 640 }}>
      <Title title="app.home.title" />
      <Card>
        <CardContent>
          <Stack direction={{ xs: "column", sm: "row" }} spacing={1}>
            <Button
              variant="contained"
              size="large"
              component={Link}
              to="/quick"
              startIcon={<PhotoCameraOutlined />}
            >
              {translate("app.menu.capture")}
            </Button>
            <Button
              size="large"
              component={Link}
              to="/my-expenses"
              startIcon={<ReceiptOutlined />}
            >
              {translate("resources.my-expenses.name", { smart_count: 2 })}
            </Button>
          </Stack>
          {modules.reimbursements && pending.length > 0 && (
            <Typography variant="body2" sx={{ mt: 2 }}>
              {translate("app.home.waiting_reimbursement")}{" "}
              <strong>{money(pendingSum)}</strong> (
              {translate("app.home.expense_count", {
                smart_count: pending.length,
              })}
              )
            </Typography>
          )}
        </CardContent>
      </Card>

      {data.length > 0 && (
        <Card>
          <CardContent sx={{ pb: 1 }}>
            <Typography variant="h6">{translate("app.home.recent")}</Typography>
            <List dense disablePadding>
              {data.slice(0, RECENT).map((expense) => (
                <ListItemButton
                  key={expense.id}
                  component={Link}
                  to={`/my-expenses/${expense.id}/show`}
                  sx={{ px: 0, gap: 1 }}
                >
                  <ListItemText
                    primary={
                      expense.description ||
                      expense.vendor_name ||
                      expense.budget_item_name
                    }
                    secondary={
                      expense.date
                        ? new Date(expense.date).toLocaleDateString(
                            locale.number_locale,
                          )
                        : undefined
                    }
                  />
                  <Typography variant="body2" sx={{ whiteSpace: "nowrap" }}>
                    {money(expense.gross_amount)}
                  </Typography>
                  <Status expense={expense} />
                </ListItemButton>
              ))}
            </List>
            {(total ?? 0) > RECENT && (
              <Button component={Link} to="/my-expenses" size="small">
                {translate("app.home.all_expenses", { smart_count: total })}
              </Button>
            )}
          </CardContent>
        </Card>
      )}
    </Stack>
  );
};
