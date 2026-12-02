// Public landing-page configuration.

// Where "Paket B" interest goes (e.g. https://wa.me/62... or mailto:...). Leave empty until a
// real channel exists: the button then shows "Segera hadir" and stays disabled.
export const MANAGED_CONTACT_URL = '';

// Pricing shown on the landing page. Keep in sync with Business/Pricing & Packages.md.
// All prices are excl. PPN. Anthropic costs are ESTIMATES until usage metering exists.
export const PLATFORM_PRICE_PER_USER = 99_000;
export const BUNDLES = [
	{ name: 'Starter', credits: 100, price: 149_000 },
	{ name: 'Pro', credits: 500, price: 599_000, featured: true },
	{ name: 'Team', credits: 2_000, price: 1_999_000 }
] as const;
// Estimated Anthropic cost per improve (IDR): lower = model tiering, upper = single strong model.
export const ANTHROPIC_COST_PER_IMPROVE = { low: 310, high: 700 };

export const idr = (n: number) => 'Rp ' + Math.round(n).toLocaleString('id-ID');

// Display-only exchange rate for converting USD costs; an assumption, not a quote.
export const USD_IDR_ASSUMPTION = 16_500;
