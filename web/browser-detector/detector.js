/**
 * detector.js
 *
 * Browser-side heuristic detector for China-region users.
 *
 * NOTE:
 * - This is a fingerprinting-style heuristic, NOT a definitive geolocation tool.
 * - All signals can be spoofed by a motivated user; use only as an auxiliary signal.
 * - Combine with server-side IP/geo and account behavior for any high-stakes decision.
 * - Review local privacy regulations before deploying in production.
 */

export const DEFAULT_CONFIG = {
  // A signal scores `weight` points when it matches the China profile.
  // Final score = chinaHits / totalWeight.  >= threshold => true.
  threshold: 0.55,

  // Locale/timezone strings considered indicative of mainland China.
  chinaLocales: ['zh-CN', 'zh-Hans-CN', 'zh-Hans'],
  chinaTimeZones: ['Asia/Shanghai', 'Asia/Urumqi', 'Asia/Chongqing', 'Asia/Harbin'],

  // Common mainland-Chinese system fonts. Detection uses document.fonts.check()
  // when available (fast, no canvas), otherwise falls back to Canvas font metrics.
  // Keep this list short: redundant fonts increase cost but not accuracy.
  chinaFonts: [
    'Microsoft YaHei',
    'SimSun',
    'SimHei',
    'DengXian',
    'PingFang SC',
    'Noto Sans CJK SC',
    'Source Han Sans SC',
    'WenQuanYi Micro Hei',
  ],

  // Probe characters that strongly exercise CJK metrics.
  probeText: '中文检测字体回退宽度中國字體',

  // Keyboard keys that differ between common Chinese and US layouts.
  // map: expected codePoint for a Chinese-layout key.
  keyboardLayoutKeys: {
    Backquote: 0x0060, // `  in Chinese layout often stays `, but varies by IME
    KeyQ: 0x0071,      // q
    BracketLeft: 0x005b,
  },
};

let currentConfig = DEFAULT_CONFIG;

/**
 * Replace the active configuration. Cached signal results are cleared.
 * @param {Object} config
 */
export function setConfig(config) {
  currentConfig = { ...DEFAULT_CONFIG, ...config };
  clearDetectorCache();
}

/**
 * Get the currently active configuration.
 */
export function getConfig() {
  return currentConfig;
}

const RESULT = {
  YES: true,
  NO: false,
  UNKNOWN: null,
};

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------

const cache = new Map();

function memo(key, fn) {
  if (cache.has(key)) return cache.get(key);
  const value = fn();
  cache.set(key, value);
  return value;
}

function safe(fn, fallback) {
  try {
    return fn();
  } catch (e) {
    return fallback;
  }
}

function isIn(value, list) {
  return list.some((item) => value === item || value?.startsWith(item));
}

function createCanvas() {
  const canvas = document.createElement('canvas');
  canvas.width = 256;
  canvas.height = 64;
  return canvas;
}

function measureTextWidth(text, font) {
  const ctx = createCanvas().getContext('2d');
  ctx.font = font;
  return ctx.measureText(text).width;
}

/**
 * Check whether a specific font is available, using the fast CSS Font Loading
 * API when possible, otherwise falling back to Canvas metrics.
 */
function isFontInstalled(font, probeText) {
  if (typeof document !== 'undefined' && document.fonts?.check) {
    return safe(() => document.fonts.check(`16px "${font}"`, probeText), false);
  }

  const baseWidth = measureTextWidth(probeText, '16px sans-serif');
  const testWidth = measureTextWidth(probeText, `16px "${font}", sans-serif`);
  return Math.abs(testWidth - baseWidth) > 0.5;
}

// ---------------------------------------------------------------------------
// Individual signal detectors
// Each returns { hit: boolean, value: any, confidence: 'high'|'medium'|'low' }
// ---------------------------------------------------------------------------

function detectLanguage() {
  return memo('language', () => {
    const primary = navigator.language || '';
    const list = Array.isArray(navigator.languages) ? navigator.languages : [];
    const all = [primary, ...list].filter(Boolean);

    const hit = all.some((lang) => isIn(lang, currentConfig.chinaLocales));
    return {
      hit,
      value: { primary, list },
      confidence: hit ? 'medium' : 'low',
    };
  });
}

function detectTimeZone() {
  return memo('timeZone', () => {
    const tz = safe(() => Intl.DateTimeFormat().resolvedOptions().timeZone, '');
    const offset = safe(() => new Date().getTimezoneOffset(), undefined);

    const hit = isIn(tz, currentConfig.chinaTimeZones) || offset === -480;
    return {
      hit,
      value: { timeZone: tz, offsetMinutes: offset },
      confidence: hit ? 'high' : 'medium',
    };
  });
}

