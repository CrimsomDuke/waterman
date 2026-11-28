import Alpine from 'alpinejs';
import { fetchNodeInfo, fetchWaterBodies, fetchWaterBodyDetail, mediaFileUrl, isVideoMedia } from './api.js';

/** Spanish labels for the internal water body type enums. */
const TYPE_LABELS = {
  RIVER: 'Río',
  STREAM: 'Arroyo',
  LAKE: 'Lago',
  WETLAND: 'Humedal',
};

/**
 * Maps a summary/detail payload into the badge color class used by the UI.
 * Thresholds follow the same NTU brackets used by the backend:
 *   < 1  muy clara (verde)        1–5  clara (verde)
 *   5–10 ligeramente turbia (amarillo)
 *   10–50 turbia (naranja)        > 50 muy turbia (rojo)
 */
function statusLevelFor(summary) {
  if (summary.latest_ntu == null) return 'sin-muestreos';
  const ntu = summary.latest_ntu;
  if (ntu < 5) return 'optima';
  if (ntu <= 10) return 'aceptable';
  if (ntu <= 50) return 'turbia';
  return 'muy-turbia';
}

const BADGE_CLASSES = {
  optima: 'bg-success',
  aceptable: 'bg-warning text-dark',
  turbia: 'bg-orange',
  'muy-turbia': 'bg-danger',
  'sin-muestreos': 'bg-secondary',
};

export function watermanPublic() {
  return {
    // Gallery state
    bodies: [],
    loading: true,
    error: '',
    filters: { search: '', type: '', status: '' },

    // Detail state
    detail: null,
    detailLoading: false,
    detailError: '',
    sampleRows: [],
    galleryItems: [],
    lightboxUrl: '',

    // Load-balancer node badge
    node: '',

    async init() {
      this.loadNodeInfo();
      await this.loadWaterBodies();
    },

    async loadNodeInfo() {
      const info = await fetchNodeInfo();
      this.node = info?.node || '';
    },

    async loadWaterBodies() {
      this.loading = true;
      this.error = '';
      try {
        this.bodies = (await fetchWaterBodies()) || [];
      } catch (err) {
        this.error = err.message || 'No se pudo conectar con el servidor. Intenta nuevamente más tarde.';
      } finally {
        this.loading = false;
      }
      console.log('Loaded water bodies:', this.bodies);
      console.log(this.error == '');

    },

    get filteredBodies() {
      const search = this.filters.search.trim().toLowerCase();
      return this.bodies.filter((body) => {
        const matchesSearch =
          !search ||
          body.name.toLowerCase().includes(search) ||
          (body.location_hint || '').toLowerCase().includes(search) ||
          this.typeLabel(body.type).toLowerCase().includes(search);
        const matchesType = !this.filters.type || body.type === this.filters.type;
        const matchesStatus = !this.filters.status || this.statusLevel(body) === this.filters.status;
        return matchesSearch && matchesType && matchesStatus;
      });
    },

    get availableTypes() {
      const types = new Set(this.bodies.map((body) => body.type));
      return [...types].sort();
    },

    typeLabel(type) {
      return TYPE_LABELS[type] || type;
    },

    statusLevel(body) {
      return statusLevelFor(body);
    },

    statusBadgeClass(body) {
      return BADGE_CLASSES[this.statusLevel(body)] || 'bg-secondary';
    },

    statusText(body) {
      return body.quality_status || 'Sin muestreos';
    },

    coverUrl(body) {
      return body.media && body.media.length > 0 ? mediaFileUrl(body.media[0]) : '';
    },

    isVideo(media) {
      return isVideoMedia(media);
    },

    mediaSrc(media) {
      return mediaFileUrl(media);
    },

    async openDetail(body) {
      this.detail = body; // show the card data immediately
      this.detailError = '';
      this.sampleRows = [];
      this.galleryItems = [];
      this.detailLoading = true;

      const modal = new bootstrap.Modal('#detailModal');
      modal.show();

      try {
        const data = await fetchWaterBodyDetail(body.id);
        this.detail = data;
        this.galleryItems = [...(data.media || []), ...(data.sampling_media || [])].map((media) => ({
          ...media,
          isVideo: isVideoMedia(media),
        }));
        this.sampleRows = this.buildSampleRows(data);
      } catch (err) {
        this.detailError = err.message || 'No se pudo cargar el detalle del cuerpo de agua.';
      } finally {
        this.detailLoading = false;
      }
    },

    /** Flattens the published researches into chronological table rows. */
    buildSampleRows(detail) {
      const rows = [];
      for (const research of detail.published_researches || []) {
        for (const analysis of research.turbidity_analyses || []) {
          rows.push({
            date: analysis.date,
            kind: 'turbidez',
            ntu: analysis.ntu,
            status: analysis.quality_status,
          });
        }
        for (const analysis of research.flow_analyses || []) {
          rows.push({
            date: analysis.date,
            kind: 'caudal',
            section: analysis.sample_site_section,
            speed: analysis.recorded_water_speed,
            flow: analysis.calculated_flow_q,
          });
        }
      }
      rows.sort((a, b) => new Date(b.date) - new Date(a.date));
      return rows;
    },

    formatDate(value) {
      if (!value) return '—';
      return new Date(value).toLocaleDateString('es-BO', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
      });
    },

    openLightbox(media) {
      this.lightboxUrl = mediaFileUrl(media);
    },

    closeLightbox() {
      this.lightboxUrl = '';
    },

    resetDetail() {
      this.detail = null;
      this.detailError = '';
      this.sampleRows = [];
      this.galleryItems = [];
      this.lightboxUrl = '';
    },
  };
}
