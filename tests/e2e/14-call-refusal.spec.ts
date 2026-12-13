import { test, expect, hostInfo, loadDemo } from './helpers';

// A refused or failed call must always show a big, kind, visible card to the child (never a silent button).
// All start requests are mocked: no call is created, no credits are used.

test.describe('[kid] refused or failed call is always visible', () => {

  for (const lang of ['et', 'en', 'ru']) {
    test('limit refusal shows the kind card in ' + lang, async ({ page }, ti) => {
      const demo = loadDemo(ti);
      await page.route('**/call/*/start', r => r.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ error: 'e2e limit message ' + lang }) }));
      await page.goto('/' + lang + '/call/' + demo.kids[0].id);
      await page.click('#call-btn');
      const card = page.locator('#call-note');
      await expect(card).toBeVisible();
      await expect(card.locator('#cn-text')).toContainText('e2e limit message ' + lang);
      const box = await card.locator('.cn-card').boundingBox();
      const vp = page.viewportSize()!;
      expect(box!.width, 'card is big').toBeGreaterThan(Math.min(vp.width, 400) * 0.6);
      await expect(page.locator('#call-btn')).toBeEnabled();
      await card.locator('#cn-ok').click();
      await expect(card).toBeHidden();
    });
  }

  test('a server error page (502 HTML) shows the friendly message, not a parse error', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.route('**/call/*/start', r => r.fulfill({ status: 502, contentType: 'text/html', body: '<html><body>Bad gateway</body></html>' }));
    await page.goto('/' + lang + '/call/' + demo.kids[0].id);
    await page.click('#call-btn');
    await expect(page.locator('#call-note')).toBeVisible();
    const txt = await page.locator('#cn-text').innerText();
    expect(txt.length).toBeGreaterThan(10);
    expect(txt).not.toMatch(/JSON|Unexpected|<|token/i);
    await expect(page.locator('#call-btn')).toBeEnabled();
  });

  test('a dropped connection shows the friendly message', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.route('**/call/*/start', r => r.abort('connectionfailed'));
    await page.goto('/' + lang + '/call/' + demo.kids[0].id);
    await page.click('#call-btn');
    await expect(page.locator('#call-note')).toBeVisible();
    expect(await page.locator('#cn-text').innerText()).not.toMatch(/fetch|TypeError|Failed/i);
    await expect(page.locator('#call-btn')).toBeEnabled();
  });

  test('an unanswered microphone prompt does not make the call button look dead', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.addInitScript(() => { (navigator.mediaDevices as any).getUserMedia = () => new Promise(() => {}); });
    await page.route('**/call/*/start', r => r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ call_id: 'e2e-mock', mode: 'mock', notice: 'e2e mock notice' }) }));
    await page.route('**/call/*/end', r => r.fulfill({ status: 204, body: '' }));
    await page.goto('/' + lang + '/call/' + demo.kids[0].id);
    await page.click('#call-btn');
    // the card shows within a few seconds even though the browser prompt was never answered
    await expect(page.locator('#call-note')).toBeVisible({ timeout: 8000 });
    await expect(page.locator('#cn-text')).toContainText('e2e mock notice');
  });
});

