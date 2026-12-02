<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { ApiError, deletePrompt, getPrompt, getToken, saveSkill, type PromptDetail } from '$lib/api';

	let d = $state<PromptDetail | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let name = $state('');
	let description = $state('');

	onMount(async () => {
		if (!getToken()) return goto('/login');
		try {
			d = await getPrompt(page.params.id!);
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) goto('/login');
			else error = e instanceof Error ? e.message : String(e);
		}
	});

	async function toSkill(e: Event) {
		e.preventDefault();
		busy = true;
		error = notice = '';
		try {
			const r = await saveSkill(name.trim(), description.trim(), d!.id);
			notice = `Skill "${r.name}" tersimpan sebagai v${r.version}.`;
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}

	async function remove() {
		if (!confirm('Hapus riwayat ini? Skill yang sudah dibuat dari prompt ini tidak ikut terhapus.')) return;
		try {
			await deletePrompt(d!.id);
			goto('/history');
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		}
	}
</script>

<main>
	<p><a href="/history">← Riwayat</a></p>
	{#if error}<p class="err">{error}</p>{/if}
	{#if d}
		<section class="grid">
			<div class="card">
				<h2>Sebelum <b>{d.before?.total ?? '–'}/100</b></h2>
				<pre>{d.original}</pre>
			</div>
			<div class="card">
				<h2>Sesudah <b>{d.after.total}/100</b> · {d.after.label}</h2>
				<pre>{d.improved}</pre>
				<button class="ghost" onclick={() => navigator.clipboard.writeText(d!.improved)}>Copy</button>
			</div>
		</section>
		<p class="muted">{d.provider} · refinement {d.iterations}x · {d.created_by}</p>

		<section class="card">
			<h2>Simpan sebagai Skill</h2>
			<form onsubmit={toSkill}>
				<input bind:value={name} placeholder="nama-skill (huruf kecil, angka, tanda -)" pattern="[a-z0-9]+(-[a-z0-9]+)*" maxlength="64" required />
				<input bind:value={description} placeholder="Deskripsi: kapan Skill ini dipakai" required />
				<button disabled={busy}>{busy ? 'Menyimpan…' : 'Simpan Skill'}</button>
			</form>
			<p class="muted">Nama yang sudah ada akan membuat versi baru.</p>
			{#if notice}<p class="ok">{notice} <a href="/history">Lihat di Riwayat</a></p>{/if}
		</section>

		<button class="danger" onclick={remove}>Hapus riwayat</button>
	{/if}
</main>

<style>
	main { max-width: 960px; margin: 0 auto; padding: 32px 20px; display: grid; gap: 16px; }
	.card { background: var(--white); border: 1px solid var(--border); border-radius: 16px; padding: 20px; }
	.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
	h2 { font-size: 1rem; margin: 0 0 8px; }
	pre { white-space: pre-wrap; word-break: break-word; font-size: 0.85rem; margin: 0; }
	form { display: grid; gap: 8px; }
	input { border: 1px solid var(--border); border-radius: 10px; padding: 10px; font: inherit; }
	button { border: 0; border-radius: 12px; padding: 10px 18px; color: #fff; background: var(--gradient); width: fit-content; }
	button.ghost { background: transparent; color: var(--blue); border: 1px solid var(--blue); margin-top: 10px; }
	button.danger { background: transparent; color: #c0262d; border: 1px solid #c0262d; }
	.muted { opacity: 0.65; font-size: 0.85rem; margin: 0; }
	.ok { color: #1a7f4b; }
	.err { color: #c0262d; }
	a { color: var(--blue); }
	@media (max-width: 720px) { .grid { grid-template-columns: 1fr; } }
</style>
