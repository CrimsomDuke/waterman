<script lang="ts">
	import { onMount } from 'svelte';
	import LoadingRows from '#lib/components/LoadingRows.svelte';
	import Pager from '#lib/components/Pager.svelte';
	import type { RoleName, UserResponse } from '#lib/dtos/users';
	import { ROLES } from '#lib/dtos/users';
	import { toast } from '#lib/services/toast.svelte';
	import { usersStore } from '#lib/services/users.svelte';

	const store = usersStore;

	onMount(() => {
		void store.load();
	});

	// --- Formulario crear/editar ---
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
		toast.success(editingUser ? 'Usuario actualizado.' : 'Usuario creado.');
		closeForm();
	}

	// --- Confirmación de eliminación ---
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
			// Restricciones de dominio (p. ej. técnico asignado a salidas) se muestran aquí.
			deleteError = error;
			return;
		}
		toast.success('Usuario eliminado.');
		deletingUser = null;
	}

	function fullName(user: UserResponse): string {
		return `${user.first_name} ${user.last_name}`.trim();
	}

	function formatDate(value?: string | null): string {
		if (!value) return '—';
		return new Date(value).toLocaleString('es-BO');
	}

	function search(event: Event): void {
		void store.search((event.currentTarget as HTMLInputElement).value);
	}
</script>

<div class="p-4">
	<div class="d-flex align-items-center justify-content-between mb-3">
		<h1 class="h3 mb-0">Usuarios</h1>
		<button class="btn btn-primary" onclick={openCreate}>Crear usuario</button>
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
					placeholder="Buscar por usuario o nombre…"
					value={store.searchTerm}
					oninput={search}
					aria-label="Buscar usuarios"
				/>
				<select
					class="form-select"
					style="max-width: 14rem;"
					value={store.roleFilter}
					onchange={(event) => void store.filterByRole(event.currentTarget.value as '' | RoleName)}
					aria-label="Filtrar por rol"
				>
					<option value="">Todos los roles</option>
					{#each ROLES as role (role)}
						<option value={role}>{role === 'ADMINISTRATOR' ? 'Administrador' : 'Técnico'}</option>
					{/each}
				</select>
			</div>

			<div class="table-responsive">
				<table class="table table-hover align-middle mb-0">
					<thead class="table-light">
						<tr>
							<th scope="col">Usuario</th>
							<th scope="col">Nombre completo</th>
							<th scope="col">Rol</th>
							<th scope="col">Creación</th>
							<th scope="col">Último acceso</th>
							<th scope="col" class="text-end">Acciones</th>
						</tr>
					</thead>
					<tbody>
						{#if store.loading}
							<LoadingRows cols={6} />
						{:else if store.users.length === 0}
							<tr><td colspan="6" class="text-center text-waterman-muted py-4">No hay usuarios registrados.</td></tr>
						{:else}
							{#each store.users as user (user.id ?? user.username)}
								<tr>
									<td class="fw-semibold">{user.username}</td>
									<td>{fullName(user)}</td>
									<td>
										<span class="badge text-bg-light border">
											{user.role_name === 'ADMINISTRATOR' ? 'Administrador' : 'Técnico'}
										</span>
									</td>
									<td>{formatDate(user.creation_date)}</td>
									<td>{formatDate(user.last_login_date)}</td>
									<td class="text-end">
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => openEdit(user)}>
											Editar
										</button>
										<button class="btn btn-sm btn-outline-danger" onclick={() => askDelete(user)}>
											Eliminar
										</button>
									</td>
								</tr>
							{/each}
						{/if}
					</tbody>
				</table>
			</div>

			<Pager
				page={store.pageNumber}
				pageCount={store.pageCount}
				disabled={store.loading}
				onchange={(page) => void store.goToPage(page)}
			/>
		</div>
	</div>
</div>

{#if showForm}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-dialog-centered">
			<div class="modal-content">
				<form onsubmit={save} novalidate>
					<div class="modal-header">
						<h5 class="modal-title">{editingUser ? `Editar ${editingUser.username}` : 'Crear usuario'}</h5>
						<button type="button" class="btn-close" aria-label="Cerrar" onclick={closeForm}></button>
					</div>
					<div class="modal-body">
						{#if formError}
							<div class="alert alert-danger py-2" role="alert">{formError}</div>
						{/if}

						<div class="mb-3">
							<label class="form-label" for="user-username">Usuario</label>
							<input id="user-username" class="form-control" type="text" bind:value={formUsername} disabled={!!editingUser} required />
						</div>
						<div class="row">
							<div class="col mb-3">
								<label class="form-label" for="user-first-name">Nombre</label>
								<input id="user-first-name" class="form-control" type="text" bind:value={formFirstName} required />
							</div>
							<div class="col mb-3">
								<label class="form-label" for="user-last-name">Apellido</label>
								<input id="user-last-name" class="form-control" type="text" bind:value={formLastName} required />
							</div>
						</div>

						{#if editingUser}
							<p class="text-waterman-muted small mb-0">
								Solo se pueden editar el nombre y el apellido después de la creación.
							</p>
						{:else}
							<div class="mb-3">
								<label class="form-label" for="user-password">Contraseña</label>
								<input id="user-password" class="form-control" type="password" autocomplete="new-password" bind:value={formPassword} required />
							</div>
							<div class="mb-0">
								<label class="form-label" for="user-role">Rol</label>
								<select id="user-role" class="form-select" bind:value={formRole}>
									{#each ROLES as role (role)}
										<option value={role}>{role === 'ADMINISTRATOR' ? 'Administrador' : 'Técnico'}</option>
									{/each}
								</select>
							</div>
						{/if}
					</div>
					<div class="modal-footer">
						<button type="button" class="btn btn-outline-secondary" onclick={closeForm}>Cancelar</button>
						<button type="submit" class="btn btn-primary" disabled={saving}>
							{saving ? 'Guardando…' : 'Guardar'}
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
					<h5 class="modal-title">Eliminar usuario</h5>
					<button type="button" class="btn-close" aria-label="Cerrar" onclick={cancelDelete}></button>
				</div>
				<div class="modal-body">
					{#if deleteError}
						<div class="alert alert-danger py-2 mb-2" role="alert">{deleteError}</div>
					{/if}
					<p class="mb-0">
						¿Eliminar a <strong>{deletingUser.username}</strong>? Esta acción no se puede deshacer.
					</p>
				</div>
				<div class="modal-footer">
					<button type="button" class="btn btn-outline-secondary" onclick={cancelDelete}>Cancelar</button>
					<button type="button" class="btn btn-danger" disabled={deleting} onclick={() => void confirmDelete()}>
						{deleting ? 'Eliminando…' : 'Eliminar'}
					</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}
