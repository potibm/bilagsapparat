import { useRef, useState } from "react";
import { useDataProvider, useNotify, useTranslate } from "react-admin";
import {
  Alert,
  Button,
  Card,
  CardContent,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  IconButton,
  MenuItem,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import EditOutlined from "@mui/icons-material/EditOutlined";
import DeleteOutlined from "@mui/icons-material/DeleteOutlined";
import AddOutlined from "@mui/icons-material/AddOutlined";
import UploadFileOutlined from "@mui/icons-material/UploadFileOutlined";
import { useAppConfig } from "@core/config/useConfig";
import type { AppDataProvider } from "../../providers/dataProvider";
import {
  incomeKinds,
  type Closing,
  type IncomeKind,
  type IncomeSource,
} from "./types";
import { useClosingLabels } from "./labels";
import { amountText, typedAmount, useMoney } from "./money";

interface Draft {
  id?: number;
  kind: IncomeKind;
  name: string;
  date: string;
  count: string;
  gross: string;
  rate: number;
  fees: string;
  notes: string;
}

const FEES_NOT_BOOKED = "app.closing.income.fees_not_booked";

// The event's income sources: presale (also imported from the ticket shop's CSV), card, cash, sponsors, other.
// Fees are booked as expenses automatically.
export const IncomeCard = ({
  closing,
  editable,
  reload,
}: {
  closing: Closing;
  editable: boolean;
  reload: () => void;
}) => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const translate = useTranslate();
  const labels = useClosingLabels();
  const money = useMoney();
  const { locale, tax } = useAppConfig();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [busy, setBusy] = useState(false);

  const eventId = closing.event.id;
  const canImport = closing.importers.presale === "generic_csv";

  const open = (source?: IncomeSource) =>
    setDraft(
      source
        ? {
            id: source.id,
            kind: source.kind,
            name: source.name,
            date: source.date ?? "",
            count: source.count ? String(source.count) : "",
            gross: amountText(source.gross_amount, locale.number_locale),
            rate: source.tax_rate_bp,
            fees: source.fees
              ? amountText(source.fees, locale.number_locale)
              : "",
            notes: source.notes,
          }
        : {
            kind: "sponsor",
            name: "",
            date: "",
            count: "",
            gross: "",
            rate: tax.default_vat_rate_bp,
            fees: "",
            notes: "",
          },
    );

  const save = async () => {
    if (!draft) return;
    const gross = typedAmount(draft.gross);
    const fees = typedAmount(draft.fees);
    if (gross === null || fees === null) {
      notify("app.closing.income.not_numbers", { type: "warning" });
      return;
    }

    setBusy(true);
    try {
      const result = await dataProvider.saveIncomeSource(
        {
          event_id: eventId,
          kind: draft.kind,
          name: draft.name.trim(),
          date: draft.date || null,
          count: Number(draft.count) || 0,
          gross_amount: gross,
          tax_rate_bp: draft.rate,
          fees,
          notes: draft.notes,
        },
        draft.id,
      );
      notify(
        result.fees_booked ? "app.closing.income.saved" : FEES_NOT_BOOKED,
        {
          type: result.fees_booked ? "success" : "warning",
        },
      );
      setDraft(null);
      reload();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  const remove = async (source: IncomeSource) => {
    try {
      await dataProvider.deleteIncomeSource(source.id);
      notify("app.closing.income.deleted");
      reload();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    }
  };

  const importFile = async (file: File | undefined) => {
    if (!file) return;
    try {
      const result = await dataProvider.importPresale(eventId, file);
      notify(
        result.fees_booked
          ? "app.closing.income.import_done"
          : "app.closing.income.import_done_no_fees",
        {
          type: result.fees_booked ? "success" : "warning",
          messageArgs: { rows: result.rows, sources: result.sources },
        },
      );
      reload();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    }
  };

  const rateLabel = (bp: number) => `${(bp / 100).toLocaleString()} %`;

  return (
    <Card>
      <CardContent>
        <Stack
          direction="row"
          sx={{ alignItems: "center", gap: 1, flexWrap: "wrap", mb: 1 }}
        >
          <Typography variant="h6" sx={{ flex: 1 }}>
            {translate(
              closing.modules.cash_register
                ? "app.closing.income.title_other"
                : "app.closing.income.title",
            )}
          </Typography>
          {editable && canImport && (
            <Button
              size="small"
              startIcon={<UploadFileOutlined />}
              onClick={() => fileInputRef.current?.click()}
            >
              {translate("app.closing.income.import")}
            </Button>
          )}
          {editable && (
            <Button
              size="small"
              variant="contained"
              startIcon={<AddOutlined />}
              onClick={() => open()}
            >
              {translate("app.closing.income.add")}
            </Button>
          )}
          <input
            ref={fileInputRef}
            type="file"
            accept=".csv,text/csv,text/plain"
            hidden
            onChange={(e) => {
              void importFile(e.target.files?.[0]);
              e.target.value = "";
            }}
          />
        </Stack>

        {closing.income_sources.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            {translate("app.closing.income.none")}
            {canImport && ` ${translate("app.closing.income.import_hint")}`}
          </Typography>
        ) : (
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{translate("app.closing.income.kind")}</TableCell>
                <TableCell>{translate("app.closing.income.name")}</TableCell>
                <TableCell align="right">
                  {translate("app.closing.income.count")}
                </TableCell>
                <TableCell align="right">
                  {translate("app.closing.income.gross")}
                </TableCell>
                <TableCell align="right">
                  {translate("app.closing.income.vat")}
                </TableCell>
                <TableCell align="right">
                  {translate("app.closing.income.fees")}
                </TableCell>
                <TableCell />
              </TableRow>
            </TableHead>
            <TableBody>
              {closing.income_sources.map((source) => (
                <TableRow key={source.id}>
                  <TableCell>{labels.kind(source.kind)}</TableCell>
                  <TableCell>
                    {source.name}
                    {source.importer && (
                      <Chip
                        size="small"
                        label={translate("app.closing.income.imported")}
                        sx={{ ml: 1 }}
                      />
                    )}
                  </TableCell>
                  <TableCell align="right">{source.count || ""}</TableCell>
                  <TableCell align="right">
                    {money(source.gross_amount)}
                  </TableCell>
                  <TableCell align="right">
                    {rateLabel(source.tax_rate_bp)}
                  </TableCell>
                  <TableCell align="right">
                    {source.fees ? money(source.fees) : ""}
                  </TableCell>
                  <TableCell align="right" sx={{ whiteSpace: "nowrap" }}>
                    {editable && (
                      <>
                        <IconButton
                          size="small"
                          aria-label={translate("ra.action.edit")}
                          onClick={() => open(source)}
                        >
                          <EditOutlined fontSize="small" />
                        </IconButton>
                        <IconButton
                          size="small"
                          aria-label={translate("ra.action.delete")}
                          onClick={() => void remove(source)}
                        >
                          <DeleteOutlined fontSize="small" />
                        </IconButton>
                      </>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </CardContent>

      <Dialog
        open={draft !== null}
        onClose={() => setDraft(null)}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>
          {translate(
            draft?.id ? "app.closing.income.edit" : "app.closing.income.add",
          )}
        </DialogTitle>
        {draft && (
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              <TextField
                select
                label={translate("app.closing.income.kind")}
                value={draft.kind}
                onChange={(e) =>
                  setDraft({ ...draft, kind: e.target.value as IncomeKind })
                }
              >
                {incomeKinds.map((kind) => (
                  <MenuItem key={kind} value={kind}>
                    {labels.kind(kind)}
                  </MenuItem>
                ))}
              </TextField>
              <TextField
                label={translate("app.closing.income.name")}
                required
                value={draft.name}
                onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                helperText={translate("app.closing.income.name_hint")}
              />
              <Stack direction="row" spacing={2}>
                <TextField
                  label={translate("app.closing.income.gross_amount")}
                  required
                  value={draft.gross}
                  onChange={(e) =>
                    setDraft({ ...draft, gross: e.target.value })
                  }
                  slotProps={{ htmlInput: { inputMode: "decimal" } }}
                  fullWidth
                />
                <TextField
                  select
                  label={translate("app.closing.income.vat_rate")}
                  value={draft.rate}
                  onChange={(e) =>
                    setDraft({ ...draft, rate: Number(e.target.value) })
                  }
                  sx={{ minWidth: 120 }}
                >
                  {tax.vat_rates_bp.map((rate) => (
                    <MenuItem key={rate} value={rate}>
                      {rateLabel(rate)}
                    </MenuItem>
                  ))}
                </TextField>
              </Stack>
              <Stack direction="row" spacing={2}>
                <TextField
                  label={translate("app.closing.income.fees")}
                  value={draft.fees}
                  onChange={(e) => setDraft({ ...draft, fees: e.target.value })}
                  helperText={translate("app.closing.income.fees_hint")}
                  slotProps={{ htmlInput: { inputMode: "decimal" } }}
                  fullWidth
                />
                <TextField
                  label={translate("app.closing.income.count")}
                  value={draft.count}
                  onChange={(e) =>
                    setDraft({ ...draft, count: e.target.value })
                  }
                  slotProps={{ htmlInput: { inputMode: "numeric" } }}
                  fullWidth
                />
                <TextField
                  type="date"
                  label={translate("app.closing.income.date")}
                  value={draft.date}
                  onChange={(e) => setDraft({ ...draft, date: e.target.value })}
                  slotProps={{ inputLabel: { shrink: true } }}
                  fullWidth
                />
              </Stack>
              <TextField
                label={translate("app.closing.income.notes")}
                value={draft.notes}
                onChange={(e) => setDraft({ ...draft, notes: e.target.value })}
                multiline
              />
              {draft.kind === "cash" && closing.modules.cash_register && (
                <Alert severity="info">
                  {translate("app.closing.income.cash_hint")}
                </Alert>
              )}
            </Stack>
          </DialogContent>
        )}
        <DialogActions>
          <Button onClick={() => setDraft(null)}>
            {translate("ra.action.cancel")}
          </Button>
          <Button
            variant="contained"
            disabled={busy || !draft?.name.trim() || !draft?.gross.trim()}
            onClick={() => void save()}
          >
            {translate("ra.action.save")}
          </Button>
        </DialogActions>
      </Dialog>
    </Card>
  );
};
