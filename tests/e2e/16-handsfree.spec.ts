import { test, expect, hostInfo, loadDemo } from './helpers';

// Hands-free calls: no mute / push-to-talk control on the kid call screen; the microphone is requested on the tap
// with echo cancellation, noise suppression and auto gain. All start requests are mocked: no call is created.

test.describe('[kid] hands-free call screen: no mute or push-to-talk button, microphone opens by itself', () => {
  for (const lang of ['et', 'en', 'ru']) {
    test('call screen in ' + lang + ' has only the call button and the subtitles toggle', async ({ page }, ti) => {
      const demo = loadDemo(ti);
      await page.goto('/' + lang + '/call/' + demo.kids[0].id);
      await expect(page.locator('#mute-btn')).toHaveCount(0);
      await expect(page.locator('#call-btn')).toBeVisible();
      await expect(page.locator('#cc-btn')).toBeVisible();
      await expect(page.locator('#type-btn')).toBeHidden();
      await expect(page.locator('#incall')).toBeHidden();
      const labels = (await page.locator('#call-screen button:visible').allInnerTexts()).join(' | ');
      expect(labels).not.toMatch(/Vaikselt|Räägi|Quiet|Talk|Тихо|Говори|mute|push/i);
    });
  }

  test('the tap opens the microphone with echo cancellation on, without waiting for any second button', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.addInitScript(() => {
      const md = navigator.mediaDevices as any; const orig = md.getUserMedia.bind(md);
      (window as any).__gum = [];
      md.getUserMedia = (c: any) => { (window as any).__gum.push(c); return orig(c); };
    });
    await page.route('**/call/*/start', r => r.fulfill({ status: 409, contentType: 'application/json', body: JSON.stringify({ error: 'e2e: no call started' }) }));
    await page.goto('/' + lang + '/call/' + demo.kids[0].id);
    await page.click('#call-btn');
    await expect.poll(() => page.evaluate(() => (window as any).__gum.length)).toBeGreaterThan(0);
    const c = await page.evaluate(() => (window as any).__gum[0]);
    expect(c.audio.echoCancellation).toBe(true);
    expect(c.audio.noiseSuppression).toBe(true);
    expect(c.audio.autoGainControl).toBe(true);
  });
  test('the microphone stream is still live when the call is ready (never stopped while the call is starting)', async ({ page }, ti) => {
    const { lang } = hostInfo(ti);
    const demo = loadDemo(ti);
    await page.addInitScript(() => {
      const md = navigator.mediaDevices as any; const orig = md.getUserMedia.bind(md);
      (window as any).__tracks = [];
      md.getUserMedia = async (c: any) => { const s = await orig(c); (window as any).__tracks.push(...s.getAudioTracks()); return s; };
    });
    // the start answer arrives after the microphone was granted; the live-info request then fails so the page cleans up later
    await page.route('**/call/*/start', async r => { await new Promise(res => setTimeout(res, 1200)); await r.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ call_id: 'e2e-mic', mode: 'lite', notice: '' }) }); });
    await page.route('**/api/calls/e2e-mic/live', async r => { await new Promise(res => setTimeout(res, 2500)); await r.fulfill({ status: 500, body: 'no' }); });
    await page.route('**/call/*/end', r => r.fulfill({ status: 204, body: '' }));
    await page.goto('/' + lang + '/call/' + demo.kids[0].id);
    await page.click('#call-btn');
    await page.waitForTimeout(2200); // start answered (1.2 s), live-info still pending
    const states = await page.evaluate(() => (window as any).__tracks.map((t: MediaStreamTrack) => t.readyState));
    expect(states.length).toBeGreaterThan(0);
    expect(states, 'the microphone track must still be live').toEqual(states.map(() => 'live'));
  });
});
