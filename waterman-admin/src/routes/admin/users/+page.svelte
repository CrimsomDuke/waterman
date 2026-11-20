<script lang="ts">
	import { onMount } from 'svelte';
	import type { RoleName, UserResponse } from '#lib/dtos/users';
	import { ROLES } from '#lib/dtos/users';
	import { usersStore } from '#lib/services/users.svelte';

	const store = usersStore;

	onMount(() => {
		void store.load();
	});

	// --- Create / Edit form state ---
	let showForm = $state(false);
	let editingUser = $state<UserResponse | null>(null);
	let saving = $state(false);
	let formError = $state<string | null>(null);
	let formUsername = $state('');
	let formFirstName = $state('');
	let formLastName = $state('');
	let formPassword = $state('');
	let formRole = $state<RoleName>('TECHNICIAN');

	function openCreate(): void {
		editingUser = null;
		formUsername = '';
		formFirstName = '';
		formLastName = '';
		formPassword = '';
		formRole = 'TECHNICIAN';
		formError = null;
		showForm = true;
	}

	function openEdit(user: UserResponse): void {
		editingUser = user;
		formUsername = user.username;
		formFirstName = user.first_name;
		formLastName = user.last_name;
		formPassword = '';
		formRole = user.role_name;
		formError = null;
		showForm = true;
	}

	function closeForm(): void {
		showForm = false;
		editingUser = null;
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving) return;

		saving = true;
		formError = null;
		const error = editingUser
			? await store.update(editingUser.id, {
					first_name: formFirstName.trim(),
					last_name: formLastName.trim()
				})
			: await store.create({
					username: formUsername.trim(),
					first_name: formFirstName.trim(),
					last_name: formLastName.trim(),
					password: formPassword,
					role_name: formRole
				});
		saving = false;

		if (error) {
			formError = error;
			return;
		}
		closeForm();
	}

	// --- Delete confirmation ---
	let deletingUser = $state<UserResponse | null>(null);
	let deleting = $state(false);
	let deleteError = $state<string | null>(null);

	function askDelete(user: UserResponse): void {
		deletingUser = user;
		deleteError = null;
	}

	function cancelDelete(): void {
		deletingUser = null;
	}

	async function confirmDelete(): Promise<void> {
		if (!deletingUser || deleting) return;
		deleting = true;
		const error = await store.remove(deletingUser.id);
		deleting = false;
		if (error) {
			// Domain restriction errors (e.g. technician linked to field trips)
			// are surfaced to the admin instead of silently failing.
			deleteError = error;
			return;
		}
		deletingUser = null;
	}

	function fullName(user: UserResponse): string {
		return `${user.first_name} ${user.last_name}`.trim();
	}

	function formatDate(value?: string | null): string {
		if (!value) return '—';
		return new Date(value).toLocaleString();
	}

	function search(event: Event): void {
		void store.search((event.currentTarget as HTMLInputElement).value);
	}
</script>

