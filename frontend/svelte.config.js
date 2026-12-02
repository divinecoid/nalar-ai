import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

export default {
	preprocess: vitePreprocess(),
	kit: {
		// Landing (/) is prerendered; every other route is a client-rendered SPA served via the 200.html fallback.
		adapter: adapter({ fallback: '200.html' })
	}
};
