import { test, expect, ANON, hostInfo, openMenu, expectLanguage, mainText, cyrillicShare } from './helpers';

test.use({ storageState: ANON });

test.describe('[language] hamburger menu switches et / en / ru', () => {
  test('menu offers all three languages and each switch changes the content', async ({ page }, ti) => {
    const { lang: start } = hostInfo(ti);
    await page.goto(`/${start}/`);
    const seen: Record<string, { cta: string; text: string }> = {};
    for (const target of ['ru', 'et', 'en']) {
      await openMenu(page);
      for (const l of ['et', 'ru', 'en']) await expect(page.locator(`#menu-panel .langs a[hreflang=${l}]`)).toBeVisible();
      await Promise.all([page.waitForURL(new RegExp(`/${target}/`)), page.locator(`#menu-panel .langs a[hreflang=${target}]`).click()]);
      await expect(page.locator('html')).toHaveAttribute('lang', target);
      await expect(page.locator(`#menu-panel .langs a[hreflang=${target}]`)).toHaveAttribute('aria-current', 'true');
      const text = await mainText(page);
      expectLanguage(text, target);
      seen[target] = { cta: (await page.locator('.callbtn').first().innerText()).trim(), text };
    }
    // the three translations really differ
    expect(new Set(Object.values(seen).map(s => s.cta)).size, 'call-to-action differs per language').toBe(3);
    expect(new Set(Object.values(seen).map(s => s.text)).size).toBe(3);
  });

  for (const l of ['et', 'ru', 'en']) {
    test(`/${l}/ pages are fully in ${l}: menu, home, FAQ, story`, async ({ page }) => {
      for (const p of ['/', '/faq', '/story', '/letter']) {
        const r = await page.goto(`/${l}${p}`);
        expect(r!.status(), p).toBe(200);
        await expect(page.locator('html')).toHaveAttribute('lang', l);
        expectLanguage(await mainText(page), l);
      }
      await page.goto(`/${l}/`);
      await openMenu(page);
      const items = await page.locator('#menu-panel nav a, #menu-panel .legal-links a').evaluateAll(as => as.map(a => ({ href: (a as HTMLAnchorElement).getAttribute('href')!, text: a.textContent!.trim() })));
      expect(items.length, 'parents link plus legal links').toBeGreaterThan(2);
      for (const it of items) expect(it.href, 'menu link keeps the language').toMatch(new RegExp(`^/${l}/`));
      const navText = items.map(i => i.text).join(' ');
      if (l === 'ru') expect(cyrillicShare(navText)).toBeGreaterThan(0.5);
      else expect(cyrillicShare(navText)).toBeLessThan(0.05);
    });
  }

  test('language stays when following menu links, and ?lang= switches', async ({ page }) => {
    await page.goto('/ru/');
    await openMenu(page);
    await page.locator('#menu-panel .legal-links a').first().click();
    await expect(page).toHaveURL(/\/ru\//);
    await expect(page.locator('html')).toHaveAttribute('lang', 'ru');
    await page.goto('/et/faq?lang=en');
    await expect(page).toHaveURL(/\/en\/faq/);
    await expect(page.locator('html')).toHaveAttribute('lang', 'en');
  });

  test('hreflang alternates and canonical point at the right host', async ({ page }, ti) => {
    const { hostname: host } = hostInfo(ti);
    await page.goto('/ru/');
    const hrefs = await page.locator('link[rel=alternate][hreflang]').evaluateAll(ls => ls.map(l => [l.getAttribute('hreflang'), l.getAttribute('href')]));
    const map = Object.fromEntries(hrefs as [string, string][]);
    for (const l of ['et', 'ru', 'en']) expect(map[l]).toContain(`${host}/${l}/`);
    expect(await page.locator('link[rel=canonical]').getAttribute('href')).toContain(`${host}/ru/`);
  });
});
