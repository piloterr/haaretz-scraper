// Haaretz Article API – Node.js example (Node 18+, native fetch, ES module)
// Usage: PILOTERR_API_KEY=your-key node article.mjs

const params = new URLSearchParams({
  "query": "https://www.haaretz.com/israel-news/israel-politics/2026-12-06/ty-article/.premium/eisenkot-set-to-announce-government-sunday-eyes-monday-swearing-in/000001a2-4a64-df29-afbb-7fed9a7d0000",
});

const response = await fetch(`https://api.piloterr.com/v2/haaretz/article?${params}`, {
  headers: { "x-api-key": process.env.PILOTERR_API_KEY },
  signal: AbortSignal.timeout(120_000),
});

if (!response.ok) {
  console.error(`Piloterr error ${response.status}: ${await response.text()}`);
  process.exit(1);
}

console.log(JSON.stringify(await response.json(), null, 2));
