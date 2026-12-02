<script lang="ts">
	import type { Evaluation } from './api';
	import { textMetrics } from './prompt-review';

	let { original, improved, before, after }: {
		original: string;
		improved: string;
		before?: Evaluation | null;
		after: Evaluation;
	} = $props();

	const format = new Intl.NumberFormat('id-ID');
	const signed = new Intl.NumberFormat('id-ID', { signDisplay: 'exceptZero' });
	let initial = $derived(textMetrics(original));
	let revised = $derived(textMetrics(improved));
	let dimensions = $derived(new Map(before?.dimensions?.map((item) => [item.key, item])));
	let copiedPrompt = $state('');
	let copyMessage = $state('');

	async function copy() {
		const value = improved;
		try {
			await navigator.clipboard.writeText(value);
			copyMessage = 'Prompt disalin.';
		} catch {
			copyMessage = 'Penyalinan otomatis gagal. Pilih teks untuk menyalinnya secara manual.';
		}
		copiedPrompt = value;
	}

	function download() {
		const report = [
			'NALAR AI — Perbandingan Prompt',
			`Kata: ${initial.words} → ${revised.words}`,
			`Karakter: ${initial.characters} → ${revised.characters}`,
			`Skor: ${before?.total ?? '—'} → ${after.total}/100`,
			'', 'SEBELUM', original, '', 'SESUDAH', improved
		].join('\n');
		const url = URL.createObjectURL(new Blob([report], { type: 'text/plain;charset=utf-8' }));
		const link = Object.assign(document.createElement('a'), { href: url, download: 'nalar-perbandingan-prompt.txt' });
		link.click();
		setTimeout(() => URL.revokeObjectURL(url), 1000);
	}
</script>

<section class="comparison" aria-label="Perbandingan prompt">
	<div class="cards">
		<div class="panel">
			<h2>Sebelum <span>{before?.total != null ? `${before.total}/100` : '—'}</span></h2>
			<pre>{original}</pre>
		</div>
		<div class="panel">
			<h2>Sesudah <span>{after.total}/100 · {after.label}</span></h2>
			<pre>{improved}</pre>
		</div>
	</div>
	<div class="panel">
		<h2>Perubahan prompt</h2>
		<div class="metrics">
			<span><strong>{format.format(initial.words)} → {format.format(revised.words)}</strong> kata ({signed.format(revised.words - initial.words)})</span>
			<span><strong>{format.format(initial.characters)} → {format.format(revised.characters)}</strong> karakter ({signed.format(revised.characters - initial.characters)})</span>
			{#if before}<span><strong>{signed.format(after.total - before.total)}</strong> poin kualitas</span>{/if}
		</div>
		<div class="actions">
			<button type="button" onclick={copy}>Salin hasil</button>
			<button type="button" onclick={download}>Unduh perbandingan</button>
		</div>
		<p class="status" aria-live="polite">{copiedPrompt === improved ? copyMessage : ''}</p>
		{#if after.dimensions?.length}
			<details>
				<summary>Rincian skor per dimensi</summary>
				<dl>
					{#each after.dimensions as item}
						{@const previous = dimensions.get(item.key)}
						<dt>{item.key.replaceAll('_', ' ')} <strong>{previous ? `${previous.score}/${previous.max} → ` : ''}{item.score}/{item.max}</strong></dt>
						<dd>{item.feedback || '—'}</dd>
					{/each}
				</dl>
			</details>
		{/if}
	</div>
</section>

<style>
	.comparison, .cards { display: grid; gap: 16px; min-width: 0; }
	.cards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
	.panel { background: var(--white); border: 1px solid var(--border); border-radius: 16px; padding: 20px; }
	h2 { font-size: 1rem; margin: 0 0 12px; }
	h2 span { color: var(--blue); margin-left: 4px; }
	pre { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 0.85rem; }
	.metrics, .actions { display: flex; gap: 12px 20px; flex-wrap: wrap; }
	.metrics { font-size: 0.9rem; }
	.actions { margin-top: 16px; }
	button { padding: 8px 12px; border: 1px solid var(--border); border-radius: 8px; color: var(--blue); background: var(--white); }
	.status { font-size: 0.85rem; margin: 8px 0; }
	.status:empty { margin: 0; }
	details { margin-top: 14px; }
	summary { cursor: pointer; }
	dt { text-transform: capitalize; }
	dd { margin: 2px 0 12px; font-size: 0.9rem; overflow-wrap: anywhere; }
	@media (max-width: 720px) { .cards { grid-template-columns: 1fr; } }
</style>
