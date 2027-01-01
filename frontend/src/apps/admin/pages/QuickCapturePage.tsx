import { useEffect, useMemo, useRef, useState } from "react";
import { Link as RouterLink } from "react-router";
import {
  Title,
  useDataProvider,
  useNotify,
  usePermissions,
  useTranslate,
} from "react-admin";
import {
  Alert,
  Autocomplete,
  Box,
  Button,
  Chip,
  CircularProgress,
  Container,
  Link,
  Stack,
  TextField,
  ToggleButton,
  ToggleButtonGroup,
  Typography,
} from "@mui/material";
import EventOutlined from "@mui/icons-material/EventOutlined";
import PhotoCameraOutlined from "@mui/icons-material/PhotoCameraOutlined";
import UploadFileOutlined from "@mui/icons-material/UploadFileOutlined";
import { useAppConfig } from "@core/config/useConfig";
import { formatMoney } from "@core/money/money";
import { downscaleImage, parseTypedAmount } from "@core/image/downscale";
import { ReceiptStrip } from "../components/documents/ReceiptStrip";
import { isAdmin } from "../providers/permissions";
import {
  ReceiptScanDialog,
  type ScanResult,
} from "../components/scan/ReceiptScanDialog";
import type {
  AppDataProvider,
  BudgetItemOption,
  CaptureContext,
  CaptureResult,
  EInvoice,
  Profile,
} from "../providers/dataProvider";

type PaidBy = "me" | "org" | "invoice";

const RECENT_LIMIT = 6;
const recentKey = (eventId: number) => `bilagsapparat.recent.${eventId}`;

const loadRecent = (eventId: number): number[] => {
  try {
    const raw = window.localStorage.getItem(recentKey(eventId));
    return raw ? (JSON.parse(raw) as number[]) : [];
  } catch {
    return [];
  }
};

const rememberRecent = (eventId: number, itemId: number) => {
  try {
    const next = [itemId, ...loadRecent(eventId).filter((id) => id !== itemId)];
    window.localStorage.setItem(
      recentKey(eventId),
      JSON.stringify(next.slice(0, RECENT_LIMIT)),
    );
  } catch {
    // storage unavailable (private mode): recents are a convenience only
  }
};

