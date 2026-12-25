import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type CSSProperties,
} from "react";
import {
  Alert,
  AppBar,
  Box,
  Button,
  ButtonBase,
  CircularProgress,
  Dialog,
  IconButton,
  Stack,
  Toolbar,
  Typography,
} from "@mui/material";
import CloseOutlined from "@mui/icons-material/CloseOutlined";
import type { CornerEditor, CornerPoints } from "scanic";
import { useTranslate } from "react-admin";
import { createReceiptDetector, type ReceiptDetector } from "./detector";
import { downscaleImage } from "@core/image/downscale";
import { canvasToJpeg, originalFileName, scanFileName } from "@core/image/scan";
import { brand } from "../../theme/MyTheme";

// The receipt to upload; for a scan also the unprocessed photo, which is archived next to it.
export interface ScanResult {
  receipt: File;
  original?: File;
}

// About eight detections per second: enough for a steady overlay without draining the battery.
const DETECT_INTERVAL_MS = 120;

const drawQuad = (canvas: HTMLCanvasElement, corners: CornerPoints | null) => {
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  if (!corners) return;

  const points = [
    corners.topLeft,
    corners.topRight,
    corners.bottomRight,
    corners.bottomLeft,
  ];
  ctx.beginPath();
  points.forEach((p, i) =>
    i === 0 ? ctx.moveTo(p.x, p.y) : ctx.lineTo(p.x, p.y),
  );
  ctx.closePath();
  ctx.fillStyle = "rgba(0, 255, 136, 0.18)";
  ctx.fill();
  ctx.lineWidth = Math.max(3, canvas.width / 250);
  ctx.strokeStyle = brand.mint;
  ctx.stroke();
};

interface CameraViewProps {
  onCapture: (photo: File, corners: CornerPoints | null) => void;
  onUnavailable: () => void;
}