function detectIntlLocale() {
  return memo('intlLocale', () => {
    const dtf = safe(() => Intl.DateTimeFormat().resolvedOptions(), {});
    const nf = safe(() => Intl.NumberFormat().resolvedOptions(), {});

    const locale = dtf.locale || nf.locale || '';
    const numberingSystem = dtf.numberingSystem || nf.numberingSystem || '';
    const calendar = dtf.calendar || '';

    const hit =
      isIn(locale, currentConfig.chinaLocales) ||
      ['hanidec', 'hans', 'hant'].includes(numberingSystem) ||
      calendar === 'chinese';

    return {
      hit,
      value: { locale, numberingSystem, calendar },
      confidence: hit ? 'high' : 'medium',
    };
  });
}

function detectFirstDayOfWeek() {
  return memo('firstDayOfWeek', () => {
    const locale = safe(() => Intl.DateTimeFormat().resolvedOptions().locale, '');

    // Try modern weekInfo first (Chrome/Edge/Safari support).
    const weekInfo = safe(() => new Intl.Locale(locale).getWeekInfo?.(), null);
    if (weekInfo) {
      // firstDay: 1 = Monday, 7 = Sunday
      const hit = weekInfo.firstDay === 1;
      return {
        hit,
        value: { locale, firstDay: weekInfo.firstDay },
        confidence: 'medium',
      };
    }

    // Fallback: format Monday in the user's default locale and look for
    // Monday-first indicators. This is approximate.
    const mondayLabel = safe(() => {
      const dtf = new Intl.DateTimeFormat(locale, { weekday: 'narrow' });
      // 2024-01-01 is a Monday.
      return dtf.format(new Date(2024, 0, 1));
    }, '');

    const hit = mondayLabel === '一'; // Chinese narrow Monday
    return {
      hit,
      value: { locale, mondayLabel },
      confidence: 'low',
    };
  });
}

function detectCanvasFonts() {
  return memo('canvasFonts', () => {
    const probe = currentConfig.probeText;
    let installed = [];
    let method = 'document.fonts.check';

    for (const font of currentConfig.chinaFonts) {
      if (isFontInstalled(font, probe)) {
        installed.push(font);
      }
    }

    // If the Font Loading API wasn't available, note the fallback method.
    if (typeof document === 'undefined' || !document.fonts?.check) {
      method = 'canvas';
    }

    const hit = installed.length >= 2;
    return {
      hit,
      value: { installed, count: installed.length, method },
      confidence: hit ? 'medium' : 'low',
    };
  });
}

function detectCJKPunctuation() {
  return memo('cjkPunctuation', () => {
    // Full-width punctuation (e.g. U+3002 IDEOGRAPHIC FULL STOP) renders wider
    // when a CJK font is the default fallback.
    const ascii = '.';
    const cjk = '。';
    const asciiW = measureTextWidth(ascii, '16px sans-serif');
    const cjkW = measureTextWidth(cjk, '16px sans-serif');

    const hit = cjkW > asciiW * 1.3;
    return {
      hit,
      value: { asciiWidth: asciiW, cjkWidth: cjkW },
      confidence: 'low',
    };
  });
}

function detectScreenProfile() {
  return memo('screenProfile', () => {
    const screen = safe(() => window.screen, {});
    const value = {
      width: screen.width,
      height: screen.height,
      availWidth: screen.availWidth,
      availHeight: screen.availHeight,
      colorDepth: screen.colorDepth,
      pixelRatio: safe(() => window.devicePixelRatio, 1),
    };

    // Not a China-specific signal; used for consistency / fingerprinting.
    return { hit: false, value, confidence: 'low' };
  });
}

function detectHardwareProfile() {
  return memo('hardwareProfile', () => {
    const value = {
      hardwareConcurrency: safe(() => navigator.hardwareConcurrency, undefined),
      deviceMemory: safe(() => navigator.deviceMemory, undefined),
      maxTouchPoints: safe(() => navigator.maxTouchPoints, 0),
    };

    return { hit: false, value, confidence: 'low' };
  });
}

function detectScrollbarWidth() {
  return memo('scrollbarWidth', () => {
    const width = safe(() => {
      const outer = document.createElement('div');
      outer.style.visibility = 'hidden';
      outer.style.overflow = 'scroll';
      outer.style.width = '100px';
      outer.style.height = '100px';
      document.body.appendChild(outer);

      const inner = document.createElement('div');
      inner.style.width = '100%';
      inner.style.height = '100%';
      outer.appendChild(inner);

      const scrollbarWidth = outer.offsetWidth - inner.clientWidth;
      document.body.removeChild(outer);
      return scrollbarWidth;
    }, undefined);

    // Traditional Windows scrollbars are ~17px; macOS auto-hide is 0-15px.
    // This is a weak OS signal, not a China signal directly.
    const hit = typeof width === 'number' && width >= 16;
    return { hit, value: { scrollbarWidth: width }, confidence: 'low' };
  });
}

