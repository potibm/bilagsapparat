import { useState } from "react";
import {
  useDataProvider,
  useNotify,
  useRefresh,
  useTranslate,
} from "react-admin";
import { Alert, Box, Button, Stack, Typography } from "@mui/material";
import { useAppConfig } from "@core/config/useConfig";
import { formatMoney } from "@core/money/money";
import type {
  AppDataProvider,
  DocumentRecord,
  EInvoice,
} from "../../providers/dataProvider";
import type { Expense } from "./types";

const formatDate = (value: string) =>
  value ? new Date(value).toLocaleDateString() : "—";

const formatName = (invoice: EInvoice) =>
  invoice.format === "ubl" ? "XRechnung (UBL)" : "XRechnung / ZUGFeRD";

// The data read from an uploaded e-invoice, with "apply to expense": vendor (found or created), invoice
// number, dates, IBAN, payment reference and the tax breakdown are taken over in one step.
export const EInvoiceCard = ({
  expense,
  document,
}: {
  expense: Expense;
  document: DocumentRecord;
}) => {
  const translate = useTranslate();
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const refresh = useRefresh();
  const { locale } = useAppConfig();
  const [busy, setBusy] = useState(false);
  const [warnings, setWarnings] = useState<string[]>([]);

  const invoice = document.einvoice;
  if (!invoice) return null;

  const money = (value: number) =>
    formatMoney(
      value,
      locale.number_locale,
      invoice.currency || locale.currency,
    );
  const editable =
    expense.source === "app" && expense.review_status === "submitted";

  const apply = async () => {
    setBusy(true);
    try {
      const result = await dataProvider.applyEInvoice(expense.id, document.id);
      setWarnings(result.warnings);
      notify(
        result.vendor_created
          ? "app.einvoice.applied_vendor"
          : "app.einvoice.applied",
        {
          type: result.warnings.length ? "warning" : "success",
          messageArgs: { name: invoice.seller_name },
        },
      );
      refresh();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Alert
      severity="info"
      icon={false}
      sx={{ mt: 1, "& .MuiAlert-message": { width: "100%" } }}
    >
      <Typography variant="subtitle2">
        {translate(
          invoice.credit_note
            ? "app.einvoice.credit_note"
            : "app.einvoice.einvoice",
        )}{" "}
        · {formatName(invoice)}
      </Typography>
      <Box
        component="dl"
        sx={{
          display: "grid",
          gridTemplateColumns: "auto 1fr",
          columnGap: 2,
          rowGap: 0.25,
          my: 1,
          "& dt": { color: "text.secondary" },
          "& dd": { m: 0 },
        }}
      >
        <dt>{translate("app.einvoice.seller")}</dt>
        <dd>{invoice.seller_name || "—"}</dd>
        <dt>{translate("app.einvoice.number")}</dt>
        <dd>{invoice.number || "—"}</dd>
        <dt>{translate("app.einvoice.dates")}</dt>
        <dd>
          {formatDate(invoice.issue_date)} / {formatDate(invoice.due_date)}
        </dd>
        <dt>{translate("app.einvoice.total")}</dt>
        <dd>
          {money(invoice.gross_total)}{" "}
          {translate("app.einvoice.net_suffix", {
            net: money(invoice.net_total),
          })}
        </dd>
        <dt>{translate("app.einvoice.iban")}</dt>
        <dd>{invoice.iban || "—"}</dd>
      </Box>
      {warnings.length > 0 && (
        <Stack spacing={0.5} sx={{ mb: 1 }}>
          {warnings.map((warning) => (
            <Alert key={warning} severity="warning">
              {warning}
            </Alert>
          ))}
        </Stack>
      )}
      {invoice.credit_note && (
        <Typography variant="body2" sx={{ mb: 1 }}>
          {translate("app.einvoice.credit_note_hint")}
        </Typography>
      )}
      {editable ? (
        <Button
          size="small"
          variant="contained"
          disabled={busy || invoice.credit_note}
          onClick={() => void apply()}
        >
          {translate("app.einvoice.apply")}
        </Button>
      ) : (
        <Typography variant="caption" color="text.secondary">
          {translate("app.einvoice.reopen_to_apply")}
        </Typography>
      )}
    </Alert>
  );
};
