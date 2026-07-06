# Browser Detector

Browser-side heuristic detector for China-region signals. Companion to the
[`envsentinel`](https://github.com/OctopusGarage/envsentinel) local environment
audit tool.

> **Disclaimer:** This is a fingerprinting-style heuristic, not a definitive
> geolocation tool. All signals can be spoofed. Use only as an auxiliary signal
> and combine it with server-side IP/geo and account behavior for any
> high-stakes decision.

## Signals

| Signal | Weight | Method |
|--------|--------|--------|
| `language` | 2 | `navigator.language` / `navigator.languages` |
| `timeZone` | 4 | `Intl.DateTimeFormat().resolvedOptions().timeZone` + UTC offset |
| `intlLocale` | 4 | `Intl` locale / numbering system / calendar |
| `firstDayOfWeek` | 2 | `Intl.Locale.getWeekInfo()` or locale-specific Monday label |
| `canvasFonts` | 3 | `document.fonts.check()` or Canvas font fallback |
| `cjkPunctuation` | 1 | Full-width punctuation rendering width |
| `screenProfile` | 1 | Screen size / color depth / `devicePixelRatio` |
| `hardwareProfile` | 1 | `hardwareConcurrency` / `deviceMemory` / `maxTouchPoints` |
| `scrollbarWidth` | 1 | Measured scrollbar width (OS hint) |
| `platformHints` | 1 | `navigator.userAgentData` (async sync best-effort) |
| `platformHintsAsync` | 1 | `userAgentData.getHighEntropyValues()` |
| `keyboardLayout` | 1 | `navigator.keyboard.getLayoutMap()` |

## Installation

```bash
cd web/browser-detector
npm install
npx playwright install chromium firefox
```

## Usage

### In the browser

```html
<script type="module">
  import { detectChinaUser, detectChinaUserAsync } from './detector.js';

  const report = detectChinaUser();
  console.log(report.isChinaUser, report.score, report.confidence);
</script>
```

Or load via the UMD global:

```html
<script type="module" src="./detector.js"></script>
<script>
  const report = window.ChinaUserDetector.detect();
</script>
```

### Headless runner

```bash
# Default locale/timezone of the host browser
node runner.mjs

# Simulate a Chinese browser context
node runner.mjs --locale zh-CN --timezone Asia/Shanghai

# Async detection with keyboard / high-entropy hints
node runner.mjs --async --locale zh-CN --timezone Asia/Shanghai

# Use a custom config
node runner.mjs --config detector-config.json
```

### External configuration

```js
await loadConfig('/detector-config.json');
const report = detectChinaUser();
```

See [`detector-config.json`](./detector-config.json) for the available fields.

## API

### `detectChinaUser(options?)`

Synchronous detection. Returns:

```ts
{
  isChinaUser: boolean;
  score: number;        // 0.0 - 1.0
  threshold: number;
  confidence: 'high' | 'medium' | 'low';
  contradictions: string[];
  signals: SignalResult[];
}
```

### `detectChinaUserAsync(options?)`

Same as above, but awaits `platformHintsAsync` and `keyboardLayout`.

### `setConfig(config)`

Merge config into the active configuration and clear the memoization cache.

### `loadConfig(url)`

Fetch a JSON config and activate it.

### `clearDetectorCache()`

Clear cached signal results.

## Tests

```bash
npm test              # Chromium + Firefox
npm run test:ui       # Interactive UI mode
```

Tests run against `demo.html` served by a local HTTP server. They verify:

- Report shape and API surface
- Score bounds
- `zh-CN` / `Asia/Shanghai` scores high
- `en-US` / `America/New_York` scores low
- `ja-JP` / `Asia/Tokyo` scores low
- Async signals include keyboard layout and platform hints
- External config loading works

## License

MIT