<div class="p-4">
	<div class="d-flex align-items-center justify-content-between mb-3">
		<h1 class="h3 mb-0">Users</h1>
		<button class="btn btn-primary" onclick={openCreate}>Create User</button>
	</div>

	{#if store.error}
		<div class="alert alert-danger" role="alert">{store.error}</div>
	{/if}

	<div class="card shadow-sm">
		<div class="card-body">
			<div class="d-flex gap-3 mb-3">
				<input
					class="form-control"
					type="search"
					placeholder="Search by username or name…"
					value={store.searchTerm}
					oninput={search}
					aria-label="Search users"
				/>
				<select
					class="form-select"
					style="max-width: 14rem;"
					value={store.roleFilter}
					onchange={(event) => void store.filterByRole(event.currentTarget.value as '' | RoleName)}
					aria-label="Filter by role"
				>
					<option value="">All roles</option>
					{#each ROLES as role (role)}
						<option value={role}>{role}</option>
					{/each}
				</select>
			</div>

			<div class="table-responsive">
				<table class="table table-hover align-middle mb-0">
					<thead class="table-light">
						<tr>
							<th scope="col">Username</th>
							<th scope="col">Full name</th>
							<th scope="col">Role</th>
							<th scope="col">Created</th>
							<th scope="col">Last login</th>
							<th scope="col" class="text-end">Actions</th>
						</tr>
					</thead>
					<tbody>
						{#if store.loading}
							<tr><td colspan="6" class="text-center text-waterman-muted py-4">Loading…</td></tr>
						{:else if store.users.length === 0}
							<tr><td colspan="6" class="text-center text-waterman-muted py-4">No users found.</td></tr>
						{:else}
							{#each store.users as user (user.id)}
								<tr>
									<td class="fw-semibold">{user.username}</td>
									<td>{fullName(user)}</td>
									<td><span class="badge text-bg-light border">{user.role_name}</span></td>
									<td>{formatDate(user.creation_date)}</td>
									<td>{formatDate(user.last_login_date)}</td>
									<td class="text-end">
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => openEdit(user)}>
											Edit
										</button>
										<button class="btn btn-sm btn-outline-danger" onclick={() => askDelete(user)}>
											Delete
										</button>
									</td>
								</tr>
							{/each}
						{/if}
					</tbody>
				</table>
			</div>

			<nav class="d-flex align-items-center justify-content-between mt-3" aria-label="Users pagination">
				<span class="text-waterman-muted small">
					{store.totalCount} user(s) — page {store.pageNumber} of {store.pageCount}
				</span>
				<div class="btn-group">
					<button
						class="btn btn-sm btn-outline-secondary"
						disabled={store.pageNumber <= 1 || store.loading}
						onclick={() => void store.goToPage(store.pageNumber - 1)}
					>
						Previous
					</button>
					<button
						class="btn btn-sm btn-outline-secondary"
						disabled={store.pageNumber >= store.pageCount || store.loading}
						onclick={() => void store.goToPage(store.pageNumber + 1)}
					>
						Next
					</button>
				</div>
			</nav>
		</div>
	</div>
</div>

{#if showForm}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-dialog-centered">
			<div class="modal-content">
				<form onsubmit={save} novalidate>
					<div class="modal-header">
						<h5 class="modal-title">{editingUser ? `Edit ${editingUser.username}` : 'Create User'}</h5>
						<button type="button" class="btn-close" aria-label="Close" onclick={closeForm}></button>
					</div>
					<div class="modal-body">
						{#if formError}
							<div class="alert alert-danger py-2" role="alert">{formError}</div>
						{/if}

						<div class="mb-3">
							<label class="form-label" for="user-username">Username</label>
							<input id="user-username" class="form-control" type="text" bind:value={formUsername} disabled={!!editingUser} required />
						</div>
						<div class="row">
							<div class="col mb-3">
								<label class="form-label" for="user-first-name">First name</label>
								<input id="user-first-name" class="form-control" type="text" bind:value={formFirstName} required />
							</div>
							<div class="col mb-3">
								<label class="form-label" for="user-last-name">Last name</label>
								<input id="user-last-name" class="form-control" type="text" bind:value={formLastName} required />
							</div>
						</div>

						{#if editingUser}
							<p class="text-waterman-muted small mb-0">
								Only first and last name can be edited after creation.
							</p>
						{:else}
							<div class="mb-3">
								<label class="form-label" for="user-password">Password</label>
								<input id="user-password" class="form-control" type="password" autocomplete="new-password" bind:value={formPassword} required />
							</div>
							<div class="mb-0">
								<label class="form-label" for="user-role">Role</label>
								<select id="user-role" class="form-select" bind:value={formRole}>
									{#each ROLES as role (role)}
										<option value={role}>{role}</option>
									{/each}
								</select>
							</div>
						{/if}
					</div>
					<div class="modal-footer">
						<button type="button" class="btn btn-outline-secondary" onclick={closeForm}>Cancel</button>
						<button type="submit" class="btn btn-primary" disabled={saving}>
							{saving ? 'Saving…' : 'Save'}
						</button>
					</div>
				</form>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}

{#if deletingUser}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-dialog-centered modal-sm">
			<div class="modal-content">
				<div class="modal-header">
					<h5 class="modal-title">Delete user</h5>
					<button type="button" class="btn-close" aria-label="Close" onclick={cancelDelete}></button>
				</div>
				<div class="modal-body">
					{#if deleteError}
						<div class="alert alert-danger py-2 mb-2" role="alert">{deleteError}</div>
					{/if}
					<p class="mb-0">
						Delete <strong>{deletingUser.username}</strong>? This action cannot be undone.
					</p>
				</div>
				<div class="modal-footer">
					<button type="button" class="btn btn-outline-secondary" onclick={cancelDelete}>Cancel</button>
					<button type="button" class="btn btn-danger" disabled={deleting} onclick={() => void confirmDelete()}>
						{deleting ? 'Deleting…' : 'Delete'}
					</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}
