import { useState } from "react";
import { AppBar, Box, Dialog, IconButton, Toolbar } from "@mui/material";
import CloseOutlined from "@mui/icons-material/CloseOutlined";
import { useTranslate } from "react-admin";
import { ZoomableImage } from "./ZoomableImage";
import { useVisualViewport } from "./useVisualViewport";

// Share of the visible height the receipt takes while the form below is filled in.
const STRIP_SHARE = 0.38;
const STRIP_MAX_PX = 360;

// The receipt photo, kept in view at the top while the amount is typed (also above the iOS keyboard), with
// zoom and a full screen view. Render it as a direct child of the page so it can stay stuck while scrolling.
export const ReceiptStrip = ({ src }: { src: string }) => {
  const viewport = useVisualViewport();
  const translate = useTranslate();
  const [fullScreen, setFullScreen] = useState(false);
  const height = Math.round(
    Math.min(STRIP_MAX_PX, viewport.height * STRIP_SHARE),
  );

  return (
    <>
      <Box
        sx={{
          position: "sticky",
          top: viewport.top,
          zIndex: 2,
          bgcolor: "background.paper",
          boxShadow: 2,
        }}
      >
        <Box sx={{ maxWidth: 600, mx: "auto" }}>
          <ZoomableImage
            src={src}
            alt={translate("app.viewer.receipt")}
            height={height}
            onFullScreen={() => setFullScreen(true)}
          />
        </Box>
      </Box>

      <Dialog fullScreen open={fullScreen} onClose={() => setFullScreen(false)}>
        <AppBar position="static" color="default" elevation={0}>
          <Toolbar variant="dense" sx={{ justifyContent: "flex-end" }}>
            <IconButton
              edge="end"
              aria-label={translate("app.viewer.close")}
              onClick={() => setFullScreen(false)}
            >
              <CloseOutlined />
            </IconButton>
          </Toolbar>
        </AppBar>
        <Box sx={{ flex: 1, minHeight: 0 }}>
          <ZoomableImage
            src={src}
            alt={translate("app.viewer.receipt")}
            height="100%"
          />
        </Box>
      </Dialog>
    </>
  );
};
