import { useState } from "react";
import {
  Button,
  Edit,
  SimpleForm,
  TopToolbar,
  useDataProvider,
  useNotify,
  useRecordContext,
} from "react-admin";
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

const EventEditActions = () => (
  <TopToolbar>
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
