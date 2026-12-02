<script lang="ts">
	import { ANTHROPIC_COST_PER_IMPROVE as COST, BUNDLES, MANAGED_CONTACT_URL, PLATFORM_PRICE_PER_USER, idr } from '$lib/site';

	// ---- price calculator (all values are estimates) ----
	let users = $state(5);
	let perUser = $state(100);
	const improves = $derived(users * perUser);
	const seatCost = $derived(users * PLATFORM_PRICE_PER_USER);
	const aLow = $derived(seatCost + improves * COST.low);
	const aHigh = $derived(seatCost + improves * COST.high);
	// Managed: effective per-credit rate follows the bundle tiers (approximation; bundles are sold whole).
	const rate = $derived(improves >= 2000 ? 1000 : improves >= 500 ? 1198 : 1490);
	const bCost = $derived(improves * rate);

	const faqs = [
		{
			q: 'Apakah NALAR resmi dari Anthropic atau bersertifikasi Claude Academy?',
			a: 'Tidak. NALAR adalah produk independen dari DIVINE. Standar kami berbasis praktik prompting yang dipublikasikan Anthropic (kejelasan, konteks, instruksi eksplisit, struktur XML, spesifikasi output). Skor kualitas adalah alat bantu evaluasi, bukan jaminan kualitas output AI.'
		},
		{
			q: 'Bagaimana API key Anthropic saya diamankan?',
			a: 'Key diverifikasi saat Anda memasukkannya, lalu disimpan terenkripsi (AES-256-GCM) dan tidak pernah ditampilkan kembali. Hanya owner atau admin organisasi yang dapat mengubahnya, dan setiap perubahan tercatat di audit log.'
		},
		{
			q: 'Berapa biaya Anthropic di Paket Platform?',
			a: 'Biaya dibayar langsung ke Anthropic dari akun Anda. Estimasi kami sekitar Rp 300–700 per improve untuk prompt pendek, tergantung model dan panjang prompt. Angka ini estimasi dan bisa berubah mengikuti harga Anthropic dan kurs.'
		},
		{
			q: 'Apa itu 1 kredit di Paket Managed?',
			a: '1 kredit = 1 improve dengan pipeline standar (input sampai 2.000 karakter). Input 2.000–8.000 karakter memakai 2 kredit. Putaran refinement otomatis sudah termasuk. Kredit bersifat prabayar, tanpa tagihan susulan.'
		},
		{
			q: 'Apakah bisa dipakai langsung di Claude Code?',
			a: 'Ya. Tersedia server MCP dan CLI `nalar` untuk memasang Skill dari library ke Claude Code. Plugin di marketplace Claude sedang disiapkan.'
		},
		{
			q: 'Apakah Skill dari NALAR aman dijalankan?',
			a: 'Skill adalah instruksi untuk AI. Setiap paket diverifikasi checksum dan strukturnya, dan Skill yang berisi scripts hanya terpasang jika Anda menyetujuinya secara eksplisit. Scripts tidak pernah dijalankan otomatis.'
		}
	];
</script>

<svelte:head>
	<title>NALAR AI — Better Instructions. Better Intelligence.</title>
	<meta name="description" content="NALAR AI mengubah prompt mentah menjadi instruksi AI berstandar enterprise, lalu mengemasnya menjadi Skill yang bisa dipakai ulang di Claude. Platform dari DIVINE." />
	<meta property="og:title" content="NALAR AI — Better Instructions. Better Intelligence." />
	<meta property="og:description" content="Standarkan cara tim Anda berinstruksi ke AI. Prompt jadi jelas, terukur, konsisten, dan bisa dieksekusi." />
	<meta property="og:type" content="website" />
</svelte:head>

