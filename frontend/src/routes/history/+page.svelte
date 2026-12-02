<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, downloadSkill, getToken, listPrompts, listSkills, type PromptSummary, type SkillSummary } from '$lib/api';

	let prompts = $state<PromptSummary[]>([]);
	let skills = $state<SkillSummary[]>([]);
	let hasMore = $state(false);
	let loading = $state(true);
	let error = $state('');
	const PAGE = 20;

	onMount(async () => {
		if (!getToken()) return goto('/login');
		try {
			const [p, s] = await Promise.all([listPrompts(0), listSkills()]);
			prompts = p.items;
			hasMore = p.items.length === PAGE;
			skills = s.items;
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) goto('/login');
			else error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	});

	async function more() {
		const p = await listPrompts(prompts.length);
		prompts = [...prompts, ...p.items];
		hasMore = p.items.length === PAGE;
	}

	async function dl(s: SkillSummary) {
		try {
			await downloadSkill(s.id, s.name);
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	}

	const fmt = (d: string) => new Date(d).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
</script>

<main>
	<h1>Riwayat</h1>
	{#if error}<p class="err">{error}</p>{/if}

	<section class="card">
		<h2>Prompt</h2>
		{#if loading}<p class="muted">Memuat…</p>
		{:else if prompts.length === 0}<p class="muted">Belum ada riwayat. <a href="/app">Coba improve prompt pertama Anda.</a></p>
		{:else}
			<ul>
				{#each prompts as p (p.id)}
					<li>
						<a href={`/history/${p.id}`}>{p.title}</a>
						<span class="score">{p.before_total ?? '–'} → <b>{p.after_total}</b></span>
						<span class="muted">{fmt(p.created_at)} · {p.created_by}</span>
					</li>
				{/each}
			</ul>
			{#if hasMore}<button class="ghost" onclick={more}>Muat lebih banyak</button>{/if}
		{/if}
	</section>

	<section class="card">
		<h2>Skill</h2>
		{#if !loading && skills.length === 0}<p class="muted">Belum ada Skill. Buka salah satu riwayat prompt lalu simpan sebagai Skill.</p>{/if}
		<ul>
			{#each skills as s (s.id)}
				<li>
					<b>{s.name}</b> <span class="tag">v{s.latest_version}</span>
					{#if s.contains_scripts}<span class="tag warn">berisi scripts</span>{/if}
					<span class="muted">{s.description}</span>
					<button class="ghost" onclick={() => dl(s)}>Unduh ZIP</button>
				</li>
			{/each}
		</ul>
	</section>
</main>

<style>
	main { max-width: 960px; margin: 0 auto; padding: 32px 20px; display: grid; gap: 16px; }
	h1 { margin: 0; }
	h2 { margin: 0 0 8px; font-size: 1.1rem; }
	.card { background: var(--white); border: 1px solid var(--border); border-radius: 16px; padding: 20px; }
	ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 10px; }
	li { display: flex; flex-wrap: wrap; gap: 4px 12px; align-items: baseline; border-bottom: 1px solid var(--border); padding-bottom: 10px; }
	li a { color: var(--blue); font-weight: 600; }
	.score { font-variant-numeric: tabular-nums; }
	.muted { opacity: 0.65; font-size: 0.85rem; }
	.tag { background: var(--bg); border-radius: 8px; padding: 2px 8px; font-size: 0.8rem; }
	.tag.warn { background: #fff1d6; color: #8a5500; }
	button.ghost { background: transparent; color: var(--blue); border: 1px solid var(--blue); border-radius: 10px; padding: 4px 12px; margin-left: auto; }
	.err { color: #c0262d; }
</style>