// Live camera with the detected receipt outlined; the shutter keeps the full frame and the last detection.
const CameraView = ({ onCapture, onUnavailable }: CameraViewProps) => {
  const translate = useTranslate();
  const videoRef = useRef<HTMLVideoElement>(null);
  const overlayRef = useRef<HTMLCanvasElement>(null);
  const cornersRef = useRef<CornerPoints | null>(null);
  const [ready, setReady] = useState(false);
  const [found, setFound] = useState(false);

  useEffect(() => {
    let active = true;
    let stream: MediaStream | null = null;
    let timer: ReturnType<typeof setTimeout> | undefined;

    const detect = async (detector: ReceiptDetector) => {
      const video = videoRef.current;
      const overlay = overlayRef.current;
      if (!active || !video || !overlay) return;

      if (!document.hidden) {
        const corners = await detector.detect(video);
        if (!active) return;
        cornersRef.current = corners;
        setFound(corners !== null);
        drawQuad(overlay, corners);
      }
      timer = setTimeout(() => void detect(detector), DETECT_INTERVAL_MS);
    };

    const start = async () => {
      if (!navigator.mediaDevices?.getUserMedia) throw new Error("no camera");
      // Load the detector while the camera starts.
      const detectorLoading = createReceiptDetector();
      detectorLoading.catch(() => undefined);
      stream = await navigator.mediaDevices.getUserMedia({
        video: {
          facingMode: "environment",
          width: { ideal: 1920 },
          height: { ideal: 1440 },
        },
        audio: false,
      });
      const video = videoRef.current;
      const overlay = overlayRef.current;
      if (!active || !video || !overlay) return;

      video.srcObject = stream;
      await video.play();
      overlay.width = video.videoWidth;
      overlay.height = video.videoHeight;
      setReady(true);

      void detect(await detectorLoading);
    };

    start().catch(() => {
      if (active) onUnavailable();
    });

    return () => {
      active = false;
      clearTimeout(timer);
      stream?.getTracks().forEach((track) => track.stop());
    };
  }, [onUnavailable]);

  const capture = async () => {
    const video = videoRef.current;
    if (!video || !video.videoWidth) return;

    const canvas = document.createElement("canvas");
    canvas.width = video.videoWidth;
    canvas.height = video.videoHeight;
    canvas.getContext("2d")?.drawImage(video, 0, 0);
    const photo = await canvasToJpeg(canvas, `receipt-${Date.now()}.jpg`);
    if (photo) onCapture(photo, cornersRef.current);
  };

  const layer: CSSProperties = {
    position: "absolute",
    inset: 0,
    width: "100%",
    height: "100%",
    objectFit: "contain",
  };

  return (
    <>
      <Box sx={{ flex: 1, minHeight: 0, position: "relative" }}>
        <video ref={videoRef} playsInline muted style={layer} />
        <canvas ref={overlayRef} style={layer} />
        {!ready && (
          <Stack
            sx={{
              position: "absolute",
              inset: 0,
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <CircularProgress color="inherit" />
          </Stack>
        )}
      </Box>
      <Stack sx={{ alignItems: "center", p: 2, gap: 1 }}>
        <Typography variant="body2">
          {found ? translate("app.scan.found") : translate("app.scan.point")}
        </Typography>
        <ButtonBase
          aria-label={translate("app.scan.take")}
          disabled={!ready}
          onClick={() => void capture()}
          sx={{
            width: 72,
            height: 72,
            borderRadius: "50%",
            border: "4px solid #fff",
            bgcolor: found ? brand.mint : "rgba(255,255,255,0.25)",
            transition: "background-color 0.2s",
          }}
        />
      </Stack>
    </>
  );
};

interface CornerAdjustProps {
  photo: File;
  // Corners from the live camera; undefined: detect them in the photo first.
  corners?: CornerPoints | null;
  onDone: (result: ScanResult) => void;
  onRetake: () => void;
}

type Phase = "loading" | "found" | "not-found" | "failed";

// Shows the photo with draggable corners and cuts the receipt out straightened.
const CornerAdjust = ({
  photo,
  corners,
  onDone,
  onRetake,
}: CornerAdjustProps) => {
  const translate = useTranslate();
  const containerRef = useRef<HTMLDivElement>(null);
  const editorRef = useRef<CornerEditor | null>(null);
  const imageRef = useRef<HTMLImageElement | null>(null);
  const [phase, setPhase] = useState<Phase>("loading");
  const [working, setWorking] = useState(false);

  useEffect(() => {
    let active = true;
    const url = URL.createObjectURL(photo);

    const start = async () => {
      const image = new Image();
      image.src = url;
      await image.decode();

      const scanic = await import("scanic");
      let detected = corners;
      if (detected === undefined) {
        const detector = await createReceiptDetector();
        detected = await detector.detect(image);
      }
      const container = containerRef.current;
      if (!active || !container) return;

      imageRef.current = image;
      editorRef.current = scanic.createCornerEditor({
        container,
        image,
        corners: detected ?? undefined,
        toolbar: { enabled: false },
        magnifier: { enabled: true },
        theme: { accent: brand.mint, mask: "rgba(0, 0, 0, 0.5)" },
      });
      setPhase(detected ? "found" : "not-found");
    };

    start().catch(() => {
      if (active) setPhase("failed");
    });

    return () => {
      active = false;
      editorRef.current?.destroy();
      editorRef.current = null;
      imageRef.current = null;
      URL.revokeObjectURL(url);
    };
  }, [photo, corners]);

  const applyScan = async () => {
    const editor = editorRef.current;
    const image = imageRef.current;
    if (!editor || !image) return;

    setWorking(true);
    try {
      const { extractDocument } = await import("scanic");
      const result = await extractDocument(image, editor.getCorners(), {
        output: "canvas",
      });
      const scan =
        result.output instanceof HTMLCanvasElement
          ? await canvasToJpeg(result.output, scanFileName(photo.name))
          : null;
      if (!scan) {
        setPhase("failed");
        return;
      }
      onDone({
        receipt: scan,
        original: new File([photo], originalFileName(photo.name), {
          type: photo.type,
        }),
      });
    } catch {
      setPhase("failed");
    } finally {
      setWorking(false);
    }
  };

  return (
    <>
      <Box sx={{ px: 2 }}>
        {phase === "loading" && (
          <Stack direction="row" spacing={1} sx={{ alignItems: "center" }}>
            <CircularProgress size={16} color="inherit" />
            <Typography variant="body2">
              {translate("app.scan.looking")}
            </Typography>
          </Stack>
        )}
        {phase === "found" && (
          <Typography variant="body2">{translate("app.scan.drag")}</Typography>
        )}
        {phase === "not-found" && (
          <Alert severity="info" variant="filled">
            {translate("app.scan.not_found")}
          </Alert>
        )}
        {phase === "failed" && (
          <Alert severity="warning" variant="filled">
            {translate("app.scan.failed")}
          </Alert>
        )}
      </Box>

      <Box
        ref={containerRef}
        sx={{ flex: 1, minHeight: 0, width: "100%", my: 1 }}
      />

      <Stack direction="row" spacing={1} sx={{ p: 2, pt: 0 }}>
        <Button color="inherit" onClick={onRetake}>
          {translate("app.scan.retake")}
        </Button>
        <Box sx={{ flex: 1 }} />
        <Button color="inherit" onClick={() => onDone({ receipt: photo })}>
          {translate("app.scan.as_is")}
        </Button>
        <Button
          variant="contained"
          disabled={working || (phase !== "found" && phase !== "not-found")}
          onClick={() => void applyScan()}
        >
          {translate(working ? "app.scan.cutting" : "app.scan.use_scan")}
        </Button>
      </Stack>
    </>
  );
};

interface ReceiptScanDialogProps {
  open: boolean;
  onDone: (result: ScanResult) => void;
  onClose: () => void;
}

interface Shot {
  photo: File;
  corners?: CornerPoints | null;
}

// Scans a receipt with the phone camera: live view with the detected receipt outlined, then the corners
// can be adjusted and the receipt is cut out straightened. Without camera access in the browser (no
// permission, no HTTPS) the phone's camera app is used instead. scanic is loaded on first use only.
export const ReceiptScanDialog = ({
  open,
  onDone,
  onClose,
}: ReceiptScanDialogProps) => {
  const translate = useTranslate();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [shot, setShot] = useState<Shot | null>(null);
  const [cameraFailed, setCameraFailed] = useState(false);
  const cameraUnavailable = useCallback(() => setCameraFailed(true), []);
  const captured = useCallback(
    (photo: File, corners: CornerPoints | null) => setShot({ photo, corners }),
    [],
  );

  if (!open) return null;

  const close = () => {
    setShot(null);
    onClose();
  };

  const done = (result: ScanResult) => {
    setShot(null);
    onDone(result);
  };

  const fromCameraApp = async (file: File | undefined) => {
    if (file) setShot({ photo: await downscaleImage(file) });
  };

  return (
    <Dialog
      fullScreen
      open
      onClose={close}
      slotProps={{ paper: { sx: { bgcolor: "#111", color: "#fff" } } }}
    >
      <AppBar position="static" color="transparent" elevation={0}>
        <Toolbar variant="dense" sx={{ color: "#fff" }}>
          <Typography variant="subtitle1" sx={{ flex: 1 }}>
            {translate(shot ? "app.scan.crop" : "app.scan.title")}
          </Typography>
          <IconButton color="inherit" edge="end" onClick={close}>
            <CloseOutlined />
          </IconButton>
        </Toolbar>
      </AppBar>

      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        capture="environment"
        hidden
        onChange={(e) => {
          void fromCameraApp(e.target.files?.[0]);
          e.target.value = "";
        }}
      />

      {shot && (
        <CornerAdjust
          key={`${shot.photo.name}-${shot.photo.lastModified}`}
          photo={shot.photo}
          corners={shot.corners}
          onDone={done}
          onRetake={() => setShot(null)}
        />
      )}

      {!shot && !cameraFailed && (
        <CameraView onCapture={captured} onUnavailable={cameraUnavailable} />
      )}

      {!shot && cameraFailed && (
        <Stack spacing={2} sx={{ p: 3, alignItems: "center" }}>
          <Typography variant="body2" sx={{ textAlign: "center" }}>
            {translate("app.scan.no_camera")}
          </Typography>
          <Button
            variant="contained"
            onClick={() => fileInputRef.current?.click()}
          >
            {translate("app.scan.camera_app")}
          </Button>
        </Stack>
      )}
    </Dialog>
  );
};