function detectPlatformHints() {
  return memo('platformHints', () => {
    const uaData = safe(() => navigator.userAgentData, null);
    const values = safe(
      () =>
        uaData?.getHighEntropyValues?.([
          'platform',
          'platformVersion',
          'architecture',
        ]),
      null
    );

    // If the promise hasn't resolved we can't use it synchronously.
    // This detector is intentionally best-effort.
    const platform = safe(() => values?.platform, uaData?.platform);

    return {
      hit: false, // platform alone doesn't indicate China
      value: { platform },
      confidence: 'low',
    };
  });
}

// ---------------------------------------------------------------------------
// Async-only detectors
// These require permissions or promises and are evaluated separately.
// ---------------------------------------------------------------------------

async function detectPlatformHintsAsync() {
  if (typeof navigator === 'undefined' || !navigator.userAgentData?.getHighEntropyValues) {
    return { hit: RESULT.UNKNOWN, value: null, confidence: 'low' };
  }

  const values = await safe(
    () => navigator.userAgentData.getHighEntropyValues(['platform', 'platformVersion', 'architecture', 'model', 'uaFullVersion']),
    null
  );

  return {
    hit: RESULT.UNKNOWN,
    value: values,
    confidence: 'low',
  };
}

async function detectKeyboardLayoutAsync() {
  if (typeof navigator === 'undefined' || !navigator.keyboard?.getLayoutMap) {
    return { hit: RESULT.UNKNOWN, value: null, confidence: 'low' };
  }

  try {
    const map = await navigator.keyboard.getLayoutMap();
    const sample = {};
    for (const [code, key] of map) {
      sample[code] = key;
    }

    // Most physical Chinese keyboards use a US-like layout, so this is a weak
    // negative/unknown signal. We include it for fingerprint completeness.
    return {
      hit: RESULT.NO,
      value: sample,
      confidence: 'low',
    };
  } catch (e) {
    return { hit: RESULT.UNKNOWN, value: String(e), confidence: 'low' };
  }
}

// ---------------------------------------------------------------------------
// Configuration loader
// ---------------------------------------------------------------------------

/**
 * Load an external JSON config and activate it.
 * Usage:
 *   await loadConfig('/config/china-detector.json');
 *   const report = detectChinaUser();
 *
 * @param {string} url
 * @returns {Promise<Object>}
 */
export async function loadConfig(url) {
  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`Failed to load detector config: ${response.status}`);
  }
  const external = await response.json();
  setConfig(external);
  return currentConfig;
}

const SIGNALS = [
  { name: 'language',        weight: 2, detector: detectLanguage },
  { name: 'timeZone',        weight: 4, detector: detectTimeZone },
  { name: 'intlLocale',      weight: 4, detector: detectIntlLocale },
  { name: 'firstDayOfWeek',  weight: 2, detector: detectFirstDayOfWeek },
  { name: 'canvasFonts',     weight: 3, detector: detectCanvasFonts },
  { name: 'cjkPunctuation',  weight: 1, detector: detectCJKPunctuation },
  { name: 'screenProfile',   weight: 1, detector: detectScreenProfile },
  { name: 'hardwareProfile', weight: 1, detector: detectHardwareProfile },
  { name: 'scrollbarWidth',  weight: 1, detector: detectScrollbarWidth },
  { name: 'platformHints',   weight: 1, detector: detectPlatformHints },
];

function evaluateSignals() {
  const results = [];
  let totalWeight = 0;
  let chinaWeight = 0;

  for (const sig of SIGNALS) {
    const raw = safe(() => sig.detector(), { hit: RESULT.UNKNOWN, value: null, confidence: 'low' });
    const result = {
      name: sig.name,
      weight: sig.weight,
      hit: raw.hit === RESULT.YES,
      unknown: raw.hit === RESULT.UNKNOWN,
      value: raw.value,
      confidence: raw.confidence,
    };

    results.push(result);
    totalWeight += sig.weight;
    if (result.hit) chinaWeight += sig.weight;
  }

  const score = totalWeight > 0 ? chinaWeight / totalWeight : 0;
  return { score, totalWeight, chinaWeight, results };
}

