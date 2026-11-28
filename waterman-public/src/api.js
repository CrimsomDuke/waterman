// Fetch wrappers for the Waterman public (unauthenticated, read-only) API.
// All calls use relative paths so Nginx routes /api/ to the Business Logic
// Service without CORS issues.

const API_URL = import.meta.env.VITE_WATERMAN_API_URL || '';
const MGS_URL = import.meta.env.VITE_MGS_API_URL || '/media';

const VIDEO_EXTENSIONS = ['.mp4', '.webm', '.ogv', '.ogg', '.mov'];

async function get(path) {
  const response = await fetch(`${API_URL}${path}`);
  let body;
  try {
    body = await response.json();
  } catch {
    throw new Error(`Respuesta inválida del servidor (${response.status})`);
  }
  if (!response.ok || body.Success === false) {
    throw new Error(body.ErrorMessage || `Error del servidor (${response.status})`);
  }
  return body.Data;
}

export async function fetchNodeInfo() {
  try {
    const response = await fetch('/node-info.json');
    if (!response.ok) return null;
    return await response.json();
  } catch {
    return null;
  }
}

export function fetchWaterBodies() {
  return get('/api/v1/public/water-bodies');
}

export function fetchWaterBodyDetail(id) {
  return get(`/api/v1/public/water-bodies/${id}`);
}

/**
 * Resolves the direct MGS URL for a media item. The backend already returns
 * a ready-to-use `url` for each media item; the VITE_MGS_API_URL prefix is
 * only used as a fallback for raw media IDs.
 */
export function mediaFileUrl(media) {
  if (!media) return '';
  if (media.url) return media.url;
  const id = typeof media === 'string' ? media : media.id;
  return `${MGS_URL}/api/v1/media/${id}`;
}

/** True when the media URL looks like a video (by extension). */
export function isVideoMedia(media) {
  const url = (mediaFileUrl(media) || '').toLowerCase();
  return VIDEO_EXTENSIONS.some((ext) => url.includes(ext));
}
