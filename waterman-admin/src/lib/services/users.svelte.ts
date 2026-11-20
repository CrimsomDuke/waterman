import type { CreateUserRequest, RoleName, UpdateUserRequest, UserResponse } from '#lib/dtos/users';
import { usersRepository, type UserListQuery } from '#lib/repositories/users';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';

/**
 * Business logic for the users directory: keeps the paginated table state
 * and coordinates create/update/delete flows for /admin/users.
 */
class UsersStore {
	users = $state<UserResponse[]>([]);
	totalCount = $state(0);
	pageNumber = $state(1);
	pageSize = $state(10);
	searchTerm = $state('');
	roleFilter = $state<'' | RoleName>('');

	loading = $state(false);
	error = $state<string | null>(null);

	get pageCount(): number {
		return this.pageSize > 0 ? Math.max(1, Math.ceil(this.totalCount / this.pageSize)) : 1;
	}

	async load(): Promise<void> {
		this.loading = true;
		this.error = null;
		try {
			const query: UserListQuery = {
				searchTerm: this.searchTerm.trim() || undefined,
				role: this.roleFilter || undefined,
				pageNumber: this.pageNumber,
				pageSize: this.pageSize
			};
			const page = await usersRepository.list(query);
			this.users = page.Data;
			this.totalCount = page.TotalCount;
			this.pageNumber = page.PageNumber;
			this.pageSize = page.PageSize || this.pageSize;
		} catch (err) {
			this.error = getErrorMessage(err);
			this.users = [];
		} finally {
			this.loading = false;
		}
	}

	async search(term: string): Promise<void> {
		this.searchTerm = term;
		this.pageNumber = 1;
		await this.load();
	}

	async filterByRole(role: '' | RoleName): Promise<void> {
		this.roleFilter = role;
		this.pageNumber = 1;
		await this.load();
	}

	async goToPage(page: number): Promise<void> {
		if (page < 1 || page > this.pageCount || page === this.pageNumber) return;
		this.pageNumber = page;
		await this.load();
	}

	/** Creates a user. Returns null on success, the error message otherwise. */
	async create(request: CreateUserRequest): Promise<string | null> {
		try {
			await usersRepository.create(request);
			this.pageNumber = 1;
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/** Updates a user's names. Returns null on success, the error message otherwise. */
	async update(id: string, request: UpdateUserRequest): Promise<string | null> {
		try {
			await usersRepository.update(id, request);
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/** Deletes a user. Returns null on success, the error message otherwise. */
	async remove(id: string): Promise<string | null> {
		try {
			await usersRepository.remove(id);
			// Keep the current page stable when deleting the last row of a page.
			if (this.users.length === 1 && this.pageNumber > 1) this.pageNumber -= 1;
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}
}

export const usersStore = new UsersStore();