{#snippet logo(size: number)}
	<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
		<defs>
			<linearGradient id="lg{size}" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="#2f4bff" />
				<stop offset="1" stop-color="#6a00ff" />
			</linearGradient>
		</defs>
		<g fill="none" stroke="url(#lg{size})" stroke-width="10" stroke-linecap="round" stroke-linejoin="round">
			<path d="M14 50 V16" />
			<path d="M14 16 L42 50" />
		</g>
		<path d="M52 3 Q53.4 11 60 13.5 Q53.4 16 52 24 Q50.6 16 44 13.5 Q50.6 11 52 3Z" fill="#6a00ff" />
	</svg>
{/snippet}

<header class="top">
	<div class="wrap bar">
		<a class="brand" href="/" aria-label="NALAR AI">{@render logo(32)}<span>NALAR <em>AI</em></span></a>
		<nav aria-label="Navigasi utama">
			<a href="#cara-kerja">Cara kerja</a>
			<a href="#fitur">Fitur</a>
			<a href="#harga">Harga</a>
			<a href="#faq">FAQ</a>
		</nav>
		<div class="actions">
			<a class="link" href="/login">Masuk</a>
			<a class="btn sm" href="/login">Mulai</a>
		</div>
	</div>
</header>

<main>
	<!-- HERO -->
	<section class="hero">
		<div class="wrap hero-grid">
			<div>
				<p class="eyebrow">Enterprise AI Instruction Engineering</p>
				<h1>Instruksi AI yang <span class="grad">jelas, terukur, dan konsisten</span>.</h1>
				<p class="lead">
					Tulis seperti biasa. NALAR mengubah prompt asal-asalan menjadi instruksi berstandar enterprise, memberinya skor,
					lalu mengemasnya menjadi Skill yang bisa dipakai ulang di Claude.
				</p>
				<div class="cta">
					<a class="btn" href="/login">Mulai sekarang</a>
					<a class="btn ghost" href="#harga">Lihat harga</a>
				</div>
				<p class="fine">Berbasis praktik prompting Anthropic · Produk independen dari DIVINE</p>
			</div>

			<figure class="demo" aria-label="Contoh sebelum dan sesudah">
				<div class="panel before">
					<div class="panel-head"><span>Sebelum</span><b class="score low">32/100</b></div>
					<p class="mono">Buatkan laporan penjualan dari Excel.</p>
				</div>
				<div class="arrow" aria-hidden="true">↓ NALAR</div>
				<div class="panel after">
					<div class="panel-head"><span>Sesudah</span><b class="score high">94/100</b></div>
					<pre class="mono">{`<role>Senior Sales Analyst</role>
<context>Laporan bulanan untuk manajemen</context>
<inputs>File .xlsx: tanggal, produk, wilayah, nilai</inputs>
<constraints>Hanya data di file; tandai asumsi</constraints>
<output_format>Ringkasan, tabel KPI, 3 insight</output_format>
<validation>Total harus cocok dengan data mentah</validation>
<error_handling>Data kurang → minta klarifikasi</error_handling>`}</pre>
				</div>
				<figcaption>Contoh ilustrasi. Skor adalah estimasi evaluator, bukan jaminan kualitas output AI.</figcaption>
			</figure>
		</div>
	</section>

	<!-- PROBLEM -->
	<section class="band">
		<div class="wrap three">
			<div><h3>Prompt asal-asalan</h3><p>Hasil AI berubah-ubah tergantung siapa yang menulis. Revisi berulang memakan waktu.</p></div>
			<div><h3>Tanpa standar</h3><p>Setiap karyawan punya gaya sendiri. Tidak ada patokan kualitas instruksi di organisasi.</p></div>
			<div><h3>Prompt bagus hilang</h3><p>Instruksi yang berhasil tersimpan di chat pribadi, tidak bisa dipakai ulang atau diaudit.</p></div>
		</div>
	</section>

	<!-- HOW -->
	<section id="cara-kerja" class="wrap section">
		<h2>Dari prompt mentah ke Skill, dalam tiga langkah</h2>
		<ol class="steps">
			<li>
				<span class="n">1</span>
				<h3>Tulis instruksi</h3>
				<p>Ketik prompt apa adanya di web NALAR, atau panggil dari Claude lewat MCP.</p>
			</li>
			<li>
				<span class="n">2</span>
				<h3>NALAR meracik</h3>
				<p>Pipeline menganalisis maksud dan ambiguitas, menyusun ulang dengan 9 elemen standar, lalu dinilai evaluator terpisah dan diperbaiki bila perlu.</p>
			</li>
			<li>
				<span class="n">3</span>
				<h3>Simpan sebagai Skill</h3>
				<p>Satu klik jadi Skill berversi. Pasang ke Claude Code lewat CLI, atau unduh ZIP.</p>
			</li>
		</ol>
	</section>

	<!-- FEATURES -->
	<section id="fitur" class="band alt">
		<div class="wrap">
			<h2>Yang Anda dapatkan</h2>
			<div class="grid">
				<article><h3>Skor kualitas 100 poin</h3><p>Rubric NALAR Framework: role, konteks, tujuan, input, batasan, langkah, output, validasi, dan penanganan error.</p></article>
				<article><h3>Deteksi ambiguitas</h3><p>Informasi yang kurang dan asumsi berisiko ditandai, bukan ditebak diam-diam.</p></article>
				<article><h3>Riwayat &amp; perbandingan</h3><p>Setiap improve tersimpan: sebelum, sesudah, skor per dimensi, dan penyedia model.</p></article>
				<article><h3>Library Skill berversi</h3><p>Nama sama membuat versi baru. Manifest dengan checksum, ekspor ZIP kapan saja.</p></article>
				<article><h3>MCP &amp; CLI untuk Claude</h3><p>Panggil <code>improve_prompt</code> langsung dari Claude, atau <code>nalar install</code> untuk memasang Skill.</p></article>
				<article><h3>Keamanan sejak awal</h3><p>API key terenkripsi, token berumur 90 hari yang bisa dicabut, audit log, dan Skill dengan scripts butuh persetujuan.</p></article>
			</div>
			<p class="soon">Segera: plugin di marketplace Claude, standar prompt per organisasi, SSO.</p>
		</div>
	</section>

	<!-- PRICING -->
	<section id="harga" class="wrap section">
		<h2>Harga</h2>
		<p class="sub">Dua cara memakai NALAR. Pilih siapa yang membayar AI-nya. Semua harga belum termasuk PPN.</p>

		<div class="plans">
			<article class="plan">
				<p class="tag">Tersedia</p>
				<h3>Platform</h3>
				<p class="pitch">Bawa API key Anthropic sendiri.</p>
				<p class="price"><b>{idr(PLATFORM_PRICE_PER_USER)}</b><span> / user / bulan</span></p>
				<ul>
					<li>Semua fitur NALAR: improve, skor, riwayat, library Skill</li>
					<li>Akses MCP dan CLI</li>
					<li>Anda membayar Anthropic langsung. Estimasi {idr(COST.low)}–{idr(COST.high)} per improve</li>
					<li>Fair-use 500 improve / user / bulan</li>
					<li>Diskon tahunan: bayar 10 bulan untuk 12</li>
				</ul>
				<p class="for">Cocok bila perusahaan sudah punya akun Anthropic atau butuh kontrol data dan biaya sendiri.</p>
				<a class="btn" href="/login">Mulai dengan Platform</a>
			</article>

			<article class="plan featured">
				<p class="tag soon-tag">Segera hadir</p>
				<h3>Managed</h3>
				<p class="pitch">Tanpa API key. Kami yang menyediakan AI-nya.</p>
				<p class="price"><b>mulai {idr(1000)}</b><span> / improve</span></p>
				<table>
					<thead><tr><th>Bundel</th><th>Kredit</th><th>Harga</th><th>Per kredit</th></tr></thead>
					<tbody>
						{#each BUNDLES as b (b.name)}
							<tr>
								<td>{b.name}</td><td>{b.credits.toLocaleString('id-ID')}</td><td>{idr(b.price)}</td><td>{idr(b.price / b.credits)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
				<ul>
					<li>1 kredit = 1 improve (input hingga 2.000 karakter; 2.000–8.000 = 2 kredit)</li>
					<li>Refinement otomatis sudah termasuk</li>
					<li>Prabayar, tanpa tagihan susulan. Kredit berlaku 12 bulan</li>
				</ul>
				<p class="for">Cocok untuk individu dan tim yang ingin langsung pakai tanpa mengurus API key.</p>
				{#if MANAGED_CONTACT_URL}
					<a class="btn" href={MANAGED_CONTACT_URL}>Hubungi kami</a>
				{:else}
					<button class="btn" disabled>Segera hadir</button>
				{/if}
			</article>
		</div>

		<div class="calc" aria-labelledby="calc-title">
			<h3 id="calc-title">Hitung perkiraan biaya bulanan</h3>
			<div class="sliders">
				<label>Jumlah user <b>{users}</b>
					<input type="range" min="1" max="100" bind:value={users} />
				</label>
				<label>Improve per user / bulan <b>{perUser}</b>
					<input type="range" min="10" max="500" step="10" bind:value={perUser} />
				</label>
			</div>
			<div class="results">
				<div>
					<span>Platform</span>
					<b>{idr(aLow)} – {idr(aHigh)}</b>
					<small>{idr(seatCost)} langganan + estimasi Anthropic {idr(improves * COST.low)}–{idr(improves * COST.high)}</small>
				</div>
				<div>
					<span>Managed <em>(segera)</em></span>
					<b>≈ {idr(bCost)}</b>
					<small>{improves.toLocaleString('id-ID')} kredit × ≈ {idr(rate)}</small>
				</div>
			</div>
			<p class="fine">Estimasi untuk prompt pendek. Biaya Anthropic bergantung pada model, panjang prompt, dan kurs; Managed dihitung per bundel penuh. Bukan penawaran mengikat.</p>
		</div>
	</section>

	<!-- FAQ -->
	<section id="faq" class="band alt">
		<div class="wrap narrow">
			<h2>Pertanyaan umum</h2>
			{#each faqs as f (f.q)}
				<details>
					<summary>{f.q}</summary>
					<p>{f.a}</p>
				</details>
			{/each}
		</div>
	</section>

	<!-- FINAL CTA -->
	<section class="final">
		<div class="wrap">
			<h2>Better Instructions. Better Intelligence.</h2>
			<p>Mulai standarkan cara tim Anda berinstruksi ke AI.</p>
			<a class="btn light" href="/login">Mulai sekarang</a>
		</div>
	</section>
</main>

<footer>
	<div class="wrap foot">
		<span>© {new Date().getFullYear()} NALAR AI · DIVINE — Impact Driven IT Solutions</span>
		<span>NALAR adalah produk independen dan tidak berafiliasi dengan Anthropic.</span>
	</div>
</footer>

<style>
	:global(html) { scroll-behavior: smooth; }
	.wrap { max-width: 1080px; margin: 0 auto; padding: 0 20px; }
	.narrow { max-width: 760px; }
	h1, h2, h3 { line-height: 1.15; margin: 0; }
	h2 { font-size: clamp(1.6rem, 3vw, 2.2rem); margin-bottom: 12px; }
	h3 { font-size: 1.05rem; }
	p { line-height: 1.6; }
	a { color: inherit; }
	code { background: rgba(75, 108, 231, 0.12); padding: 1px 6px; border-radius: 6px; font-size: 0.9em; }
	.grad { background: var(--gradient); -webkit-background-clip: text; background-clip: text; color: transparent; }

	/* header */
	.top { position: sticky; top: 0; z-index: 10; background: rgba(243, 244, 251, 0.85); backdrop-filter: blur(10px); border-bottom: 1px solid var(--border); }
	.bar { display: flex; align-items: center; gap: 24px; height: 64px; }
	.brand { display: flex; align-items: center; gap: 8px; text-decoration: none; font-weight: 700; font-size: 1.15rem; }
	.brand em { font-style: normal; background: var(--gradient); -webkit-background-clip: text; background-clip: text; color: transparent; }
	.bar nav { display: flex; gap: 20px; margin-left: auto; }
	.bar nav a { text-decoration: none; opacity: 0.75; font-size: 0.95rem; }
	.bar nav a:hover { opacity: 1; }
	.actions { display: flex; align-items: center; gap: 14px; }
	.link { text-decoration: none; font-size: 0.95rem; }

	/* buttons */
	.btn { display: inline-block; border: 0; border-radius: 12px; padding: 12px 22px; color: #fff; background: var(--gradient); text-decoration: none; font-weight: 600; font-size: 1rem; text-align: center; }
	.btn.sm { padding: 8px 16px; font-size: 0.9rem; }
	.btn.ghost { background: transparent; color: var(--navy); border: 1px solid var(--navy); }
	.btn.light { background: #fff; color: var(--navy); }
	.btn:disabled { opacity: 0.5; cursor: not-allowed; }
	.btn:focus-visible, a:focus-visible, summary:focus-visible { outline: 3px solid var(--violet); outline-offset: 2px; }

	/* hero */
	.hero { background: linear-gradient(180deg, #d8dbf6 0%, var(--bg) 100%); padding: 72px 0 56px; }
	.hero-grid { display: grid; grid-template-columns: 1.05fr 0.95fr; gap: 48px; align-items: center; }
	.eyebrow { text-transform: uppercase; letter-spacing: 0.12em; font-size: 0.78rem; font-weight: 700; color: var(--blue); margin: 0 0 14px; }
	h1 { font-size: clamp(2.1rem, 4.6vw, 3.4rem); letter-spacing: -0.02em; }
	.lead { font-size: 1.15rem; margin: 18px 0 26px; max-width: 34em; opacity: 0.85; }
	.cta { display: flex; gap: 12px; flex-wrap: wrap; }
	.fine { font-size: 0.8rem; opacity: 0.65; margin: 14px 0 0; }

	.demo { margin: 0; display: grid; gap: 10px; }
	.panel { background: #fff; border: 1px solid var(--border); border-radius: 16px; padding: 16px; box-shadow: 0 10px 30px rgba(22, 29, 75, 0.08); }
	.panel.after { border-color: var(--violet); }
	.panel-head { display: flex; justify-content: space-between; font-size: 0.8rem; font-weight: 600; margin-bottom: 8px; opacity: 0.9; }
	.score { font-variant-numeric: tabular-nums; }
	.score.low { color: #c0262d; }
	.score.high { color: #1a7f4b; }
	.mono { font-family: ui-monospace, 'Cascadia Code', Menlo, monospace; font-size: 0.8rem; margin: 0; white-space: pre-wrap; line-height: 1.5; }
	.arrow { text-align: center; font-weight: 700; font-size: 0.85rem; color: var(--blue); }
	figcaption { font-size: 0.75rem; opacity: 0.6; }

	/* bands & sections */
	.band { background: #fff; padding: 44px 0; border-block: 1px solid var(--border); }
	.band.alt { background: var(--bg); border: 0; padding: 64px 0; }
	.section { padding: 72px 20px; }
	.sub { opacity: 0.75; margin: 0 0 32px; }
	.three { display: grid; grid-template-columns: repeat(3, 1fr); gap: 28px; }
	.three p { margin: 6px 0 0; opacity: 0.8; }

	.steps { list-style: none; padding: 0; margin: 28px 0 0; display: grid; grid-template-columns: repeat(3, 1fr); gap: 20px; }
	.steps li { background: #fff; border: 1px solid var(--border); border-radius: 16px; padding: 22px; }
	.steps p { margin: 8px 0 0; opacity: 0.8; }
	.n { display: inline-grid; place-items: center; width: 32px; height: 32px; border-radius: 50%; background: var(--gradient); color: #fff; font-weight: 700; margin-bottom: 12px; }

	.grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 18px; margin-top: 24px; }
	.grid article { background: #fff; border: 1px solid var(--border); border-radius: 16px; padding: 20px; }
	.grid p { margin: 8px 0 0; font-size: 0.93rem; opacity: 0.8; }
	.soon { margin-top: 20px; font-size: 0.9rem; opacity: 0.7; }

	/* pricing */
	.plans { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; align-items: stretch; }
	.plan { background: #fff; border: 1px solid var(--border); border-radius: 20px; padding: 28px; display: flex; flex-direction: column; gap: 6px; }
	.plan.featured { border: 2px solid var(--violet); box-shadow: 0 14px 40px rgba(108, 99, 247, 0.15); }
	.tag { align-self: flex-start; font-size: 0.75rem; font-weight: 700; padding: 3px 10px; border-radius: 999px; background: #e3f6ec; color: #1a7f4b; margin: 0; }
	.tag.soon-tag { background: #fff1d6; color: #8a5500; }
	.pitch { margin: 0; opacity: 0.75; }
	.price { margin: 10px 0 6px; }
	.price b { font-size: 2rem; letter-spacing: -0.02em; }
	.price span { opacity: 0.65; }
	.plan ul { margin: 8px 0; padding-left: 18px; display: grid; gap: 6px; font-size: 0.93rem; }
	.for { font-size: 0.88rem; opacity: 0.7; margin: 4px 0 14px; }
	.plan .btn { margin-top: auto; }
	table { width: 100%; border-collapse: collapse; font-size: 0.88rem; margin: 6px 0; font-variant-numeric: tabular-nums; }
	th, td { text-align: left; padding: 7px 6px; border-bottom: 1px solid var(--border); }
	th { font-size: 0.75rem; text-transform: uppercase; letter-spacing: 0.05em; opacity: 0.6; }

	.calc { margin-top: 28px; background: #fff; border: 1px solid var(--border); border-radius: 20px; padding: 24px; }
	.sliders { display: grid; grid-template-columns: 1fr 1fr; gap: 24px; margin: 16px 0; }
	.sliders label { display: grid; gap: 8px; font-size: 0.9rem; font-weight: 600; }
	.sliders b { color: var(--blue); }
	input[type='range'] { width: 100%; accent-color: var(--violet); }
	.results { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
	.results > div { background: var(--bg); border-radius: 14px; padding: 16px; display: grid; gap: 4px; }
	.results span { font-size: 0.8rem; font-weight: 700; text-transform: uppercase; letter-spacing: 0.06em; opacity: 0.65; }
	.results em { font-style: normal; text-transform: none; letter-spacing: 0; }
	.results b { font-size: 1.35rem; }
	.results small { opacity: 0.65; }

	/* faq */
	details { background: #fff; border: 1px solid var(--border); border-radius: 14px; padding: 16px 20px; margin-top: 12px; }
	summary { cursor: pointer; font-weight: 600; }
	details p { margin: 10px 0 0; opacity: 0.85; }

	.final { background: var(--navy); color: #fff; text-align: center; padding: 72px 0; }
	.final p { opacity: 0.8; margin: 10px 0 24px; }

	footer { background: var(--navy); color: rgba(255, 255, 255, 0.7); border-top: 1px solid rgba(255, 255, 255, 0.12); font-size: 0.82rem; }
	.foot { display: flex; justify-content: space-between; gap: 12px; flex-wrap: wrap; padding-block: 22px; }

	@media (max-width: 860px) {
		.hero-grid, .plans, .results, .sliders { grid-template-columns: 1fr; }
		.three, .steps, .grid { grid-template-columns: 1fr; }
		.bar nav { display: none; }
		.bar .actions { margin-left: auto; }
		.hero { padding-top: 40px; }
	}
	@media (prefers-reduced-motion: reduce) { :global(html) { scroll-behavior: auto; } }
</style>
