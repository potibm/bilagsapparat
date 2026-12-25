export const MIN_ZOOM = 1;
export const MAX_ZOOM = 6;

export const clampZoom = (zoom: number) =>
  Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, zoom));
