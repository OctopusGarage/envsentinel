import { test, expect } from '@playwright/test';

const DETECT_SCRIPT = () => window.ChinaUserDetector.detect();
const DETECT_ASYNC_SCRIPT = () => window.ChinaUserDetector.detectAsync();

test.describe('detector.js', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/demo.html');
    await page.waitForFunction(() => !!window.ChinaUserDetector);
  });

  test('exposes the UMD API', async ({ page }) => {
    const api = await page.evaluate(() => Object.keys(window.ChinaUserDetector));
    expect(api).toContain('detect');
    expect(api).toContain('detectAsync');
    expect(api).toContain('setConfig');
    expect(api).toContain('clearCache');
  });

  test('sync report has expected shape', async ({ page }) => {
    const report = await page.evaluate(DETECT_SCRIPT);

    expect(report).toHaveProperty('isChinaUser');
    expect(report).toHaveProperty('score');
    expect(report).toHaveProperty('threshold');
    expect(report).toHaveProperty('confidence');
    expect(report).toHaveProperty('contradictions');
    expect(report).toHaveProperty('signals');
    expect(Array.isArray(report.signals)).toBe(true);

    const names = report.signals.map((s) => s.name);
    expect(names).toContain('language');
    expect(names).toContain('timeZone');
    expect(names).toContain('canvasFonts');
  });

  test('sync score is between 0 and 1', async ({ page }) => {
    const report = await page.evaluate(DETECT_SCRIPT);
    expect(report.score).toBeGreaterThanOrEqual(0);
    expect(report.score).toBeLessThanOrEqual(1);
  });

  test('async report includes extra signals', async ({ page }) => {
    const report = await page.evaluate(DETECT_ASYNC_SCRIPT);
    const names = report.signals.map((s) => s.name);
    expect(names).toContain('platformHintsAsync');
    expect(names).toContain('keyboardLayout');
  });
});

test.describe('locale/timezone scenarios', () => {
  test('zh-CN + Asia/Shanghai scores high', async ({ browser }) => {
    const context = await browser.newContext({
      locale: 'zh-CN',
      timezoneId: 'Asia/Shanghai',
    });
    const page = await context.newPage();
    await page.goto('/demo.html');
    await page.waitForFunction(() => !!window.ChinaUserDetector);

    const report = await page.evaluate(DETECT_SCRIPT);
    expect(report.score).toBeGreaterThan(0.5);
    expect(report.signals.find((s) => s.name === 'language').hit).toBe(true);
    expect(report.signals.find((s) => s.name === 'timeZone').hit).toBe(true);

    await context.close();
  });

  test('en-US + America/New_York scores low', async ({ browser }) => {
    const context = await browser.newContext({
      locale: 'en-US',
      timezoneId: 'America/New_York',
    });
    const page = await context.newPage();
    await page.goto('/demo.html');
    await page.waitForFunction(() => !!window.ChinaUserDetector);

    const report = await page.evaluate(DETECT_SCRIPT);
    expect(report.score).toBeLessThan(0.5);
    expect(report.signals.find((s) => s.name === 'language').hit).toBe(false);
    expect(report.signals.find((s) => s.name === 'timeZone').hit).toBe(false);

    await context.close();
  });

  test('ja-JP + Asia/Tokyo scores low', async ({ browser }) => {
    const context = await browser.newContext({
      locale: 'ja-JP',
      timezoneId: 'Asia/Tokyo',
    });
    const page = await context.newPage();
    await page.goto('/demo.html');
    await page.waitForFunction(() => !!window.ChinaUserDetector);

    const report = await page.evaluate(DETECT_SCRIPT);
    expect(report.score).toBeLessThan(0.5);

    await context.close();
  });
});

test.describe('configuration', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/demo.html');
    await page.waitForFunction(() => !!window.ChinaUserDetector);
  });

  test('setConfig can change threshold', async ({ page }) => {
    await page.evaluate(() => {
      window.ChinaUserDetector.setConfig({ threshold: 0.99 });
      window.ChinaUserDetector.clearCache();
    });

    const report = await page.evaluate(DETECT_SCRIPT);
    expect(report.threshold).toBe(0.99);
  });

  test('loadConfig activates external config', async ({ page }) => {
    const report = await page.evaluate(async () => {
      await window.ChinaUserDetector.loadConfig('/detector-config.json');
      window.ChinaUserDetector.clearCache();
      return window.ChinaUserDetector.detect();
    });

    expect(report.threshold).toBe(0.55);
    expect(report.signals.find((s) => s.name === 'timeZone').value.timeZone).toBeDefined();
  });
});
