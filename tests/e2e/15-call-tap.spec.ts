import { test, expect, hostInfo, freshParent, csrfOf, startCallApi, endCallApi } from './helpers';
import * as fs from 'fs';

// Real taps on the call button (staging, mock calls: no credits), on every device profile.
// The button and the kind message must be fully visible without scrolling, and a tap must always give visible feedback.

const SHOTS = process.env.E2E_SHOTS_DIR || '/workspace/jouluvana-shots';
const tag = (ti: any) => ti.project.name.replace(/[^a-z0-9]+/gi, '-');
async function tap(page: any, sel: string) {
  if (page.context()._options?.hasTouch) await page.tap(sel); else await page.click(sel);
}
async function inViewport(page: any, sel: string) {
  return page.evaluate((s: string) => { const r = document.querySelector(s)!.getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight && r.left >= 0 && r.right <= innerWidth; }, sel);
}

test.describe('[kid] real tap on the call button gives visible feedback on every device', () => {
  test.beforeEach(({}, ti) => { test.skip((ti.project.metadata as any).target !== 'staging', 'staging only (no real calls)'); });

  test('a fresh child: the button is fully on screen, a tap shows something within seconds', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'tap1', ['Demo Tap']);
    try {
      await page.goto('/' + lang + '/call/' + kids[0].id);
      await page.waitForTimeout(500);
      expect(await inViewport(page, '#call-btn'), 'call button fully visible without scrolling').toBe(true);
      fs.mkdirSync(SHOTS, { recursive: true });
      await page.screenshot({ path: SHOTS + '/callfix-' + tag(ti) + '-1-idle.png' });
      await tap(page, '#call-btn');
      const note = page.locator('#call-note');
      await expect.poll(async () => (await note.isVisible()) || (await page.locator('#santa-stage.live').count()) > 0 || (await page.locator('#santa-stage.ringing').count()) > 0, { timeout: 10000 }).toBe(true);
      await page.screenshot({ path: SHOTS + '/callfix-' + tag(ti) + '-2-after-tap.png' });
      if (await note.isVisible()) expect(await inViewport(page, '.cn-card'), 'message fully visible').toBe(true);
      if (await page.locator('#hang-btn').isVisible()) await tap(page, '#hang-btn');
    } finally { await cleanup(); }
  });

  test('a refusal from the real server (4th call of the day) shows the kind card, fully visible', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const { kids, cleanup } = await freshParent(page, ti, 'tap2', ['Demo Cap']);
    try {
      await page.goto('/' + lang + '/call/' + kids[0].id);
      const csrf = await csrfOf(page);
      for (let i = 0; i < 3; i++) {
        const s = await startCallApi(page, lang, kids[0].id, csrf);
        expect(s.status).toBe(200);
        expect(await endCallApi(page, s.json.call_id, csrf)).toBe(204);
      }
      await page.goto('/' + lang + '/call/' + kids[0].id);
      await page.waitForTimeout(400);
      await tap(page, '#call-btn');
      const note = page.locator('#call-note');
      await expect(note).toBeVisible({ timeout: 8000 });
      expect((await page.locator('#cn-text').innerText()).length).toBeGreaterThan(15);
      expect(await inViewport(page, '.cn-card'), 'message fully visible').toBe(true);
      expect(await inViewport(page, '#cn-ok'), 'OK button fully visible').toBe(true);
      fs.mkdirSync(SHOTS, { recursive: true });
      await page.screenshot({ path: SHOTS + '/callfix-' + tag(ti) + '-3-refused.png' });
      await page.click('#cn-ok');
      await expect(note).toBeHidden();
      await expect(page.locator('#call-btn')).toBeEnabled();
    } finally { await cleanup(); }
  });
});
