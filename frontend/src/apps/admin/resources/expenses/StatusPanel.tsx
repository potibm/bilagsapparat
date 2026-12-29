import { useState } from "react";
import {
  Button,
  useDataProvider,
  useNotify,
  useRecordContext,
  useRefresh,
  useTranslate,
} from "react-admin";
import {
  Alert,
  Card,
  CardContent,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import type {
  AppDataProvider,
  ExpenseAction,
} from "../../providers/dataProvider";
import { PayoutDetails } from "./PayoutDetails";
import {
  isSettled,
  isTransferOpen,
  paymentStatusChoices,
  type Expense,
} from "./types";

const today = () => new Date().toISOString().slice(0, 10);

const formatDate = (value: string | null) =>
  value ? new Date(value).toLocaleDateString() : "";

const paymentLabelKey = (record: Expense) =>
  paymentStatusChoices.find((c) => c.id === record.payment_status)?.name ??
  record.payment_status;

// Review and payment of an expense. Both are actions, not form fields: reviewed and rejected expenses are
// read-only until reopened, and a transfer is recorded with "mark as paid" (an unreviewed expense is
// reviewed in the same step, after a confirmation).
export const StatusPanel = () => {
  const record = useRecordContext<Expense>();
  const translate = useTranslate();
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const refresh = useRefresh();
  const [dialog, setDialog] = useState<"pay" | "reject" | null>(null);
  const [paidAt, setPaidAt] = useState(today);
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);

  if (!record || record.source === "import") return null;

  const run = async (
    action: ExpenseAction,
    body: Record<string, unknown> | undefined,
    message: string,
  ) => {
    setBusy(true);
    try {
      await dataProvider.expenseAction(record.id, action, body);
      notify(message, { type: "success" });
      setDialog(null);
      refresh();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  const submitted = record.review_status === "submitted";
  const canPay =
    isTransferOpen(record.payment_status) &&
    record.review_status !== "rejected";

  return (
    <Card sx={{ mb: 2 }}>
      <CardContent>
        <Stack spacing={1.5}>
          {record.review_status === "reviewed" && (
            <Alert
              severity="success"
              action={
                <Button
                  label="app.expense.reopen"
                  onClick={() =>
                    run("reopen", undefined, "app.expense.reopened")
                  }
                  disabled={busy}
                />
              }
            >
              {[
                translate("app.expense.reviewed"),
                record.reviewed_by &&
                  translate("app.expense.reviewed_by", {
                    name: record.reviewed_by,
                  }),
                record.reviewed_at &&
                  translate("app.expense.reviewed_on", {
                    date: formatDate(record.reviewed_at),
                  }),
                translate("app.expense.read_only_reopen"),
              ]
                .filter(Boolean)
                .join(" ")}
            </Alert>
          )}

          {record.review_status === "rejected" && (
            <Alert
              severity="error"
              action={
                <Button
                  label="app.expense.reopen"
                  onClick={() =>
                    run("reopen", undefined, "app.expense.reopened")
                  }
                  disabled={busy}
                />
              }
            >
              {translate("app.expense.rejected_info", {
                note: record.review_note,
              })}
            </Alert>
          )}

          {submitted && (
            <Alert
              severity="info"
              action={
                <Button
                  label="app.expense.reject"
                  color="error"
                  onClick={() => setDialog("reject")}
                />
              }
            >
              {translate("app.expense.waiting")}
            </Alert>
          )}

          {record.submitted_by_name && (
            <Typography variant="body2">
              {translate("app.expense.submitted_by", {
                name: record.submitted_by_name,
              })}
            </Typography>
          )}

          {(record.payment_status === "reimbursement_pending" ||
            record.payment_status === "reimbursed") && (
            <PayoutDetails record={record} />
          )}

          <Stack
            direction="row"
            sx={{ alignItems: "center", gap: 1, flexWrap: "wrap" }}
          >
            <Typography variant="body2" sx={{ flex: 1 }}>
              <strong>{translate("app.expense.payment")}</strong>{" "}
              {translate(paymentLabelKey(record))}
              {record.paid_at
                ? ` ${translate("app.expense.paid_on_date", { date: formatDate(record.paid_at) })}`
                : ""}
              {record.due_date && isTransferOpen(record.payment_status)
                ? ` · ${translate("app.expense.due_on", { date: formatDate(record.due_date) })}`
                : ""}
            </Typography>
            {canPay && (
              <Button
                label="app.expense.mark_paid"
                variant="contained"
                onClick={() => {
                  setPaidAt(today());
                  setDialog("pay");
                }}
              />
            )}
            {isSettled(record.payment_status) && (
              <Button
                label="app.expense.mark_unpaid"
                onClick={() =>
                  run("unpay", undefined, "app.expense.marked_unpaid")
                }
                disabled={busy}
              />
            )}
          </Stack>
        </Stack>
      </CardContent>

      <Dialog open={dialog === "pay"} onClose={() => setDialog(null)}>
        <DialogTitle>{translate("app.expense.mark_paid")}</DialogTitle>
        <DialogContent>
          {submitted && (
            <Alert severity="warning" sx={{ mb: 2 }}>
              {translate("app.expense.pay_unreviewed")}
            </Alert>
          )}
          <TextField
            type="date"
            label={translate("app.expense.paid_on")}
            value={paidAt}
            onChange={(e) => setPaidAt(e.target.value)}
            slotProps={{ inputLabel: { shrink: true } }}
            fullWidth
            sx={{ mt: 1 }}
          />
        </DialogContent>
        <DialogActions>
          <Button label="ra.action.cancel" onClick={() => setDialog(null)} />
          <Button
            label={
              submitted ? "app.expense.review_and_pay" : "app.expense.mark_paid"
            }
            variant="contained"
            disabled={busy || paidAt === ""}
            onClick={() =>
              run(
                "pay",
                { paid_at: paidAt, confirm_review: submitted },
                "app.expense.marked_paid",
              )
            }
          />
        </DialogActions>
      </Dialog>

      <Dialog open={dialog === "reject"} onClose={() => setDialog(null)}>
        <DialogTitle>{translate("app.expense.reject_title")}</DialogTitle>
        <DialogContent>
          <Typography variant="body2" sx={{ mb: 2 }}>
            {translate("app.expense.reject_text")}
          </Typography>
          <TextField
            label={translate("app.expense.reject_reason")}
            value={note}
            onChange={(e) => setNote(e.target.value)}
            fullWidth
            autoFocus
          />
        </DialogContent>
        <DialogActions>
          <Button label="ra.action.cancel" onClick={() => setDialog(null)} />
          <Button
            label="app.expense.reject"
            color="error"
            disabled={busy || note.trim() === ""}
            onClick={() =>
              run(
                "review",
                { decision: "rejected", note: note.trim() },
                "app.expense.rejected",
              )
            }
          />
        </DialogActions>
      </Dialog>
    </Card>
  );
};
