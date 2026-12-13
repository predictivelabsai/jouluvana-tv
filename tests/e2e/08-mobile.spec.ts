import { test, expect, ANON, hostInfo, isMobile, loadDemo, openMenu } from './helpers';

test.describe('[mobile] Santa above the fold, no sideways scroll, usable menu', () => {
  test.describe('logged out (the very first visit)', () => {
    test.use({ storageState: ANON });
    test('Santa is the first thing on screen, above the fold', async ({ page }, ti) => {
      const { lang } = hostInfo(ti);
      await page.goto(`/${lang}/`);
      const vh = page.viewportSize()!.height;
      const box = (await page.locator('.santa-img').first().boundingBox())!;
      expect(box.y, 'Santa starts near the top').toBeLessThan(vh * 0.35);
      const visible = Math.min(box.y + box.height, vh) - Math.max(box.y, 0);
      expect(visible / box.height, 'share of Santa visible without scrolling').toBeGreaterThan(0.8);
      await expect(page.locator('.callbtn').first()).toBeVisible();
      const cb = (await page.locator('.callbtn').first().boundingBox())!;
      expect(cb.y + cb.height, 'call button is above the fold').toBeLessThanOrEqual(vh);
      await page.screenshot({ path: ti.outputPath(`home-${lang}.png`) });
    });
    test('no horizontal overflow on home, FAQ, legal and sign-in pages', async ({ page }, ti) => {
      const { lang } = hostInfo(ti);
      for (const p of ['/', '/faq', '/privacy', '/terms', '/account/login', '/parents']) {
        await page.goto(`/${lang}${p}`);
        const over = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
        expect(over, p).toBeLessThanOrEqual(1);
      }
    });
    test('hamburger is a comfortable tap target and opens the language switcher', async ({ page }, ti) => {
      const { lang } = hostInfo(ti);
      await page.goto(`/${lang}/`);
      const b = (await page.locator('#site-menu > summary').boundingBox())!;
      expect(b.width).toBeGreaterThanOrEqual(40);
      expect(b.height).toBeGreaterThanOrEqual(40);
      await openMenu(page);
      for (const l of ['et', 'ru', 'en']) await expect(page.locator(`.langs a[hreflang=${l}]`)).toBeVisible();
      const pb = (await page.locator('#menu-panel').boundingBox())!;
      expect(pb.x + pb.width, 'menu panel fits the viewport').toBeLessThanOrEqual(page.viewportSize()!.width + 1);
    });
  });

  test('signed-in child home: Santa above the fold with the kids to tap', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    await page.goto(`/${lang}/`);
    const vh = page.viewportSize()!.height;
    const santa = (await page.locator('.santa-img').first().boundingBox())!;
    expect(santa.y).toBeLessThan(vh * 0.35);
    const kid = (await page.locator('.kid').first().boundingBox())!;
    expect(kid.y + kid.height, 'kid buttons visible without scrolling').toBeLessThanOrEqual(vh + 1);
    expect(kid.height, 'big tap target').toBeGreaterThanOrEqual(44);
    await page.screenshot({ path: ti.outputPath(`kids-home-${lang}.png`) });
  });

  test('call screen: Santa and the call button fit the screen', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.goto(`/${lang}/call/${demo.kids[0].id}`);
    const vh = page.viewportSize()!.height;
    const s = (await page.locator('#santa-stage').boundingBox())!;
    expect(s.y + s.height * 0.8).toBeLessThanOrEqual(vh);
    const c = (await page.locator('#call-btn').boundingBox())!;
    expect(c.y + c.height).toBeLessThanOrEqual(vh + 1);
    const over = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(over).toBeLessThanOrEqual(1);
    await page.screenshot({ path: ti.outputPath(`call-${lang}.png`) });
  });

  test('viewport really is the expected device class', async ({ page }, ti) => {
    const w = page.viewportSize()!.width;
    if (isMobile(ti)) expect(w).toBeLessThanOrEqual(430); else expect(w).toBeGreaterThanOrEqual(1024);
  });
});
