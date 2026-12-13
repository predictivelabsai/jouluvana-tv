import { defineConfig, devices } from '@playwright/test';

// Live-site end-to-end tests.
//   E2E_TARGET=prod     (default) https://jouluvana.tv + https://talktosanta.tv. Read-only smoke: no real calls
//                       unless E2E_REAL_CALL=1 (one call, under 20 s, costs LiveAvatar credits).
//   E2E_TARGET=staging  two staging hosts of the same app (STAGING_ET_HOST / STAGING_EN_HOST). Staging runs with
//                       LIVEAVATAR_SANDBOX=0 and no LiveAvatar key, so calls are "mock" calls: free, text only.
// Default languages: jouluvana.tv -> /et/, talktosanta.tv -> /en/.
// Override the browser binary with CHROME_PATH (for example /usr/bin/google-chrome).
export const TARGET = (process.env.E2E_TARGET || 'prod') as 'prod' | 'staging';

const SITES = TARGET === 'staging'
  ? [
      { label: 'jouluvana.tv', hostname: process.env.STAGING_ET_HOST || 'stg-jv.187.124.131.91.sslip.io', lang: 'et' },
      { label: 'talktosanta.tv', hostname: process.env.STAGING_EN_HOST || 'stg-ts.187.124.131.91.sslip.io', lang: 'en' },
    ]
  : [
      { label: 'jouluvana.tv', hostname: 'jouluvana.tv', lang: 'et' },
      { label: 'talktosanta.tv', hostname: 'talktosanta.tv', lang: 'en' },
    ];

const launchOptions = {
  executablePath: process.env.CHROME_PATH || undefined,
  args: ['--no-sandbox', '--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'],
};
const desktop = { ...devices['Desktop Chrome'], browserName: 'chromium' as const, viewport: { width: 1280, height: 800 }, launchOptions };
const mobile = { ...devices['iPhone 13'], browserName: 'chromium' as const, launchOptions };
// Extra device profiles for the call-button specs: a common laptop and an Android phone.
const laptop = { ...devices['Desktop Chrome'], browserName: 'chromium' as const, viewport: { width: 1366, height: 768 }, launchOptions };
const pixel = { ...devices['Pixel 7'], browserName: 'chromium' as const, launchOptions };

// Specs that start calls share the app-wide concurrency and minute caps, so they run in their own projects, one worker
// (npm run test:calls). Everything else runs in parallel.
const CALL_SPECS = /(09-call-flow|10-caps|11-autoend|15-call-tap)\.spec\.ts/;

const projects: any[] = [];
for (const s of SITES) {
  const meta = { host: s.label, hostname: s.hostname, lang: s.lang, target: TARGET };
  const baseURL = `https://${s.hostname}`;
  const state = `.auth/${TARGET}-${s.label}.json`;
  projects.push({ name: `${s.label}:setup`, metadata: meta, testMatch: /auth\.setup\.ts/, teardown: `${s.label}:cleanup`, use: { ...desktop, baseURL } });
  projects.push({ name: `${s.label}:cleanup`, metadata: meta, testMatch: /auth\.cleanup\.ts/, use: { ...desktop, baseURL } });
  for (const [kind, dev] of [['desktop', desktop], ['mobile', mobile]] as const) {
    projects.push({
      name: `${s.label}:${kind}`, metadata: meta, dependencies: [`${s.label}:setup`],
      testMatch: /\d\d-.*\.spec\.ts/, testIgnore: CALL_SPECS, use: { ...dev, baseURL, storageState: state },
    });
  }
  for (const [kind, dev] of [['laptop', laptop], ['pixel', pixel]] as const) {
    projects.push({ name: `${s.label}:${kind}`, metadata: meta, dependencies: [`${s.label}:setup`], testMatch: /(05-kid|14-call-refusal|16-handsfree|17-pwa|18-languages)\.spec\.ts/, use: { ...dev, baseURL, storageState: state } });
  }
  for (const [kind, dev] of [['calls-laptop', laptop], ['calls-iphone', mobile], ['calls-pixel', pixel]] as const) {
    projects.push({ name: `${s.label}:${kind}`, metadata: meta, dependencies: [`${s.label}:setup`], testMatch: /15-call-tap\.spec\.ts/, use: { ...dev, baseURL, storageState: state } });
  }
  projects.push({ name: `${s.label}:calls`, metadata: meta, dependencies: [`${s.label}:setup`], testMatch: CALL_SPECS, use: { ...desktop, baseURL, storageState: state } });
}

export default defineConfig({
  testDir: '.',
  outputDir: process.env.E2E_OUTPUT_DIR || 'test-results',
  timeout: 60_000,
  expect: { timeout: 10_000 },
  retries: 1,
  workers: 3,
  fullyParallel: false,
  reporter: [
    ['list'],
    ['html', { open: 'never', outputFolder: process.env.E2E_REPORT_DIR || 'playwright-report' }],
    ['json', { outputFile: process.env.E2E_JSON || 'results.json' }],
  ],
  use: { trace: 'retain-on-failure', screenshot: 'only-on-failure' },
  projects,
});
