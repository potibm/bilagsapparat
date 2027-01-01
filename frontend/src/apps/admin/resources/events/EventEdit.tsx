import { useState } from "react";
import {
  Button,
  Edit,
  SimpleForm,
  TopToolbar,
  useDataProvider,
  useNotify,
  useRecordContext,
  useRefresh,
  useTranslate,
} from "react-admin";
import CheckCircleOutlined from "@mui/icons-material/CheckCircleOutlined";
import RadioButtonUncheckedOutlined from "@mui/icons-material/RadioButtonUncheckedOutlined";
import { Chip } from "@mui/material";
import TableViewOutlined from "@mui/icons-material/TableViewOutlined";
import FolderZipOutlined from "@mui/icons-material/FolderZipOutlined";
import type { AppDataProvider } from "../../providers/dataProvider";
import { exportFileName } from "./exportFileName";
import { Link } from "react-router";
import { EventInputs } from "./EventInputs";
import { PastFigures } from "./PastFigures";
import type { Event } from "./types";

const RolloverButton = () => {
  const record = useRecordContext<Event>();
  if (!record) return null;

  return (
    <Button
      component={Link}
      to={`/events/${record.id}/rollover`}
      label="app.event.rollover"
    />
  );
};

const BudgetButton = () => {
  const record = useRecordContext<Event>();
  if (!record) return null;

  const filter = encodeURIComponent(JSON.stringify({ event_id: record.id }));
  return (
    <Button
      component={Link}
      to={`/event-budget-items?filter=${filter}`}
      label="app.event.budget"
    />
  );
};

// Downloads the Excel workbook (live formulas, docs/excel-export.md) or the accountant ZIP (workbook, CSV
// and all receipts). Both need the bearer token, so they are fetched as blobs.
const ExportButton = ({ kind }: { kind: "xlsx" | "zip" }) => {
  const record = useRecordContext<Event>();
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const [busy, setBusy] = useState(false);
  if (!record) return null;

  const download = async () => {
    setBusy(true);
    try {
      const blob = await dataProvider.fetchExport(Number(record.id), kind);
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = exportFileName(record.name, record.year, kind);
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 10_000);
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Button
      label={kind === "xlsx" ? "app.event.export_xlsx" : "app.event.export_zip"}
      disabled={busy}
      onClick={() => void download()}
    >
      {kind === "xlsx" ? <TableViewOutlined /> : <FolderZipOutlined />}
    </Button>
  );
};

const ClosingButton = () => {
  const record = useRecordContext<Event>();
  if (!record) return null;

  return (
    <Button
      component={Link}
      to={`/events/${record.id}/closing`}
      label="app.event.closing"
    />
  );
};

// The active event is the one quick capture books receipts on.
export const ActiveEventToggle = () => {
  const record = useRecordContext<Event>();
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const refresh = useRefresh();
  const translate = useTranslate();
  const [busy, setBusy] = useState(false);
  if (!record) return null;

  if (record.is_active) {
    return (
      <Chip
        color="success"
        icon={<CheckCircleOutlined />}
        label={translate("app.event.active")}
      />
    );
  }
  if (record.status === "locked") return null;

  const activate = async () => {
    setBusy(true);
    try {
      await dataProvider.activateEvent(record.id);
      notify("app.event.activated", { type: "success" });
      refresh();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Button
      label="app.event.activate"
      disabled={busy}
      onClick={() => void activate()}
    >
      <RadioButtonUncheckedOutlined />
    </Button>
  );
};

const EventEditActions = () => (
  <TopToolbar>
    <ActiveEventToggle />
    <BudgetButton />
    <ClosingButton />
    <RolloverButton />
    <ExportButton kind="xlsx" />
    <ExportButton kind="zip" />
  </TopToolbar>
);

export const EventEdit = () => (
  <Edit actions={<EventEditActions />} mutationMode="pessimistic">
    <SimpleForm>
      <EventInputs />
      <PastFigures />
    </SimpleForm>
  </Edit>
);
