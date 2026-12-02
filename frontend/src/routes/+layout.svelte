<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { getUser, logout } from '$lib/api';

	let { children } = $props();
	// Re-read on every navigation so the header reflects login/logout.
	let user = $derived((page.url, getUser()));

	function out() {
		logout();
		goto('/login');
	}
</script>

{#if page.url.pathname !== '/'}
<nav>
	<a href={user ? '/app' : '/'} class="brand">NALAR <span>AI</span></a>
	<div>
		{#if user}
			<a href="/history">Riwayat</a>
			<a href="/usage">Pemakaian</a>
			<a href="/settings">Settings</a>
			<button onclick={out}>Keluar ({user.email})</button>
		{/if}
	</div>
</nav>
{/if}
{@render children()}

<style>
	nav { display: flex; justify-content: space-between; align-items: center; max-width: 960px; margin: 0 auto; padding: 16px 20px 0; }
	.brand { font-weight: 700; font-size: 1.2rem; color: var(--navy); text-decoration: none; }
	.brand span { background: var(--gradient); -webkit-background-clip: text; background-clip: text; color: transparent; }
	nav a { color: var(--blue); margin-right: 16px; text-decoration: none; }
	nav button { background: none; border: 0; color: var(--navy); opacity: 0.7; }
</style>
