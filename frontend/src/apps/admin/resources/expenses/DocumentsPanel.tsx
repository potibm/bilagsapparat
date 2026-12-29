import { useRef, useState } from "react";
import {
  Button,
  useDataProvider,
  useNotify,
  useRecordContext,
  useRefresh,
  useTranslate,
} from "react-admin";
import {
  Box,
  Button as MuiButton,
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
import RemoveCircleOutlined from "@mui/icons-material/RemoveCircleOutlined";
import { DocumentPreview } from "../../components/documents/DocumentPreview";
import type {
  AppDataProvider,
  DocumentRecord,
} from "../../providers/dataProvider";
import { downscaleImage } from "@core/image/downscale";
import PhotoCameraOutlined from "@mui/icons-material/PhotoCameraOutlined";
import UploadFileOutlined from "@mui/icons-material/UploadFileOutlined";
import {
  ReceiptScanDialog,
  type ScanResult,
} from "../../components/scan/ReceiptScanDialog";
import { activeDocuments, originalOf, type Expense } from "./types";
import { EInvoiceCard } from "./EInvoiceCard";

// The archived original photo of a scanned receipt, shown on demand.
const OriginalPhoto = ({ document }: { document: DocumentRecord }) => {
  const translate = useTranslate();
  const [open, setOpen] = useState(false);
  return (
    <Box sx={{ mt: 0.5 }}>
      <MuiButton size="small" onClick={() => setOpen((v) => !v)}>
        {translate(
          open ? "app.documents.hide_original" : "app.documents.show_original",
        )}
      </MuiButton>
      {open && (
        <DocumentPreview document={document} scope="admin" height={400} />
      )}
    </Box>
  );
};

// Receipts of the expense: preview, upload another, void a wrong one (documents are never deleted).
export const DocumentsPanel = () => {
  const record = useRecordContext<Expense>();
  const translate = useTranslate();
  const dataProvider = useDataProvider<AppDataProvider>();
  const notify = useNotify();
  const refresh = useRefresh();
  const inputRef = useRef<HTMLInputElement>(null);
  const [voiding, setVoiding] = useState<DocumentRecord | null>(null);
  const [scanning, setScanning] = useState(false);
  const [reason, setReason] = useState("");

  if (!record) return null;
  const documents = activeDocuments(record);

  // An uploaded file is taken as it is (photos only downscaled); the camera goes through the scanner.
  const pick = async (file: File) => {
    await upload({ receipt: await downscaleImage(file) });
  };

  const upload = async ({ receipt, original }: ScanResult) => {
    setScanning(false);
    try {
      const result = await dataProvider.uploadDocument(
        record.id,
        receipt,
        original,
      );
      const duplicate = result.duplicate_of.length > 0;
      let message = result.einvoice
        ? "app.documents.uploaded_einvoice"
        : "app.documents.uploaded";
      if (duplicate) message = "app.documents.uploaded_duplicate";
      notify(message, { type: duplicate ? "warning" : "success" });
      refresh();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    }
  };

  const confirmVoid = async () => {
    if (!voiding) return;
    try {
      await dataProvider.voidDocument(voiding.id, reason || "voided");
      notify("app.documents.removed", { type: "info" });
      setVoiding(null);
      setReason("");
      refresh();
    } catch (e) {
      notify((e as Error).message, { type: "error" });
    }
  };

  return (
    <Card sx={{ height: "100%" }}>
      <CardContent>
        <Stack direction="row" sx={{ justifyContent: "space-between", mb: 1 }}>
          <Typography variant="h6">
            {translate("app.documents.receipt")}
          </Typography>
          {record.source === "app" && (
            <Stack direction="row">
              <Button
                label="app.documents.scan"
                onClick={() => setScanning(true)}
              >
                <PhotoCameraOutlined />
              </Button>
              <Button
                label="app.documents.upload"
                onClick={() => inputRef.current?.click()}
              >
                <UploadFileOutlined />
              </Button>
              <input
                ref={inputRef}
                type="file"
                accept="image/*,application/pdf,.xml"
                hidden
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  if (file) void pick(file);
                  e.target.value = "";
                }}
              />
            </Stack>
          )}
        </Stack>

        {documents.length === 0 && (
          <Typography variant="body2" color="text.secondary">
            {record.source === "import"
              ? translate("app.documents.imported")
              : translate("app.documents.none_yet")}
          </Typography>
        )}

        {documents.map((document) => {
          const original = originalOf(record, document);
          return (
            <Box key={document.id} sx={{ mb: 2 }}>
              <DocumentPreview
                document={document}
                scope="admin"
                extraActions={
                  <Button
                    label="app.documents.remove"
                    color="error"
                    onClick={() => setVoiding(document)}
                  >
                    <RemoveCircleOutlined />
                  </Button>
                }
              />
              <EInvoiceCard expense={record} document={document} />
              {original && <OriginalPhoto document={original} />}
            </Box>
          );
        })}
      </CardContent>

      <ReceiptScanDialog
        open={scanning}
        onDone={(result) => void upload(result)}
        onClose={() => setScanning(false)}
      />

      <Dialog open={voiding !== null} onClose={() => setVoiding(null)}>
        <DialogTitle>
          {translate("app.documents.remove_title", {
            name: voiding?.file_name ?? "",
          })}
        </DialogTitle>
        <DialogContent>
          <Typography variant="body2" sx={{ mb: 2 }}>
            {translate("app.documents.remove_text")}
          </Typography>
          <TextField
            label={translate("app.documents.remove_reason")}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            fullWidth
            autoFocus
          />
        </DialogContent>
        <DialogActions>
          <Button label="ra.action.cancel" onClick={() => setVoiding(null)} />
          <Button
            label="app.documents.remove"
            color="error"
            onClick={confirmVoid}
          />
        </DialogActions>
      </Dialog>
    </Card>
  );
};
