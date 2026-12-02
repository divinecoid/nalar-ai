const sensitivePatterns = [
	{ label: 'Kunci API OpenAI atau Anthropic', pattern: /\bsk-(?:proj-|ant-)?[A-Za-z0-9_-]{20,}\b/g, placeholder: '[KUNCI_API]' },
	{ label: 'Token GitHub', pattern: /\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,})\b/g, placeholder: '[TOKEN_GITHUB]' },
	{ label: 'ID kunci akses AWS', pattern: /\b(?:AKIA|ASIA)[A-Z0-9]{16}\b/g, placeholder: '[ID_KUNCI_AWS]' },
	{ label: 'Kunci privat PEM', pattern: /-----BEGIN ((?:[A-Z0-9]+ )*PRIVATE KEY)-----[\s\S]+?-----END \1-----/g, placeholder: '[KUNCI_PRIVAT]' },
	{ label: 'Alamat email', pattern: /\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b/gi, placeholder: '[EMAIL]' }
];

export function reviewSensitiveText(input: string) {
	let masked = input;
	const findings = [];
	for (const { label, pattern, placeholder } of sensitivePatterns) {
		const count = [...masked.matchAll(pattern)].length;
		if (count === 0) continue;
		findings.push({ label, count });
		masked = masked.replace(pattern, placeholder);
	}
	return { masked, findings };
}

export function textMetrics(input: string) {
	const segmenter = new Intl.Segmenter('id', { granularity: 'word' });
	let words = 0;
	for (const segment of segmenter.segment(input)) {
		if (segment.isWordLike) words++;
	}
	return { words, characters: Array.from(input).length };
}
