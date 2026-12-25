import { useEffect, useState, type ReactNode } from "react";
import { useDataProvider, useTranslate } from "react-admin";
import {
  Alert,
  AppBar,
  Box,
  Button,
  CircularProgress,
  Dialog,
  IconButton,
  Stack,
  Toolbar,
  Tooltip,
  Typography,
} from "@mui/material";
import CloseOutlined from "@mui/icons-material/CloseOutlined";
import FullscreenOutlined from "@mui/icons-material/FullscreenOutlined";
import OpenInNewOutlined from "@mui/icons-material/OpenInNewOutlined";
import DownloadOutlined from "@mui/icons-material/DownloadOutlined";
import ZoomInOutlined from "@mui/icons-material/ZoomInOutlined";
import ZoomOutOutlined from "@mui/icons-material/ZoomOutOutlined";
import type {
  AppDataProvider,
  DocumentRecord,
} from "../../providers/dataProvider";

interface DocumentPreviewProps {
  document: DocumentRecord;
  scope: "admin" | "me";
  height?: number;
  // Extra controls for the row below the preview (e.g. removing the receipt).
  extraActions?: ReactNode;
}

type Kind = "image" | "pdf" | "other";

const kindOf = (document: DocumentRecord): Kind => {
  if (document.content_type === "application/pdf") return "pdf";
  // HEIC cannot be shown by most browsers; it is offered as download.
  if (
    document.content_type.startsWith("image/") &&
    document.content_type !== "image/heic"
  ) {
    return "image";
  }
  return "other";
};

interface ViewerProps {
  url: string;
  document: DocumentRecord;
  kind: Kind;
  height: number | string;
  actualSize?: boolean;
}

const Viewer = ({ url, document, kind, height, actualSize }: ViewerProps) => {
  const translate = useTranslate();
  if (kind === "image") {
    return (
      <Box
        component="img"
        src={url}
        alt={document.file_name}
        sx={
          actualSize
            ? { display: "block", maxWidth: "none" }
            : {
                display: "block",
                maxWidth: "100%",
                maxHeight: height,
                objectFit: "contain",
                mx: "auto",
              }
        }
      />
    );
  }

  if (kind === "pdf") {
    return (
      <Box
        component="iframe"
        src={url}
        title={document.file_name}
        sx={{ width: "100%", height, border: 0, display: "block" }}
      />
    );
  }

  return (
    <Typography variant="body2" sx={{ p: 2 }}>
      {translate("app.viewer.no_preview")}
    </Typography>
  );
};

// Shows an uploaded receipt, with a full screen view. The file needs the bearer token, so it is loaded as a
// blob first; "open in new tab" opens that blob.
export const DocumentPreview = ({
  document,
  scope,
  height = 600,
  extraActions,
}: DocumentPreviewProps) => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const translate = useTranslate();
  const [url, setUrl] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [fullScreen, setFullScreen] = useState(false);
  const [actualSize, setActualSize] = useState(false);

  useEffect(() => {
    let active = true;
    let objectUrl: string | null = null;

    dataProvider
      .fetchDocument(document.id, scope)
      .then((blob) => {
        if (!active) return;
        objectUrl = URL.createObjectURL(blob);
        setUrl(objectUrl);
      })
      .catch((e: Error) => active && setError(e.message));

    return () => {
      active = false;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [dataProvider, document.id, scope]);

  if (error) return <Alert severity="error">{error}</Alert>;
  if (!url) return <CircularProgress size={24} />;

  const kind = kindOf(document);

  const actions = (
    <>
      {kind !== "other" && (
        <Tooltip title={translate("app.viewer.new_tab")}>
          <IconButton
            size="small"
            component="a"
            href={url}
            target="_blank"
            rel="noopener"
            color="inherit"
          >
            <OpenInNewOutlined fontSize="small" />
          </IconButton>
        </Tooltip>
      )}
      <Tooltip title={translate("app.viewer.download")}>
        <IconButton
          size="small"
          component="a"
          href={url}
          download={document.file_name}
          color="inherit"
        >
          <DownloadOutlined fontSize="small" />
        </IconButton>
      </Tooltip>
    </>
  );

  return (
    <Box>
      <Box
        onClick={() => kind !== "other" && setFullScreen(true)}
        sx={{ cursor: kind === "image" ? "zoom-in" : "default" }}
      >
        <Viewer url={url} document={document} kind={kind} height={height} />
      </Box>

      <Stack direction="row" sx={{ alignItems: "center", gap: 0.5, mt: 0.5 }}>
        <Typography variant="caption" noWrap sx={{ flex: 1, minWidth: 0 }}>
          {document.file_name}
        </Typography>
        {kind !== "other" && (
          <Button
            size="small"
            startIcon={<FullscreenOutlined />}
            onClick={() => setFullScreen(true)}
          >
            {translate("app.viewer.full_screen")}
          </Button>
        )}
        {actions}
        {extraActions}
      </Stack>

      <Dialog fullScreen open={fullScreen} onClose={() => setFullScreen(false)}>
        <AppBar position="sticky" color="default" elevation={0}>
          <Toolbar variant="dense" sx={{ gap: 1 }}>
            <Typography variant="subtitle1" noWrap sx={{ flex: 1 }}>
              {document.file_name}
            </Typography>
            {kind === "image" && (
              <Tooltip
                title={translate(
                  actualSize ? "app.viewer.fit" : "app.viewer.actual_size",
                )}
              >
                <IconButton onClick={() => setActualSize((v) => !v)}>
                  {actualSize ? <ZoomOutOutlined /> : <ZoomInOutlined />}
                </IconButton>
              </Tooltip>
            )}
            {actions}
            <Tooltip title={translate("app.viewer.close")}>
              <IconButton edge="end" onClick={() => setFullScreen(false)}>
                <CloseOutlined />
              </IconButton>
            </Tooltip>
          </Toolbar>
        </AppBar>
        <Box
          sx={{
            flex: 1,
            overflow: "auto",
            bgcolor: "background.default",
            p: kind === "image" && !actualSize ? 1 : 0,
          }}
        >
          <Viewer
            url={url}
            document={document}
            kind={kind}
            height="calc(100vh - 64px)"
            actualSize={actualSize}
          />
        </Box>
      </Dialog>
    </Box>
  );
};