// Mobile quick capture (/quick, without the admin layout): photo, amount, budget item, who paid, save.
export const QuickCapturePage = () => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const translate = useTranslate();
  const { permissions } = usePermissions();
  const { locale, payment_methods, modules } = useAppConfig();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const budgetItemRef = useRef<HTMLInputElement>(null);

  const [context, setContext] = useState<CaptureContext | null>(null);
  const [profile, setProfile] = useState<Profile | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [file, setFile] = useState<File | null>(null);
  const [original, setOriginal] = useState<File | null>(null);
  const [scanning, setScanning] = useState(false);
  const [eInvoice, setEInvoice] = useState<EInvoice | null>(null);
  const [preview, setPreview] = useState<string | null>(null);
  const [amount, setAmount] = useState("");
  const [item, setItem] = useState<BudgetItemOption | null>(null);
  const defaultPaidBy: PaidBy = modules.reimbursements ? "me" : "org";
  const [paidBy, setPaidBy] = useState<PaidBy>(defaultPaidBy);
  const [method, setMethod] = useState(payment_methods[0]?.key ?? "");
  const [dueDate, setDueDate] = useState("");
  const [description, setDescription] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<CaptureResult | null>(null);
  const [recent, setRecent] = useState<number[]>([]);

  useEffect(() => {
    let active = true;
    Promise.all([dataProvider.getCapture(), dataProvider.getProfile()])
      .then(([capture, me]) => {
        if (!active) return;
        setContext(capture);
        setProfile(me);
        setRecent(loadRecent(capture.event.id));
      })
      .catch((e: Error) => active && setLoadError(e.message));
    return () => {
      active = false;
    };
  }, [dataProvider]);

  useEffect(
    () => () => {
      if (preview) URL.revokeObjectURL(preview);
    },
    [preview],
  );

  const recentItems = useMemo(
    () =>
      recent
        .map((id) => context?.budget_items.find((option) => option.id === id))
        .filter((option): option is BudgetItemOption => option !== undefined),
    [recent, context],
  );

  if (loadError) {
    return (
      <Container maxWidth="sm" sx={{ py: 3 }}>
        <Alert severity="warning">{loadError}</Alert>
      </Container>
    );
  }
  if (!context || !profile) {
    return (
      <Box sx={{ display: "flex", justifyContent: "center", py: 6 }}>
        <CircularProgress />
      </Box>
    );
  }

  const cents = parseTypedAmount(amount);
  const missingPayout =
    paidBy === "me" && !profile.payout_iban && !profile.payout_paypal;
  const canSave =
    !saving &&
    cents !== null &&
    cents > 0 &&
    item !== null &&
    (paidBy !== "org" || method !== "");

  // Still missing before the receipt can be saved (shown under the disabled save button).
  const missing = [
    cents === null || cents <= 0 ? "app.capture.missing_amount" : null,
    item === null ? "app.capture.missing_item" : null,
    paidBy === "org" && method === "" ? "app.capture.missing_method" : null,
  ]
    .filter((field): field is string => field !== null)
    .map((key) => translate(key));

  // The values an e-invoice filled in go when another file replaces it; a chosen budget item stays.
  const clearEInvoice = () => {
    if (!eInvoice) return;
    const filledNote = [eInvoice.seller_name, eInvoice.number]
      .filter(Boolean)
      .join(" ");
    setEInvoice(null);
    setAmount("");
    setDueDate("");
    setPaidBy(defaultPaidBy);
    setDescription((current) => (current === filledNote ? "" : current));
  };

  const takeFile = (receipt: File, archived: File | null) => {
    setFile(receipt);
    setOriginal(archived);
    setPreview(
      receipt.type.startsWith("image/") ? URL.createObjectURL(receipt) : null,
    );
  };

  // An uploaded file is taken as it is (photos only downscaled); the camera goes through the scanner.
  // An e-invoice (XRechnung, ZUGFeRD) fills in amount, "invoice" and due date; the server takes over vendor,
  // invoice number and tax lines when it is saved.
  const pickFile = async (picked: File | undefined) => {
    if (!picked) return;
    takeFile(await downscaleImage(picked), null);
    clearEInvoice();

    const isDocument =
      picked.type === "application/pdf" ||
      picked.type.endsWith("/xml") ||
      picked.name.toLowerCase().endsWith(".xml");
    if (!isDocument) return;

    const invoice = await dataProvider.inspectEInvoice(picked);
    if (invoice?.credit_note) {
      notify("app.capture.credit_note", { type: "info" });
      return;
    }
    if (!invoice || invoice.gross_total <= 0) return;

    setEInvoice(invoice);
    setAmount(
      (invoice.due_payable / 100).toLocaleString(locale.number_locale, {
        minimumFractionDigits: 2,
        useGrouping: false,
      }),
    );
    setPaidBy("invoice");
    if (invoice.due_date) setDueDate(invoice.due_date);
    setDescription(
      (current) =>
        current ||
        [invoice.seller_name, invoice.number].filter(Boolean).join(" "),
    );
    // Only the budget item is left to choose.
    if (!item) setTimeout(() => budgetItemRef.current?.focus(), 0);
  };

  const scanned = (result: ScanResult) => {
    setScanning(false);
    clearEInvoice();
    takeFile(result.receipt, result.original ?? null);
  };

  const reset = () => {
    setFile(null);
    setOriginal(null);
    setEInvoice(null);
    setPreview(null);
    setAmount("");
    setItem(null);
    setDescription("");
    setDueDate("");
    setResult(null);
    setError(null);
  };

  const save = async () => {
    if (!canSave || cents === null || item === null) return;
    setSaving(true);
    setError(null);

    const form = new FormData();
    form.append("event_budget_item_id", String(item.id));
    form.append("gross_amount", String(cents));
    form.append("paid_by", paidBy);
    if (paidBy === "org") form.append("payment_method", method);
    if (paidBy === "invoice" && dueDate) form.append("due_date", dueDate);
    if (description) form.append("description", description);
    if (file) form.append("file", file, file.name);
    if (file && original) form.append("original", original, original.name);

    try {
      const saved = await dataProvider.captureExpense(form);
      rememberRecent(context.event.id, item.id);
      setRecent(loadRecent(context.event.id));
      setResult(saved);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const money = (value: number) =>
    formatMoney(value, locale.number_locale, locale.currency);

  let saveLabel = cents
    ? translate("app.capture.save_amount", { amount: money(cents) })
    : translate("app.capture.save");
  if (saving) saveLabel = translate("app.capture.saving");

  // Inside the normal layout: the app bar and the menu stay; the title names the event.
  const title = (
    <Title
      title={translate("app.capture.title", { event: context.event.name })}
    />
  );

  if (result) {
    return (
      <Box>
        {title}
        <Container maxWidth="sm" sx={{ py: 3 }}>
          <Alert severity="success" sx={{ mb: 2 }}>
            {translate("app.capture.saved", {
              amount: money(result.expense.gross_amount),
              item: item?.name ?? "",
              event: context.event.name,
            })}
            {translate(
              result.document
                ? "app.capture.with_receipt"
                : "app.capture.without_receipt",
            )}
          </Alert>
          {result.duplicate_of.length > 0 && (
            <Alert severity="warning" sx={{ mb: 2 }}>
              {translate("app.capture.duplicate")}
            </Alert>
          )}
          <Stack spacing={1}>
            <Button variant="contained" size="large" onClick={reset}>
              {translate("app.capture.another")}
            </Button>
            <Button component={RouterLink} to="/my-expenses">
              {translate("resources.my-expenses.name", { smart_count: 2 })}
            </Button>
          </Stack>
        </Container>
      </Box>
    );
  }

  return (
    <Box>
      {title}
      <ReceiptScanDialog
        open={scanning}
        onDone={scanned}
        onClose={() => setScanning(false)}
      />
      {preview && <ReceiptStrip src={preview} />}
      <Container maxWidth="sm" sx={{ py: 2 }}>
        <Stack spacing={2.5}>
          {/* The title is cut off on phones, so the event is named here too. */}
          <Alert severity="info" icon={<EventOutlined />}>
            {translate("app.capture.booked_on")}{" "}
            <strong>{context.event.name}</strong>
          </Alert>

          {/* 1. Photo */}
          <Box>
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*,application/pdf"
              hidden
              onChange={(e) => {
                void pickFile(e.target.files?.[0]);
                e.target.value = "";
              }}
            />
            {file && !preview && (
              <Typography variant="body2" sx={{ mb: 1 }}>
                {file.name}
              </Typography>
            )}
            <Stack direction="row" spacing={1}>
              <Button
                fullWidth
                size="large"
                variant={file ? "outlined" : "contained"}
                startIcon={<PhotoCameraOutlined />}
                onClick={() => setScanning(true)}
                sx={{ py: file ? 1 : 2.5 }}
              >
                {translate(
                  file ? "app.capture.scan_again" : "app.capture.scan",
                )}
              </Button>
              <Button
                fullWidth
                size="large"
                variant="outlined"
                startIcon={<UploadFileOutlined />}
                onClick={() => fileInputRef.current?.click()}
                sx={{ py: file ? 1 : 2.5 }}
              >
                {translate(
                  file ? "app.capture.other_file" : "app.capture.upload",
                )}
              </Button>
            </Stack>
          </Box>

          {eInvoice && (
            <Alert severity="info">
              {translate("app.capture.einvoice", {
                seller:
                  eInvoice.seller_name ||
                  translate("app.capture.unknown_seller"),
                number: eInvoice.number
                  ? translate("app.capture.einvoice_number", {
                      number: eInvoice.number,
                    })
                  : "",
              })}
            </Alert>
          )}

          {/* 2. Amount */}
          <TextField
            label={translate("app.capture.amount", {
              currency: locale.currency,
            })}
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            error={amount !== "" && cents === null}
            helperText={
              amount !== "" && cents === null
                ? translate("app.capture.amount_hint")
                : " "
            }
            slotProps={{ htmlInput: { inputMode: "decimal" } }}
          />

          {/* 3. Budget item */}
          {context.budget_items.length === 0 && (
            <Alert severity="warning">
              {translate("app.capture.no_items", {
                event: context.event.name,
              })}{" "}
              {isAdmin(permissions) ? (
                <>
                  {translate("app.capture.no_items_admin_before")}{" "}
                  <Link
                    component={RouterLink}
                    to={`/events/${context.event.id}/rollover`}
                  >
                    {translate("app.capture.no_items_admin_link")}
                  </Link>{" "}
                  {translate("app.capture.no_items_admin_after")}
                </>
              ) : (
                translate("app.capture.no_items_member")
              )}
            </Alert>
          )}
          <Box>
            {recentItems.length > 0 && (
              <Stack direction="row" sx={{ flexWrap: "wrap", gap: 1, mb: 1 }}>
                {recentItems.map((option) => (
                  <Chip
                    key={option.id}
                    label={option.name}
                    color={item?.id === option.id ? "primary" : "default"}
                    onClick={() => setItem(option)}
                  />
                ))}
              </Stack>
            )}
            <Autocomplete
              options={context.budget_items}
              groupBy={(option) => option.category_name}
              getOptionLabel={(option) => option.name}
              value={item}
              onChange={(_, value) => setItem(value)}
              isOptionEqualToValue={(a, b) => a.id === b.id}
              noOptionsText={translate("app.capture.no_options")}
              renderInput={(params) => (
                <TextField
                  {...params}
                  inputRef={budgetItemRef}
                  required
                  label={translate("app.capture.item")}
                  error={eInvoice !== null && item === null}
                  helperText={
                    eInvoice !== null && item === null
                      ? translate("app.capture.item_hint")
                      : undefined
                  }
                />
              )}
            />
          </Box>

          {/* 4. Who paid */}
          <Box>
            <Typography variant="subtitle2" sx={{ mb: 1 }}>
              {translate("app.capture.who_paid")}
            </Typography>
            <ToggleButtonGroup
              exclusive
              fullWidth
              value={paidBy}
              onChange={(_, value: PaidBy | null) => value && setPaidBy(value)}
            >
              {modules.reimbursements && (
                <ToggleButton value="me">
                  {translate("app.capture.paid_me")}
                </ToggleButton>
              )}
              <ToggleButton value="org">
                {translate("app.capture.paid_org")}
              </ToggleButton>
              <ToggleButton value="invoice">
                {translate("app.capture.paid_invoice")}
              </ToggleButton>
            </ToggleButtonGroup>

            {paidBy === "me" && missingPayout && (
              <Alert severity="info" sx={{ mt: 1 }}>
                {translate("app.capture.payout_before")}{" "}
                <Link component={RouterLink} to="/profile">
                  {translate("app.capture.payout_link")}
                </Link>{" "}
                {translate("app.capture.payout_after")}
              </Alert>
            )}
            {paidBy === "org" && (
              <Stack direction="row" sx={{ flexWrap: "wrap", gap: 1, mt: 1 }}>
                {payment_methods.map((m) => (
                  <Chip
                    key={m.key}
                    label={m.label}
                    color={method === m.key ? "primary" : "default"}
                    onClick={() => setMethod(m.key)}
                  />
                ))}
              </Stack>
            )}
            {paidBy === "invoice" && (
              <TextField
                type="date"
                label={translate("app.capture.due_date")}
                value={dueDate}
                onChange={(e) => setDueDate(e.target.value)}
                fullWidth
                sx={{ mt: 1 }}
                slotProps={{ inputLabel: { shrink: true } }}
              />
            )}
          </Box>

          <TextField
            label={translate("app.capture.note")}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />

          {error && <Alert severity="error">{error}</Alert>}

          <Button
            variant="contained"
            size="large"
            disabled={!canSave}
            onClick={save}
            sx={{ py: 1.5 }}
          >
            {saveLabel}
          </Button>
          {!saving && missing.length > 0 && (
            <Typography
              variant="body2"
              color="text.secondary"
              sx={{ textAlign: "center", mt: -1 }}
            >
              {translate("app.capture.missing", {
                fields: missing.join(", "),
              })}
            </Typography>
          )}
        </Stack>
      </Container>
    </Box>
  );
};
