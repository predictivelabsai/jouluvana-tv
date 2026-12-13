import { test, expect, hostInfo, ANON, register, deleteAccount, demoEmail, kidIds } from './helpers';

const FOOT: Record<string, string[]> = {
  et: ['Töötab Mistral AI toel – Euroopa suveräänse jõuluvana jõud', 'Hääl: Jutusta', 'Kasutustingimused', 'Privaatsuspoliitika', 'Küpsiste poliitika', 'Sõsarkanal: Tehisaru.tv – AI-uudiste TV (beeta)'],
  en: ['Powered by Mistral AI – powering European Sovereign Santa', 'Voice: Jutusta', 'Terms and conditions', 'Privacy policy', 'Cookie policy', 'Sister channel: Tehisaru.tv'],
  ru: ['Работает на Mistral AI', 'Голос: Jutusta', 'Условия использования', 'Политика конфиденциальности', 'Политика cookie', 'Сестринский канал: Tehisaru.tv'],
};

test.describe('[landing-footer] full site footer on the logged-out landing page', () => {
  test.use({ storageState: ANON });
  test('logged-out landing shows the full footer in et, en and ru, with same-language legal links', async ({ page }) => {
    for (const l of ['et', 'en', 'ru']) {
      const r = await page.goto('/' + l + '/');
      expect(r!.status()).toBe(200);
      const footer = page.locator('footer.colophon');
      await expect(footer).toHaveCount(1);
      const text = await footer.innerText();
      for (const s of FOOT[l]) expect(text, '/' + l + '/ footer has "' + s + '"').toContain(s);
      expect(text).toContain('Predictive Labs OÜ');
      await expect(footer.locator('a[href^="https://jutusta.ee"]')).toHaveCount(1);
      await expect(footer.locator('a[href="https://mistral.ai"][target=_blank][rel~=noopener]')).toHaveText('Mistral AI');
      await expect(footer.locator('a[href="https://predictivelabs.ee"][target=_blank][rel~=noopener]')).toHaveText('Predictive Labs OÜ');
      for (const s of ['terms', 'privacy', 'cookies']) await expect(footer.locator('a[href="/' + l + '/' + s + '"]')).toHaveCount(1);
      await expect(footer.locator('a[href="https://tehisaru.tv/uudised"]')).toHaveCount(1);
      // Tehisaru only inside the footer
      await expect(page.locator('a[href*="tehisaru.tv"]')).toHaveCount(1);
    }
  });
  test('footer sits below the first screen: Santa and the call button stay above the fold', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    await page.goto('/' + lang + '/');
    const vh = page.viewportSize()!.height;
    const cb = (await page.locator('.callbtn').first().boundingBox())!;
    expect(cb.y + cb.height, 'call button above the fold').toBeLessThanOrEqual(vh);
    const fb = (await page.locator('footer.colophon').boundingBox())!;
    expect(fb.y, 'footer starts at or below the bottom of the first screen').toBeGreaterThanOrEqual(vh - 1);
  });
});

test.describe('[age] adults can be added as callers (age 1–120)', () => {
  test.skip(() => (process.env.E2E_TARGET || 'prod') !== 'staging', 'creates a demo parent: staging only');
  test.use({ storageState: ANON });
  test('adding a caller aged 40 and editing to 75 succeed; 121 is refused', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    await register(page, lang, demoEmail('adult'));
    try {
      const add = 'form[action$="/parents/child"]';
      await expect(page.locator(add + ' input[name=age]')).toHaveAttribute('max', '120');
      await page.fill(add + ' input[name=name]', 'DemoAdult');
      await page.fill(add + ' input[name=age]', '40');
      await page.check(add + ' input[name=consent]');
      await Promise.all([page.waitForURL(/\/parents/), page.click(add + ' button[type=submit]')]);
      await expect(page.locator('.kcard', { hasText: 'DemoAdult' })).toContainText('40');
      const kids = await kidIds(page, lang);
      const id = kids.find(k => k.name === 'DemoAdult')!.id;
      await page.goto('/' + lang + '/parents/child/' + id);
      const editAge = page.locator('form[action$="/child/' + id + '/edit"] input[name=age]');
      await expect(editAge).toHaveAttribute('max', '120');
      await editAge.fill('75');
      await Promise.all([page.waitForLoadState('load'), page.click('form[action$="/child/' + id + '/edit"] button[type=submit]')]);
      await page.goto('/' + lang + '/parents');
      await expect(page.locator('.kcard', { hasText: 'DemoAdult' })).toContainText('75');
      // server-side: 121 is refused even if the browser check is bypassed
      const csrf = await page.locator(add + ' input[name=csrf]').inputValue();
      const res = await page.request.post('/' + lang + '/parents/child', { form: { csrf, name: 'DemoOld', age: '121', language: lang, consent: 'yes' }, maxRedirects: 0 });
      expect(res.status()).toBeGreaterThanOrEqual(300);
      await page.goto('/' + lang + '/parents');
      await expect(page.locator('.kcard', { hasText: 'DemoOld' })).toHaveCount(0);
    } finally {
      await deleteAccount(page, lang);
    }
  });
});
