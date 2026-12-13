import { test as setup, expect } from '@playwright/test';
import * as fs from 'fs';
import { DEMO_PASSWORD, addChild, demoEmail, hostInfo, kidIds, register, stateKey } from './helpers';

// One shared demo parent per host with two demo children, so the home page shows names to tap.
setup('create demo parent and children', async ({ page, context }, ti) => {
  const m = hostInfo(ti);
  fs.mkdirSync('.auth', { recursive: true });
  const email = demoEmail(m.host.split('.')[0]);
  await register(page, m.lang, email);
  await addChild(page, m.lang, 'Demo Mari', '5', m.lang);
  await addChild(page, m.lang, 'Demo Karl', '7', m.lang);
  const kids = await kidIds(page, m.lang);
  expect(kids.length).toBe(2);
  // Signed-in device without the parents'-area unlock, like a family tablet.
  const state = await context.storageState();
  state.cookies = state.cookies.filter(c => c.name !== 'jv_unlock');
  fs.writeFileSync(`.auth/${stateKey(m)}.json`, JSON.stringify(state));
  fs.writeFileSync(`.auth/${stateKey(m)}.meta.json`, JSON.stringify({ email, password: DEMO_PASSWORD, host: m.host, kids }));
});
