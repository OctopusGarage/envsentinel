#!/usr/bin/env node
/**
 * runner.mjs
 *
 * Headless runner for the browser detector. Serves the detector files locally,
 * runs detection in a headless browser, and prints a JSON report to stdout.
 *
 * Usage:
 *   node runner.mjs
 *   node runner.mjs --async
 *   node runner.mjs --config ./detector-config.json
 *   node runner.mjs --browser chromium
 */

import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { resolve, extname } from 'node:path';
import { chromium, firefox, webkit } from 'playwright';

const MIME = {
  '.js': 'application/javascript',
  '.mjs': 'application/javascript',
  '.html': 'text/html',
  '.json': 'application/json',
  '.css': 'text/css',
};

function parseArgs(argv) {
  return {
    async: argv.includes('--async'),
    config: extractValue(argv, '--config'),
    browser: extractValue(argv, '--browser') || 'chromium',
    locale: extractValue(argv, '--locale') || 'en-US',
    timezone: extractValue(argv, '--timezone') || 'UTC',
    headless: !argv.includes('--headed'),
    port: Number(extractValue(argv, '--port')) || 0,
  };
}

function extractValue(argv, flag) {
  const idx = argv.indexOf(flag);
  if (idx >= 0 && idx + 1 < argv.length && !argv[idx + 1].startsWith('--')) {
    return argv[idx + 1];
  }
  return undefined;
}

async function startFileServer(port) {
  const root = new URL('.', import.meta.url).pathname;

  const server = createServer(async (req, res) => {
    const reqPath = req.url === '/' ? 'demo.html' : req.url.replace(/^\//, '');
    const filePath = resolve(root, reqPath);
    if (filePath.startsWith(root)) {
      try {
        const data = await readFile(filePath);
        res.writeHead(200, { 'Content-Type': MIME[extname(filePath)] || 'application/octet-stream' });
        res.end(data);
        return;
      } catch (e) {
        // fall through to 404
      }
    }
    res.writeHead(404);
    res.end('Not found');
  });

  await new Promise((resolve) => server.listen(port, '127.0.0.1', resolve));
  return server;
}

function getBrowserLauncher(name) {
  switch (name) {
    case 'firefox':
      return firefox;
    case 'webkit':
      return webkit;
    case 'chromium':
    default:
      return chromium;
  }
}

async function main() {
  const args = parseArgs(process.argv.slice(2));
  const server = await startFileServer(args.port);
  const address = server.address();
  const baseURL = `http://127.0.0.1:${address.port}`;

  let browser;
  let context;
  let page;
  try {
    const browserType = getBrowserLauncher(args.browser);
    browser = await browserType.launch({ headless: args.headless });
    context = await browser.newContext({
      locale: args.locale,
      timezoneId: args.timezone,
    });
    page = await context.newPage();
    await page.goto(`${baseURL}/demo.html`);
    await page.waitForFunction(() => !!window.ChinaUserDetector);

    if (args.config) {
      await page.evaluate(async (configUrl) => {
        await window.ChinaUserDetector.loadConfig(configUrl);
        window.ChinaUserDetector.clearCache();
      }, `${baseURL}/${args.config}`);
    }

    const report = await page.evaluate((useAsync) => {
      return useAsync
        ? window.ChinaUserDetector.detectAsync()
        : window.ChinaUserDetector.detect();
    }, args.async);

    console.log(JSON.stringify(report, null, 2));
  } finally {
    if (page) await page.close();
    if (context) await context.close();
    if (browser) await browser.close();
    await new Promise((resolve) => server.close(resolve));
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(2);
});
