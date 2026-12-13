// Usage: node summarize.mjs results.json [more.json ...] [--failures]
// Prints pass/fail counts per area and per domain/device from Playwright's JSON report.
import fs from 'fs';
const files = process.argv.slice(2).filter(a => !a.startsWith('--'));
if (!files.length) files.push('results.json');
const showFail = process.argv.includes('--failures');
const rows = [];
function walk(suite, file) {
  for (const s of suite.suites || []) walk(s, s.file || file);
  for (const sp of suite.specs || []) {
    for (const t of sp.tests) {
      const last = t.results[t.results.length - 1];
      const status = t.status; // expected | unexpected | flaky | skipped
      const area = ((sp.file || file || '').match(/^(\d\d)-([a-z-]+)/) || [])[0] || sp.file;
      rows.push({
        project: t.projectName, area, title: sp.title, status,
        err: last && last.error ? (last.error.message || '').replace(/\u001b\[[0-9;]*m/g, '').split('\n').slice(0, 3).join(' | ').slice(0, 260) : '',
      });
    }
  }
}
for (const f of files) for (const s of JSON.parse(fs.readFileSync(f, 'utf8')).suites) walk(s, s.file);
const bad = r => r.status === 'unexpected';
const isSetup = r => /:(setup|cleanup)$/.test(r.project);
const proj = r => r.project;
const by = {};
for (const r of rows) {
  if (/:(setup|cleanup)$/.test(r.project)) continue;
  const k = r.area + ' | ' + proj(r);
  by[k] = by[k] || { pass: 0, fail: 0, flaky: 0, skip: 0 };
  if (bad(r)) by[k].fail++; else if (r.status === 'flaky') by[k].flaky++; else if (r.status === 'skipped') by[k].skip++; else by[k].pass++;
}
console.log('area | project | pass fail flaky skip');
for (const k of Object.keys(by).sort()) { const v = by[k]; console.log(k, '|', v.pass, v.fail, v.flaky, v.skip); }
const tot = rows.filter(r => !/:(setup|cleanup)$/.test(r.project));
console.log('TOTAL', tot.length, 'pass', tot.filter(r => r.status === 'expected').length, 'fail', tot.filter(bad).length, 'flaky', tot.filter(r => r.status === 'flaky').length, 'skipped', tot.filter(r => r.status === 'skipped').length);
if (showFail) for (const r of rows.filter(r => bad(r) || r.status === 'flaky')) console.log(r.status === 'flaky' ? 'FLAKY' : 'FAIL', r.project, '::', r.title, '::', r.err);