function detectContradictions(results) {
  const byName = Object.fromEntries(results.map((r) => [r.name, r]));
  const contradictions = [];

  // Strong China timezone but system language says otherwise
  if (byName.timeZone?.hit && byName.language?.hit === false) {
    contradictions.push('timeZone-china-but-language-not-zh');
  }

  // Chinese locale but no Chinese fonts installed
  if (byName.intlLocale?.hit && byName.canvasFonts?.hit === false) {
    contradictions.push('zh-locale-but-no-chinese-fonts');
  }

  return contradictions;
}

// ---------------------------------------------------------------------------
// Async scoring engine
// Sync signals are reused from cache; async ones are awaited in parallel.
// ---------------------------------------------------------------------------

const ASYNC_SIGNALS = [
  { name: 'platformHintsAsync', weight: 1, detector: detectPlatformHintsAsync },
  { name: 'keyboardLayout',     weight: 1, detector: detectKeyboardLayoutAsync },
];

async function evaluateSignalsAsync() {
  const sync = evaluateSignals();

  const asyncRaw = await Promise.all(
    ASYNC_SIGNALS.map(async (sig) => {
      const raw = await safe(() => sig.detector(), { hit: RESULT.UNKNOWN, value: null, confidence: 'low' });
      return {
        name: sig.name,
        weight: sig.weight,
        hit: raw.hit === RESULT.YES,
        unknown: raw.hit === RESULT.UNKNOWN,
        value: raw.value,
        confidence: raw.confidence,
      };
    })
  );

  const results = [...sync.results, ...asyncRaw];
  let totalWeight = sync.totalWeight;
  let chinaWeight = sync.chinaWeight;

  for (const r of asyncRaw) {
    totalWeight += r.weight;
    if (r.hit) chinaWeight += r.weight;
  }

  const score = totalWeight > 0 ? chinaWeight / totalWeight : 0;
  return { score, totalWeight, chinaWeight, results };
}

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

/**
 * Returns a detailed detection report.
 *
 * @param {Object} options
 * @param {number} [options.threshold=currentConfig.threshold]
 * @returns {{
 *   isChinaUser: boolean,
 *   score: number,
 *   threshold: number,
 *   confidence: 'high'|'medium'|'low',
 *   contradictions: string[],
 *   signals: Array<Object>
 * }}
 */
export function detectChinaUser(options = {}) {
  const threshold = options.threshold ?? currentConfig.threshold;
  const { score, results } = evaluateSignals();
  const contradictions = detectContradictions(results);

  // Confidence is driven by the number of high-confidence hits and contradictions.
  const highConfHits = results.filter((r) => r.hit && r.confidence === 'high').length;
  const confidence =
    contradictions.length > 0
      ? 'low'
      : highConfHits >= 2
      ? 'high'
      : highConfHits === 1
      ? 'medium'
      : 'low';

  return {
    isChinaUser: score >= threshold,
    score: Number(score.toFixed(3)),
    threshold,
    confidence,
    contradictions,
    signals: results,
  };
}

/**
 * Async variant that also awaits high-entropy platform hints and keyboard layout.
 *
 * @param {Object} options
 * @param {number} [options.threshold=currentConfig.threshold]
 * @returns {Promise<Object>}
 */
export async function detectChinaUserAsync(options = {}) {
  const threshold = options.threshold ?? currentConfig.threshold;
  const { score, results } = await evaluateSignalsAsync();
  const contradictions = detectContradictions(results);

  const highConfHits = results.filter((r) => r.hit && r.confidence === 'high').length;
  const confidence =
    contradictions.length > 0
      ? 'low'
      : highConfHits >= 2
      ? 'high'
      : highConfHits === 1
      ? 'medium'
      : 'low';

  return {
    isChinaUser: score >= threshold,
    score: Number(score.toFixed(3)),
    threshold,
    confidence,
    contradictions,
    signals: results,
  };
}

/**
 * Convenience synchronous boolean check.
 */
export function isChinaUser(options) {
  return detectChinaUser(options).isChinaUser;
}

/**
 * Convenience async boolean check.
 */
export async function isChinaUserAsync(options) {
  return (await detectChinaUserAsync(options)).isChinaUser;
}

/**
 * Clear the internal memoization cache. Useful for repeated tests in the same page.
 */
export function clearDetectorCache() {
  cache.clear();
}

// UMD-style fallback for direct <script> inclusion
if (typeof window !== 'undefined') {
  window.ChinaUserDetector = {
    DEFAULT_CONFIG,
    detect: detectChinaUser,
    detectAsync: detectChinaUserAsync,
    isChinaUser,
    isChinaUserAsync,
    setConfig,
    getConfig,
    loadConfig,
    clearCache: clearDetectorCache,
  };
}
