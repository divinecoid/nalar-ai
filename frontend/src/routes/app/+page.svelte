<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import PromptComparison from '$lib/PromptComparison.svelte';
	import { reviewSensitiveText, textMetrics } from '$lib/prompt-review';
	import { ApiError, getToken, improve, type ImproveResult } from '$lib/api';

	let prompt = $state('Buatkan laporan penjualan dari Excel.');
	let result = $state<ImproveResult | null>(null);
	let loading = $state(false);
	let error = $state('');
	let needsKey = $state(false);
	let review = $derived(reviewSensitiveText(prompt));
	let metrics = $derived(textMetrics(prompt));
	const format = new Intl.NumberFormat('id-ID');

	onMount(() => {
		if (!getToken()) goto('/login');
	});

	async function run(allowSensitive = false) {
		if (loading || !prompt.trim() || (!allowSensitive && review.findings.length)) return;
		loading = true;
		error = '';
		needsKey = false;
		try {
			result = await improve(prompt);
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) return goto('/login');
			needsKey = e instanceof ApiError && (e.code === 'api_key_missing' || e.code === 'api_key_rejected');
			error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	function editResult() {
		if (!result) return;
		prompt = result.improved;
		document.getElementById('p')?.focus();
	}
</script>

<main>
	<header>
		<h1>NALAR <span>AI</span></h1>
		<p>Better Instructions. Better Intelligence.</p>
	</header>

	<section class="card">
		<label for="p">Tulis instruksi Anda</label>
		<textarea id="p" rows="6" bind:value={prompt} aria-describedby="prompt-metrics"></textarea>
		<p class="meta" id="prompt-metrics">{format.format(metrics.words)} kata · {format.format(metrics.characters)} karakter</p>
		{#if review.findings.length}
			<div class="sensitive">
				<strong>Periksa data sensitif sebelum mengirim prompt</strong>
				<ul>
					{#each review.findings as finding}
						<li>{finding.label} ({finding.count})</li>
					{/each}
				</ul>
				<p>Pemeriksaan pola berjalan di browser. Saat diproses, isi prompt dikirim ke penyedia AI dan dapat tersimpan di riwayat.</p>
				<button type="button" class="ghost" disabled={loading} onclick={() => (prompt = review.masked)}>Samarkan temuan</button>
				<button type="button" class="ghost" disabled={loading} onclick={() => run(true)}>{loading ? 'Memproses…' : 'Tetap kirim'}</button>
			</div>
		{:else}
			<button type="button" onclick={() => run()} disabled={loading || !prompt.trim()}>
				{loading ? 'Memproses…' : 'Perbaiki prompt'}
			</button>
		{/if}
		{#if error}<p class="err">{error} {#if needsKey}<a href="/settings">Buka Settings</a>{/if}</p>{/if}
	</section>

	{#if result}
		<div class="results">
			<PromptComparison original={result.original} improved={result.improved} before={result.before} after={result.after} />
			<button type="button" class="ghost" disabled={loading} onclick={editResult}>Edit hasil sebagai prompt baru</button>
		</div>

		{#if result.analysis && (result.analysis.ambiguities?.length || result.after.suggestions?.length)}
			<section class="card notes">
				{#if result.analysis.ambiguities?.length}
					<h2>Ambiguitas terdeteksi</h2>
					<ul>{#each result.analysis.ambiguities as a}<li>{a}</li>{/each}</ul>
				{/if}
				{#if result.after.suggestions?.length}
					<h2>Saran evaluator</h2>
					<ul>{#each result.after.suggestions as s}<li>{s}</li>{/each}</ul>
				{/if}
			</section>
		{/if}
		{#if result.id}<p class="meta">Tersimpan di <a href={`/history/${result.id}`}>riwayat</a>, bisa dijadikan Skill dari sana.</p>{/if}
		<p class="meta">Provider: {result.provider} · refinement: {result.iterations}x{#if result.usage && result.usage.calls} · {result.usage.input_tokens.toLocaleString("id-ID")} token masuk, {result.usage.output_tokens.toLocaleString("id-ID")} keluar{#if result.usage.cost_usd !== null} (≈ ${result.usage.cost_usd.toFixed(4)}){/if}{/if} · skor adalah estimasi evaluator, bukan jaminan kualitas output AI.</p>
	{/if}
</main>

<style>
	main { max-width: 960px; margin: 0 auto; padding: 48px 20px; }
	header h1 { margin: 0; font-size: 2rem; }
	header h1 span { background: var(--gradient); -webkit-background-clip: text; background-clip: text; color: transparent; }
	header p { margin: 4px 0 28px; opacity: 0.7; }
	.card { background: var(--white); border: 1px solid var(--border); border-radius: 16px; padding: 20px; }
	label { font-weight: 600; display: block; margin-bottom: 8px; }
	textarea { width: 100%; border: 1px solid var(--border); border-radius: 12px; padding: 12px; font: inherit; resize: vertical; }
	button { margin-top: 12px; border: 0; border-radius: 12px; padding: 10px 18px; color: #fff; background: var(--gradient); }
	button:disabled { opacity: 0.5; cursor: not-allowed; }
	button.ghost { background: transparent; color: var(--blue); border: 1px solid var(--blue); }
	.results { margin-top: 20px; }
	.sensitive { background: #fffbeb; color: #78350f; border: 1px solid #fcd34d; padding: 14px; border-radius: 12px; }
	.sensitive ul { margin: 8px 0; padding-left: 20px; }
	.sensitive p { margin: 8px 0 0; font-size: 0.9rem; }
	.sensitive button { margin-right: 8px; }
	h2 { font-size: 1rem; margin: 0 0 8px; }
	.err { color: #c0262d; }
	.notes { margin-top: 16px; }
	.notes ul { margin: 0 0 8px; padding-left: 20px; }
	.meta { font-size: 0.8rem; opacity: 0.65; }
</style>
