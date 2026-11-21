<script lang="ts">
	import { goto } from '$app/navigation';
	import { homePathForRole, login } from '#lib/services/auth.svelte';
	import { session } from '#lib/services/session.svelte';
	import { getErrorMessage } from '#lib/utils/wrappers/base_result';

	let username = $state('');
	let password = $state('');
	let submitting = $state(false);
	let error = $state<string | null>(null);

	async function handleSubmit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting) return;

		submitting = true;
		error = null;
		try {
			await login(username, password);
			await goto(homePathForRole(session.role));
		} catch (err) {
			// El campo de usuario no se limpia al fallar; solo se muestra el error.
			error = getErrorMessage(err);
		} finally {
			submitting = false;
		}
	}
</script>

<div class="d-flex align-items-center justify-content-center vh-100">
	<div class="card shadow-sm" style="width: 24rem;">
		<div class="card-body p-4">
			<h1 class="h4 card-title mb-1 text-center">Waterman BOLIVIA</h1>
			<p class="text-waterman-muted text-center mb-4">Inicia sesión para continuar</p>

			{#if error}
				<div class="alert alert-danger py-2" role="alert">{error}</div>
			{/if}

			<form onsubmit={handleSubmit} novalidate>
				<div class="mb-3">
					<label class="form-label" for="username">Usuario</label>
					<input
						id="username"
						class="form-control"
						type="text"
						autocomplete="username"
						bind:value={username}
						required
					/>
				</div>
				<div class="mb-4">
					<label class="form-label" for="password">Contraseña</label>
					<input
						id="password"
						class="form-control"
						type="password"
						autocomplete="current-password"
						bind:value={password}
						required
					/>
				</div>
				<button class="btn btn-primary w-100" type="submit" disabled={submitting}>
					{submitting ? 'Ingresando…' : 'Iniciar sesión'}
				</button>
			</form>
		</div>
	</div>
</div>
