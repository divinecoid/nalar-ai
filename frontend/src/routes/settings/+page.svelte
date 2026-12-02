<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import {
		ApiError, createMcpToken, deleteProviderKey, getProvider, getToken, getUser, listMcpTokens,
		revokeMcpToken, saveProviderKey, type AIProvider, type McpToken, type ProviderStatus
	} from '$lib/api';

	let tokens = $state<McpToken[]>([]);
	let tokenName = $state('');
	let newToken = $state('');
	let tokenError = $state('');
	// Dev: the API runs on :8080. Production: nginx serves the API and MCP on the same origin.
	const mcpUrl = import.meta.env.DEV ? `${location.protocol}//${location.hostname}:8080/mcp` : `${location.origin}/mcp`;
	const fmt = (d: string) => new Date(d).toLocaleDateString('id-ID', { dateStyle: 'medium' });

	async function makeToken(e: Event) {
		e.preventDefault();
		tokenError = '';
		try {
			const r = await createMcpToken(tokenName.trim());
			newToken = r.token; // shown once; never retrievable again
			tokenName = '';
			tokens = (await listMcpTokens()).items;
		} catch (err) {
			tokenError = err instanceof Error ? err.message : String(err);
		}
	}

	async function revoke(id: string) {
		if (!confirm('Cabut token ini? Klien yang memakainya akan berhenti bekerja.')) return;
		try {
			await revokeMcpToken(id);
			tokens = (await listMcpTokens()).items;
		} catch (err) {
			tokenError = err instanceof Error ? err.message : String(err);
		}
	}

	let status = $state<ProviderStatus | null>(null);
	let apiKey = $state('');
	let provider = $state<AIProvider>('anthropic');
	const names = { anthropic: 'Anthropic', openai: 'OpenAI' };
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	const role = getUser()?.role;
	const canManage = role === 'owner' || role === 'admin';

	onMount(async () => {
		if (!getToken()) return goto('/login');
		try {
			status = await getProvider();
			provider = status.provider ?? provider;
			tokens = (await listMcpTokens()).items;
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) goto('/login');
			else error = e instanceof Error ? e.message : String(e);
		}
	});

	async function save(e: Event) {
		e.preventDefault();
		busy = true;
		error = notice = '';
		try {
			status = await saveProviderKey(apiKey.trim(), provider);
			apiKey = ''; // drop the key from memory/DOM right after sending
			notice = 'API key diverifikasi dan disimpan terenkripsi.';
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}

	async function remove() {
		if (!status?.provider || !confirm(`Hapus API key ${names[status.provider]}?`)) return;
		busy = true;
		error = notice = '';
		try {
			status = await deleteProviderKey(status.provider);
			provider = status.provider ?? provider;
			notice = 'API key dihapus.';
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}
</script>

<main>
	<h1>Settings</h1>
	<section class="card">
		<h2>API key penyedia AI</h2>
		<p class="muted">
			Pilih Anthropic atau OpenAI. Key yang terakhir disimpan menjadi aktif untuk organisasi Anda. Jika dihapus, key lain yang tersimpan akan aktif. Biaya ditagihkan oleh penyedia yang digunakan.
			Key diverifikasi, disimpan terenkripsi, dan tidak pernah ditampilkan kembali.
		</p>
		{#if status}
			<p>
				Status:
				{#if status.configured}<b class="ok">{status.provider ? names[status.provider] : ''} aktif ({status.model}, {status.hint})</b>{:else}<b class="warn">Belum diatur</b>{/if}
			</p>
		{/if}
		{#if canManage}
			<form class="provider-form" onsubmit={save}>
				<label for="provider">Penyedia AI</label>
				<select id="provider" bind:value={provider} disabled={busy} onchange={() => (apiKey = '')}>
					<option value="anthropic">Anthropic</option>
					<option value="openai">OpenAI</option>
				</select>
				<label for="provider-key">API key</label>
				<input id="provider-key" type="password" bind:value={apiKey} placeholder={provider === 'openai' ? 'sk-…' : 'sk-ant-…'} autocomplete="off" spellcheck="false" required disabled={busy} />
				<button disabled={busy || !apiKey.trim()}>{busy ? 'Memverifikasi…' : 'Simpan dan aktifkan key'}</button>
				{#if status?.configured}<button type="button" class="ghost" onclick={remove} disabled={busy}>Hapus key aktif</button>{/if}
			</form>
		{:else}
			<p class="muted">Hanya owner/admin organisasi yang dapat mengubah API key.</p>
		{/if}
		{#if error}<p class="err">{error}</p>{/if}
		{#if notice}<p class="ok">{notice}</p>{/if}
	</section>

	<section class="card">
		<h2>Akses MCP (Claude Code / Desktop)</h2>
		<p class="muted">
			Token pribadi agar Claude bisa memanggil NALAR (improve prompt, daftar dan ambil Skill). Berlaku 90 hari, dapat dicabut kapan saja.
			Perlakukan seperti password.
		</p>
		<form onsubmit={makeToken}>
			<input bind:value={tokenName} placeholder="Nama token, mis. laptop kantor" maxlength="60" required />
			<button disabled={!tokenName.trim()}>Buat token</button>
		</form>
		{#if newToken}
			<div class="reveal">
				<p><b>Salin sekarang. Token ini tidak akan ditampilkan lagi.</b></p>
				<code>{newToken}</code>
				<button class="ghost" type="button" onclick={() => navigator.clipboard.writeText(newToken)}>Copy token</button>
				<p class="muted">Pasang di Claude Code:</p>
				<code>claude mcp add --transport http nalar {mcpUrl} --header "Authorization: Bearer {newToken}"</code>
				<button class="ghost" type="button" onclick={() => (newToken = '')}>Selesai, sembunyikan</button>
			</div>
		{/if}
		{#if tokenError}<p class="err">{tokenError}</p>{/if}
		<ul>
			{#each tokens as t (t.id)}
				<li>
					<b>{t.name}</b> <span class="muted">{t.hint} · berlaku s/d {fmt(t.expires_at)} · {t.last_used_at ? 'terakhir dipakai ' + fmt(t.last_used_at) : 'belum dipakai'}</span>
					<button class="ghost" type="button" onclick={() => revoke(t.id)}>Cabut</button>
				</li>
			{/each}
		</ul>
	</section>
</main>

<style>
	main { max-width: 720px; margin: 0 auto; padding: 32px 20px; }
	.card { background: var(--white); border: 1px solid var(--border); border-radius: 16px; padding: 20px; }
	h1 { margin: 0 0 16px; }
	h2 { margin: 0 0 8px; font-size: 1.1rem; }
	form { display: flex; gap: 8px; flex-wrap: wrap; margin-top: 12px; }
	.provider-form { display: grid; }
	.provider-form input { min-width: 0; }
	select { border: 1px solid var(--border); border-radius: 10px; padding: 10px; font: inherit; }
	input { flex: 1; min-width: 240px; border: 1px solid var(--border); border-radius: 10px; padding: 10px; font: inherit; }
	button { border: 0; border-radius: 12px; padding: 10px 18px; color: #fff; background: var(--gradient); }
	button:disabled { opacity: 0.5; }
	button.ghost { background: transparent; color: #c0262d; border: 1px solid #c0262d; }
	main { display: grid; gap: 16px; }
	ul { list-style: none; padding: 0; margin: 12px 0 0; display: grid; gap: 8px; }
	li { display: flex; gap: 10px; align-items: baseline; flex-wrap: wrap; }
	li button { margin-left: auto; padding: 4px 12px; }
	code { display: block; background: var(--bg); border-radius: 8px; padding: 10px; word-break: break-all; font-size: 0.8rem; margin: 6px 0; }
	.reveal { border: 1px solid var(--violet); border-radius: 12px; padding: 12px; margin-top: 12px; }
	.muted { opacity: 0.7; font-size: 0.9rem; }
	.ok { color: #1a7f4b; }
	.warn { color: #b26a00; }
	.err { color: #c0262d; }
</style>
