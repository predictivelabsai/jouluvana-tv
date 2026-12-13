import { test, expect, hostInfo, loadDemo, openParents, csrfOf, startCallApi, turnApi, endCallApi, isMobile, isStaging, cyrillicShare } from './helpers';

// Staging runs calls in "mock" mode (no LiveAvatar key): free, text-only, but the same start/turn/end/transcript/wish code.
// Production only runs the one real call below, and only with E2E_REAL_CALL=1.

const WISH: Record<string, { text: string; word: RegExp }> = {
  et: { text: 'Ma tahan jõuluvanalt punast jalgratast', word: /jalgratas|jalgratast|ratas/i },
  en: { text: 'I would like a red bicycle for Christmas', word: /bicycle|bike/i },
  ru: { text: 'Я хочу красный велосипед на Рождество', word: /велосипед/i },
};

test.describe('[call] call start, turn, end, transcript, wishes and gifts', () => {
  test.beforeEach(({}, ti) => { test.skip(!isStaging(ti) || isMobile(ti), 'real calls cost credits: staging (mock mode), desktop only'); });

  for (const callLang of ['host', 'ru']) {
    test('a child call (' + callLang + ') starts, talks, ends; transcript, wish and gift links appear for the parent', async ({ page }, ti) => {
      const m = hostInfo(ti);
      const lang = callLang === 'host' ? m.lang : 'ru';
      const demo = loadDemo(ti);
      const kid = callLang === 'host' ? demo.kids[0] : demo.kids[1];
      await page.goto('/' + lang + '/call/' + kid.id);
      const csrf = await csrfOf(page);
      const start = await startCallApi(page, lang, kid.id, csrf);
      expect(start.status, JSON.stringify(start.json)).toBe(200);
      expect(start.json.call_id).toBeTruthy();
      expect(['mock', 'lite', 'full']).toContain(start.json.mode);
      const id = start.json.call_id as string;

      const t1 = await turnApi(page, id, WISH[lang].text, csrf);
      expect(t1.status, JSON.stringify(t1.json)).toBe(200);
      const reply: string = t1.json.reply;
      expect(reply.length, 'Santa answered').toBeGreaterThan(5);
      if (lang === 'ru') expect(cyrillicShare(reply), 'Santa answers in Russian').toBeGreaterThan(0.5);
      else expect(cyrillicShare(reply), 'Santa answers in ' + lang).toBeLessThan(0.1);
      expect(reply).not.toMatch(/https?:|@|\*\*|^- /m);
      expect(reply.split(/[.!?]+/).filter(s => s.trim()).length, 'short answer').toBeLessThanOrEqual(6);

      const t2 = await turnApi(page, id, lang === 'ru' ? 'Спасибо, Дед Мороз!' : lang === 'et' ? 'Aitäh, jõuluvana!' : 'Thank you, Santa!', csrf);
      expect(t2.status).toBe(200);
      expect(await endCallApi(page, id, csrf)).toBe(204);
      const after = await turnApi(page, id, 'hello again', csrf);
      expect(after.status, 'a call that has ended accepts no more turns').toBe(409);

      // parent side
      await openParents(page, lang, demo.password, '/parents/calls');
      const row = page.locator('.crow').filter({ has: page.locator('a[href$="/parents/call/' + id + '"]') });
      await expect(row).toHaveCount(1);
      await row.locator('a.btn').click();
      const lines = page.locator('.chat li');
      expect(await lines.count(), 'greeting + 2 child + 2 Santa lines').toBeGreaterThanOrEqual(5);
      await expect(page.locator('.chat')).toContainText(WISH[lang].text.slice(0, 18));
      // order: Santa greets first, child lines appear before the Santa answer to them
      const texts = await lines.allInnerTexts();
      const iChild = texts.findIndex(t => t.includes(WISH[lang].text.slice(0, 18)));
      expect(iChild).toBeGreaterThan(0);
      expect(texts[iChild + 1], 'Santa answer follows the child line').toContain(reply.slice(0, 20));

      // wish -> gifts
      await expect.poll(async () => {
        await openParents(page, lang, demo.password, '/parents/gifts');
        return await page.locator('.wishtext').filter({ hasText: WISH[lang].word }).count();
      }, { timeout: 25_000, intervals: [2000], message: 'wish saved from the call' }).toBeGreaterThan(0);
      const gift = page.locator('.wish', { has: page.locator('.wishtext', { hasText: WISH[lang].word }) }).first();
      await expect(gift.locator('a.buy').first()).toBeVisible();
      const href = await gift.locator('a.buy').first().getAttribute('href');
      expect(href).toMatch(/^https:\/\//);
      expect(href).toContain('hl=' + lang);
    });
  }

  test('personal details in a child line are redacted before they are stored', async ({ page }, ti) => {
    const m = hostInfo(ti);
    const demo = loadDemo(ti);
    const kid = demo.kids[0];
    await page.goto('/' + m.lang + '/call/' + kid.id);
    const csrf = await csrfOf(page);
    const start = await startCallApi(page, m.lang, kid.id, csrf);
    if (start.status === 409) test.skip(true, 'per-child daily cap reached by the earlier flow test: ' + JSON.stringify(start.json));
    expect(start.status).toBe(200);
    const id = start.json.call_id;
    const t = await turnApi(page, id, 'my phone is +372 5555 1234 and mail is kid@example.com', csrf);
    expect(t.status).toBe(200);
    await endCallApi(page, id, csrf);
    await openParents(page, m.lang, demo.password, '/parents/call/' + id);
    const txt = await page.locator('.chat').innerText();
    expect(txt).not.toContain('5555 1234');
    expect(txt).not.toContain('kid@example.com');
  });
});

test.describe('[call] production real call (one call under 20 s, only with E2E_REAL_CALL=1)', () => {
  test('real LiveAvatar call: video live, one typed turn answered, hang up', async ({ page }, ti) => {
    const m = hostInfo(ti);
    test.skip(isStaging(ti) || isMobile(ti) || m.host !== 'jouluvana.tv' || process.env.E2E_REAL_CALL !== '1', 'costs credits: set E2E_REAL_CALL=1 on prod');
    test.setTimeout(60_000);
    const demo = loadDemo(ti);
    await page.goto('/' + m.lang + '/');
    await page.locator('.kid', { hasText: demo.kids[0].name }).click();
    await page.waitForURL('**/call/*');
    const t0 = Date.now();
    await page.click('#call-btn');
    await expect.poll(() => page.evaluate(() => { const v = document.getElementById('santa-video') as HTMLVideoElement; return !!(v && v.videoWidth > 0 && !v.paused); }), { timeout: 10_000 }).toBe(true);
    // hands-free: the fake microphone opens by itself; no button is pressed to talk
    await expect(page.locator('#mute-btn')).toHaveCount(0);
    await expect.poll(() => page.locator('#call-lines li').count(), { timeout: 12000 }).toBeGreaterThanOrEqual(2);
    await Promise.all([page.waitForURL(u => !/\/call\//.test(u.pathname)), page.click('#hang-btn')]);
    expect(Date.now() - t0, 'whole call under 20 s').toBeLessThan(20_000);
  });
});
