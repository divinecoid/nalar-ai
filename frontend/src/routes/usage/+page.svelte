<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, getToken, getUsage, type UsageReport } from '$lib/api';
	import { USD_IDR_ASSUMPTION, idr } from '$lib/site';

	let days = $state(30);
	let report = $state<UsageReport | null>(null);
	let error = $state('');
	let loading = $state(true);

	async function load() {
		loading = true;
		error = '';
		try {
			report = await getUsage(days);
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) goto('/login');
			else error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		if (!getToken()) return goto('/login');
		load();
	});

	const usd = (n: number) => '$' + n.toFixed(n < 1 ? 4 : 2);
	const rp = (n: number) => idr(n * USD_IDR_ASSUMPTION);
	const num = (n: number) => n.toLocaleString('id-ID');
	const day = (d: string) => new Date(d).toLocaleDateString('id-ID', { dateStyle: 'medium' });
	let t = $derived(report?.summary.totals);
</script>

<main>
	<div class="head">
		<h1>Pemakaian</h1>
		<label>
			Periode
			<select bind:value={days} onchange={load}>
				<option value={7}>7 hari</option>
				<option value={30}>30 hari</option>
				<option value={90}>90 hari</option>
			</select>
		</label>
	</div>

	{#if error}<p class="err">{error}</p>{/if}
	{#if loading && !report}<p class="muted">Memuat…</p>{/if}

	{#if report && t}
		<p class="muted">
			Cakupan: {report.scope === 'organization' ? 'seluruh organisasi' : 'akun Anda saja'} · {report.summary.days} hari terakhir
		</p>

		<section class="stats">
			<div class="card"><span>Improve</span><b>{num(t.improves)}</b>{#if t.failed_improves}<small>{t.failed_improves} gagal (token tetap terpakai)</small>{/if}</div>
			<div class="card"><span>Token masuk / keluar</span><b>{num(t.input_tokens)} / {num(t.output_tokens)}</b><small>{num(t.calls)} panggilan LLM</small></div>
			<div class="card"><span>Biaya API</span><b>{usd(t.cost_usd)}</b><small>≈ {rp(t.cost_usd)}</small></div>
			<div class="card"><span>Rata-rata per improve</span><b>{usd(report.avg_cost_per_improve_usd)}</b><small>≈ {rp(report.avg_cost_per_improve_usd)}</small></div>
		</section>

		{#if t.unpriced_calls}
			<p class="warn">{t.unpriced_calls} panggilan memakai model tanpa harga di tabel; biaya di atas adalah batas bawah.</p>
		{/if}

		<section class="card">
			<h2>Per model</h2>
			{#if report.summary.by_model.length === 0}<p class="muted">Belum ada pemakaian.</p>{:else}
				<table>
					<thead><tr><th>Model</th><th>Panggilan</th><th>Token masuk</th><th>Token keluar</th><th>Biaya</th></tr></thead>
					<tbody>
						{#each report.summary.by_model as m (m.model)}
							<tr><td>{m.model}</td><td>{num(m.calls)}</td><td>{num(m.input_tokens)}</td><td>{num(m.output_tokens)}</td><td>{usd(m.cost_usd)}</td></tr>
						{/each}
					</tbody>
				</table>
			{/if}
		</section>

		<section class="card">
			<h2>Per hari</h2>
			{#if report.summary.by_day.length === 0}<p class="muted">Belum ada pemakaian.</p>{:else}
				<table>
					<thead><tr><th>Tanggal</th><th>Improve</th><th>Biaya</th></tr></thead>
					<tbody>
						{#each report.summary.by_day as d (d.day)}
							<tr><td>{day(d.day)}</td><td>{num(d.improves)}</td><td>{usd(d.cost_usd)}</td></tr>
						{/each}
					</tbody>
				</table>
			{/if}
		</section>

		<p class="muted">
			Biaya dihitung dari token yang dilaporkan penyedia AI dan tabel harga versi {report.price_version}. Kurs {idr(USD_IDR_ASSUMPTION)}/USD adalah asumsi;
			tagihan resmi ada di akun penyedia AI Anda.
		</p>
	{/if}
</main>

<style>
	main { max-width: 960px; margin: 0 auto; padding: 32px 20px; display: grid; gap: 16px; }
	.head { display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap; }
	h1 { margin: 0; }
	h2 { margin: 0 0 10px; font-size: 1.05rem; }
	label { font-size: 0.9rem; display: flex; gap: 8px; align-items: center; }
	select { border: 1px solid var(--border); border-radius: 10px; padding: 6px 10px; font: inherit; background: #fff; }
	.card { background: var(--white); border: 1px solid var(--border); border-radius: 16px; padding: 18px; }
	.stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; }
	.stats .card { display: grid; gap: 4px; }
	.stats span { font-size: 0.78rem; text-transform: uppercase; letter-spacing: 0.05em; opacity: 0.6; }
	.stats b { font-size: 1.3rem; font-variant-numeric: tabular-nums; }
	small { opacity: 0.65; }
	table { width: 100%; border-collapse: collapse; font-size: 0.9rem; font-variant-numeric: tabular-nums; }
	th, td { text-align: left; padding: 8px 6px; border-bottom: 1px solid var(--border); }
	th { font-size: 0.75rem; text-transform: uppercase; letter-spacing: 0.05em; opacity: 0.6; }
	.muted { opacity: 0.65; font-size: 0.85rem; margin: 0; }
	.warn { color: #8a5500; background: #fff1d6; border-radius: 10px; padding: 8px 12px; margin: 0; }
	.err { color: #c0262d; }
	@media (max-width: 760px) { .stats { grid-template-columns: 1fr 1fr; } }
</style>
