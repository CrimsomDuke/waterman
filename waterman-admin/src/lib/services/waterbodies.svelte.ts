import type { WaterBodyMediaListResponse, WaterBodyResponse } from '#lib/dtos/waterbodies';
import type { CreateWaterBodyRequest, UpdateWaterBodyRequest } from '#lib/dtos/waterbodies';
import { waterBodiesRepository } from '#lib/repositories/waterbodies';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';
import { mediaService } from '#lib/services/media.svelte';

const PAGE_SIZE = 10;

/** Reactive state for the water bodies directory and gallery management. */
class WaterBodiesStore {
	waterBodies = $state<WaterBodyResponse[]>([]);
	pageNumber = $state(1);
	totalCount = $state(0);
	searchTerm = $state('');
	loading = $state(false);
	error = $state<string | null>(null);

	// --- Gallery state (per selected water body) ---
	gallery = $state<WaterBodyMediaListResponse | null>(null);
	galleryLoading = $state(false);
	galleryUploading = $state(false);
	galleryError = $state<string | null>(null);

	get pageCount(): number {
		return Math.max(1, Math.ceil(this.totalCount / PAGE_SIZE));
	}

	async load(): Promise<void> {
		this.loading = true;
		this.error = null;
		try {
			const result = await waterBodiesRepository.list({
				searchTerm: this.searchTerm.trim() || undefined,
				pageNumber: this.pageNumber,
				pageSize: PAGE_SIZE
			});
			this.waterBodies = result.Data;
			this.totalCount = result.TotalCount;
			this.pageNumber = result.PageNumber;
		} catch (err) {
			this.error = getErrorMessage(err);
			this.waterBodies = [];
		} finally {
			this.loading = false;
		}
	}

	async search(term: string): Promise<void> {
		this.searchTerm = term;
		this.pageNumber = 1;
		await this.load();
	}

	async goToPage(page: number): Promise<void> {
		if (page < 1 || page > this.pageCount || page === this.pageNumber) return;
		this.pageNumber = page;
		await this.load();
	}

	async create(request: CreateWaterBodyRequest): Promise<string | null> {
		try {
			await waterBodiesRepository.create(request);
			this.pageNumber = 1;
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async update(id: string, request: UpdateWaterBodyRequest): Promise<string | null> {
		try {
			await waterBodiesRepository.update(id, request);
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/**
	 * Deletes a water body. Domain restrictions (linked researches) surface
	 * as the returned error message.
	 */
	async remove(id: string): Promise<string | null> {
		try {
			await waterBodiesRepository.remove(id);
			if (this.waterBodies.length === 1 && this.pageNumber > 1) this.pageNumber -= 1;
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}


	async openGallery(waterBody: WaterBodyResponse): Promise<void> {
		this.gallery = null;
		this.galleryError = null;
		this.galleryLoading = true;
		try {
			this.gallery = await waterBodiesRepository.listMedia(waterBody.id);
		} catch (err) {
			this.galleryError = getErrorMessage(err);
		} finally {
			this.galleryLoading = false;
		}
	}

	closeGallery(): void {
		this.gallery = null;
		this.galleryError = null;
	}

	async uploadToGallery(waterBody: WaterBodyResponse, files: File[]): Promise<void> {
		if (files.length === 0) return;
		this.galleryUploading = true;
		this.galleryError = null;
		try {
			const count = await mediaService.uploadAndLink(files, (ids) =>
				waterBodiesRepository.linkMedia(waterBody.id, ids)
			);
			this.gallery = await waterBodiesRepository.listMedia(waterBody.id);
			this.galleryError = count === 0 ? 'No files were selected.' : null;
		} catch (err) {
			this.galleryError = getErrorMessage(err);
		} finally {
			this.galleryUploading = false;
		}
	}

	/** Unlinks one media item from the water body gallery. */
	async removeFromGallery(waterBody: WaterBodyResponse, mediaId: string): Promise<void> {
		this.galleryError = null;
		try {
			await waterBodiesRepository.unlinkMedia(waterBody.id, mediaId);
			if (this.gallery) {
				this.gallery = {
					...this.gallery,
					media: this.gallery.media.filter((item) => item.id !== mediaId),
					media_ids: this.gallery.media_ids.filter((id) => id !== mediaId)
				};
			}
		} catch (err) {
			this.galleryError = getErrorMessage(err);
		}
	}
}

export const waterBodiesStore = new WaterBodiesStore();
