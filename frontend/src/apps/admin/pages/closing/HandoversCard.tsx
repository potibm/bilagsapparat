import { useState } from "react";
import { useDataProvider, useNotify, useTranslate } from "react-admin";
import {
  Button,
  Card,
  CardContent,
  Checkbox,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  IconButton,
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
import CheckCircleOutlined from "@mui/icons-material/CheckCircleOutlined";
import { useAppConfig } from "@core/config/useConfig";
import type { AppDataProvider } from "../../providers/dataProvider";
import type { CashHandover, Closing } from "./types";
import { amountText, typedAmount, useMoney } from "./money";

interface Draft {
  id?: number;
  shift: string;
  handedAt: string;
  amount: string;
  receivedBy: string;
  shiftLead: string;
  confirmed: boolean;
  notes: string;
}

// Cash handed over at the end of each shift.
export const HandoversCard = ({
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
  const money = useMoney();
  const { locale } = useAppConfig();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [busy, setBusy] = useState(false);

  const open = (handover?: CashHandover) =>
    setDraft({
      id: handover?.id,
      shift: handover?.shift ?? "",
      handedAt: handover?.handed_at ?? "",
      amount: handover ? amountText(handover.amount, locale.number_locale) : "",
      receivedBy: handover?.received_by ?? "",
      shiftLead: handover?.shift_lead ?? "",
      confirmed: handover?.confirmed ?? false,
      notes: handover?.notes ?? "",
    });

  const save = async () => {
    if (!draft) return;
    const amount = typedAmount(draft.amount);
    if (amount === null) {
      notify("app.closing.handovers.not_number", { type: "warning" });
      return;
    }
    setBusy(true);
    try {
      await dataProvider.saveCashHandover(
        {
          event_id: closing.event.id,
          shift: draft.shift.trim(),
          handed_at: draft.handedAt || null,
          amount,
          received_by: draft.receivedBy,
          shift_lead: draft.shiftLead,
          confirmed: draft.confirmed,
          notes: draft.notes,
        },
        draft.id,
      );
      setDraft(null);
      reload();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  const remove = async (handover: CashHandover) => {
    try {
      await dataProvider.deleteCashHandover(handover.id);
      reload();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    }
  };

  return (
    <Card>
      <CardContent>
        <Stack direction="row" sx={{ alignItems: "center", mb: 1 }}>
          <Typography variant="h6" sx={{ flex: 1 }}>
            {translate("app.closing.handovers.title")}
          </Typography>
          {editable && (
            <Button
              size="small"
              startIcon={<AddOutlined />}
              onClick={() => open()}
            >
              {translate("app.closing.handovers.add")}
            </Button>
          )}
        </Stack>
        {closing.handovers.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            {translate("app.closing.handovers.none")}
          </Typography>
        ) : (
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>
                  {translate("app.closing.handovers.shift")}
                </TableCell>
                <TableCell>
                  {translate("app.closing.handovers.handed_over")}
                </TableCell>
                <TableCell align="right">
                  {translate("app.closing.handovers.amount")}
                </TableCell>
                <TableCell>
                  {translate("app.closing.handovers.lead_received")}
                </TableCell>
                <TableCell />
              </TableRow>
            </TableHead>
            <TableBody>
              {closing.handovers.map((handover) => (
                <TableRow key={handover.id}>
                  <TableCell>
                    {handover.shift}
                    {handover.confirmed && (
                      <CheckCircleOutlined
                        color="success"
                        fontSize="inherit"
                        titleAccess={translate(
                          "app.closing.handovers.confirmed",
                        )}
                        sx={{ ml: 0.5, verticalAlign: "middle" }}
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    {handover.handed_at?.replace("T", " ") ?? ""}
                  </TableCell>
                  <TableCell align="right">{money(handover.amount)}</TableCell>
                  <TableCell>
                    {[handover.shift_lead, handover.received_by]
                      .filter(Boolean)
                      .join(" → ")}
                  </TableCell>
                  <TableCell align="right" sx={{ whiteSpace: "nowrap" }}>
                    {editable && (
                      <>
                        <IconButton
                          size="small"
                          aria-label={translate("ra.action.edit")}
                          onClick={() => open(handover)}
                        >
                          <EditOutlined fontSize="small" />
                        </IconButton>
                        <IconButton
                          size="small"
                          aria-label={translate("ra.action.delete")}
                          onClick={() => void remove(handover)}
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
            draft?.id
              ? "app.closing.handovers.edit"
              : "app.closing.handovers.add",
          )}
        </DialogTitle>
        {draft && (
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              <TextField
                label={translate("app.closing.handovers.shift")}
                required
                value={draft.shift}
                onChange={(e) => setDraft({ ...draft, shift: e.target.value })}
                helperText={translate("app.closing.handovers.shift_hint")}
              />
              <Stack direction="row" spacing={2}>
                <TextField
                  type="datetime-local"
                  label={translate("app.closing.handovers.handed_at")}
                  value={draft.handedAt}
                  onChange={(e) =>
                    setDraft({ ...draft, handedAt: e.target.value })
                  }
                  slotProps={{ inputLabel: { shrink: true } }}
                  fullWidth
                />
                <TextField
                  label={translate("app.closing.handovers.amount")}
                  required
                  value={draft.amount}
                  onChange={(e) =>
                    setDraft({ ...draft, amount: e.target.value })
                  }
                  slotProps={{ htmlInput: { inputMode: "decimal" } }}
                  fullWidth
                />
              </Stack>
              <Stack direction="row" spacing={2}>
                <TextField
                  label={translate("app.closing.handovers.shift_lead")}
                  value={draft.shiftLead}
                  onChange={(e) =>
                    setDraft({ ...draft, shiftLead: e.target.value })
                  }
                  fullWidth
                />
                <TextField
                  label={translate("app.closing.handovers.received_by")}
                  value={draft.receivedBy}
                  onChange={(e) =>
                    setDraft({ ...draft, receivedBy: e.target.value })
                  }
                  fullWidth
                />
              </Stack>
              <FormControlLabel
                control={
                  <Checkbox
                    checked={draft.confirmed}
                    onChange={(e) =>
                      setDraft({ ...draft, confirmed: e.target.checked })
                    }
                  />
                }
                label={translate("app.closing.handovers.confirmed_both")}
              />
              <TextField
                label={translate("app.closing.handovers.notes")}
                value={draft.notes}
                onChange={(e) => setDraft({ ...draft, notes: e.target.value })}
                multiline
              />
            </Stack>
          </DialogContent>
        )}
        <DialogActions>
          <Button onClick={() => setDraft(null)}>
            {translate("ra.action.cancel")}
          </Button>
          <Button
            variant="contained"
            disabled={busy || !draft?.shift.trim() || !draft?.amount.trim()}
            onClick={() => void save()}
          >
            {translate("ra.action.save")}
          </Button>
        </DialogActions>
      </Dialog>
    </Card>
  );
};
