<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { login, register } from '$lib/api';

	let mode = $derived(page.url.searchParams.get('mode') === 'register' ? 'register' : 'login');
	let email = $state('');
	let password = $state('');
	let name = $state('');
	let error = $state('');
	let busy = $state(false);

	async function submit(e: Event) {
		e.preventDefault();
		busy = true;
		error = '';
		try {
			if (mode === 'login') await login(email, password);
			else await register(email, password, name);
			goto('/app');
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}

</script>

<main>
	<form class="card" onsubmit={submit}>
		<h1>{mode === 'login' ? 'Masuk' : 'Buat akun'}</h1>
		{#if mode === 'register'}
			<label>Nama<input bind:value={name} autocomplete="name" /></label>
		{/if}
		<label>Email<input type="email" bind:value={email} required autocomplete="email" /></label>
		<label>
			Password
			<input type="password" bind:value={password} required minlength={mode === 'register' ? 8 : undefined} autocomplete={mode === 'login' ? 'current-password' : 'new-password'} />
		</label>
		{#if error}<p class="err">{error}</p>{/if}
		<button disabled={busy}>{busy ? 'Memproses…' : mode === 'login' ? 'Masuk' : 'Daftar'}</button>
		<p class="sw">
			{mode === 'login' ? 'Belum punya akun?' : 'Sudah punya akun?'}
			<a href={mode === 'login' ? '/login?mode=register' : '/login'} onclick={() => (error = '')}>{mode === 'login' ? 'Daftar' : 'Masuk'}</a>
		</p>
	</form>
</main>

<style>
	main { max-width: 420px; margin: 0 auto; padding: 48px 20px; }
	.card { background: var(--white); border: 1px solid var(--border); border-radius: 16px; padding: 24px; display: grid; gap: 14px; }
	h1 { margin: 0; font-size: 1.4rem; }
	label { display: grid; gap: 6px; font-weight: 600; font-size: 0.9rem; }
	input { border: 1px solid var(--border); border-radius: 10px; padding: 10px; font: inherit; }
	button { border: 0; border-radius: 12px; padding: 10px 18px; color: #fff; background: var(--gradient); }
	button:disabled { opacity: 0.5; }
	.err { color: #c0262d; margin: 0; }
	.sw { margin: 0; font-size: 0.9rem; }
	a { color: var(--blue); }
</style>
