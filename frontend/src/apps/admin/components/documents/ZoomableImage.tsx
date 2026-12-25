import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type MouseEvent,
} from "react";
import { Box, IconButton, Stack } from "@mui/material";
import ZoomInOutlined from "@mui/icons-material/ZoomInOutlined";
import ZoomOutOutlined from "@mui/icons-material/ZoomOutOutlined";
import FullscreenOutlined from "@mui/icons-material/FullscreenOutlined";

import { useTranslate } from "react-admin";
import { clampZoom, MAX_ZOOM, MIN_ZOOM } from "./zoom";

const TAP_ZOOM = 2.5;
const DOUBLE_TAP_MS = 300;

interface ZoomableImageProps {
  src: string;
  alt: string;
  height: number | string;
  onFullScreen?: () => void;
}

// An image to read details from (the total on a long receipt): pinch or double-tap to zoom, drag to move,
// +/- buttons for the mouse. Zoomed, the image is wider than the box and the box scrolls natively.
export const ZoomableImage = ({
  src,
  alt,
  height,
  onFullScreen,
}: ZoomableImageProps) => {
  const translate = useTranslate();
  const boxRef = useRef<HTMLDivElement>(null);
  const zoomRef = useRef(MIN_ZOOM);
  const anchorRef = useRef<{ x: number; y: number } | null>(null);
  const lastTapRef = useRef(0);
  const [zoom, setZoom] = useState(MIN_ZOOM);

  // Keep the point under the fingers (or the centre) in place when the zoom changes.
  useLayoutEffect(() => {
    const box = boxRef.current;
    const previous = zoomRef.current;
    zoomRef.current = zoom;
    if (!box || previous === zoom) return;

    const anchor = anchorRef.current ?? {
      x: box.clientWidth / 2,
      y: box.clientHeight / 2,
    };
    const factor = zoom / previous;
    box.scrollLeft = (box.scrollLeft + anchor.x) * factor - anchor.x;
    box.scrollTop = (box.scrollTop + anchor.y) * factor - anchor.y;
  }, [zoom]);

  // Pinch: touch events with preventDefault, so the page itself does not zoom.
  useEffect(() => {
    const box = boxRef.current;
    if (!box) return;

    let start: { distance: number; zoom: number } | null = null;
    const distance = (touches: TouchList) =>
      Math.hypot(
        touches[0].clientX - touches[1].clientX,
        touches[0].clientY - touches[1].clientY,
      );

    const onStart = (e: TouchEvent) => {
      if (e.touches.length !== 2) return;
      start = { distance: distance(e.touches), zoom: zoomRef.current };
    };
    const onMove = (e: TouchEvent) => {
      if (!start || e.touches.length !== 2) return;
      e.preventDefault();
      const rect = box.getBoundingClientRect();
      anchorRef.current = {
        x: (e.touches[0].clientX + e.touches[1].clientX) / 2 - rect.left,
        y: (e.touches[0].clientY + e.touches[1].clientY) / 2 - rect.top,
      };
      setZoom(clampZoom((start.zoom * distance(e.touches)) / start.distance));
    };
    const onEnd = () => {
      start = null;
      anchorRef.current = null;
    };

    box.addEventListener("touchstart", onStart, { passive: true });
    box.addEventListener("touchmove", onMove, { passive: false });
    box.addEventListener("touchend", onEnd);
    box.addEventListener("touchcancel", onEnd);
    return () => {
      box.removeEventListener("touchstart", onStart);
      box.removeEventListener("touchmove", onMove);
      box.removeEventListener("touchend", onEnd);
      box.removeEventListener("touchcancel", onEnd);
    };
  }, []);

  // Double tap (or double click) zooms into the tapped point, or back out.
  const onClick = (e: MouseEvent<HTMLDivElement>) => {
    const now = e.timeStamp;
    if (now - lastTapRef.current > DOUBLE_TAP_MS) {
      lastTapRef.current = now;
      return;
    }
    lastTapRef.current = 0;
    const rect = e.currentTarget.getBoundingClientRect();
    anchorRef.current = { x: e.clientX - rect.left, y: e.clientY - rect.top };
    setZoom((current) => (current > MIN_ZOOM ? MIN_ZOOM : TAP_ZOOM));
  };

  const step = (factor: number) => {
    anchorRef.current = null;
    setZoom((current) => clampZoom(current * factor));
  };

  const zoomed = zoom > MIN_ZOOM;

  return (
    <Box sx={{ position: "relative", height, bgcolor: "action.hover" }}>
      <Box
        ref={boxRef}
        onClick={onClick}
        sx={{
          height: "100%",
          overflow: zoomed ? "auto" : "hidden",
          touchAction: "pan-x pan-y",
          overscrollBehavior: "contain",
        }}
      >
        <Box
          component="img"
          src={src}
          alt={alt}
          draggable={false}
          sx={
            zoomed
              ? { display: "block", width: `${zoom * 100}%`, maxWidth: "none" }
              : {
                  display: "block",
                  width: "100%",
                  height: "100%",
                  objectFit: "contain",
                }
          }
        />
      </Box>
      <Stack
        direction="row"
        sx={{
          position: "absolute",
          right: 4,
          bottom: 4,
          bgcolor: "background.paper",
          borderRadius: 1,
          opacity: 0.9,
        }}
      >
        <IconButton
          size="small"
          aria-label={translate("app.viewer.zoom_out")}
          disabled={!zoomed}
          onClick={() => step(1 / 1.5)}
        >
          <ZoomOutOutlined fontSize="small" />
        </IconButton>
        <IconButton
          size="small"
          aria-label={translate("app.viewer.zoom_in")}
          disabled={zoom >= MAX_ZOOM}
          onClick={() => step(1.5)}
        >
          <ZoomInOutlined fontSize="small" />
        </IconButton>
        {onFullScreen && (
          <IconButton
            size="small"
            aria-label={translate("app.viewer.full_screen")}
            onClick={onFullScreen}
          >
            <FullscreenOutlined fontSize="small" />
          </IconButton>
        )}
      </Stack>
    </Box>
  );
};
