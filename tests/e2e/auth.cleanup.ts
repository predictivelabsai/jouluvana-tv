import { test as teardown } from '@playwright/test';
import * as fs from 'fs';
import { DEMO_PASSWORD, deleteAccount, hostInfo, login, stateKey } from './helpers';

// Deletes the shared demo parent (and its children, calls, wishes) after the run.
teardown('delete demo parent', async ({ page }, ti) => {
  const m = hostInfo(ti);
  const file = `.auth/${stateKey(m)}.meta.json`;
  if (!fs.existsSync(file)) return;
  const demo = JSON.parse(fs.readFileSync(file, 'utf8'));
  await login(page, m.lang, demo.email, demo.password || DEMO_PASSWORD);
  await deleteAccount(page, m.lang, demo.password || DEMO_PASSWORD);
  fs.unlinkSync(file);
  fs.unlinkSync(`.auth/${stateKey(m)}.json`);
});
