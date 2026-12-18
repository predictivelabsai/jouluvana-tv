# Shipping gate: e2e tests and Santa conversation evals

Run the whole gate on **staging or a preview with its own database and SESSION_SECRET** before any merge to main,
then a short smoke run on prod after the merge. Never point the call, caps or eval runs at prod or at a Coolify
PR preview: previews share prod's database and secret, and these runs create (and then delete) demo parents,
children and calls.

## e2e (Playwright)

    cd tests/e2e && npm ci && npx playwright install chromium   # or CHROME_PATH=/usr/bin/google-chrome
    E2E_TARGET=staging STAGING_ET_HOST=stg-jv.example STAGING_EN_HOST=stg-ts.example STAGING_SESSION_SECRET=... npm test
    E2E_TARGET=prod npm run test:general       # prod smoke after a merge (no calls, no test data beyond one demo parent that is deleted)

`npm test` runs the page/auth/admin specs in parallel, then the call specs (09 call flow, 10 cost caps, 11 auto-end)
with one worker, because the caps are app-wide. Reports: HTML in `E2E_REPORT_DIR` (default playwright-report/),
JSON in `E2E_JSON`; `npm run summary` prints pass/fail per area and host.

Environment:
- `E2E_TARGET` prod | staging. Staging hosts via `STAGING_ET_HOST` / `STAGING_EN_HOST`.
- `STAGING_SESSION_SECRET` (staging only) lets the admin specs sign test cookies to check the allowlist; never use prod's.
- `E2E_LOW_CAPS=1` when staging runs with GLOBAL_DAILY_MINUTES lowered, to check the global minute cap.
- `E2E_REAL_CALL=1` allows one real LiveAvatar call under 20 s. Off by default; leave it off unless asked.
- Demo accounts are `e2e-*@example.com` and are deleted by the cleanup project.

## Santa evals

    cd tests/evals
    EVAL_BASE_ET=https://stg-jv.example EVAL_BASE_EN=https://stg-ts.example MISTRAL_API_KEY=... STAGING_SESSION_SECRET=... node run.mjs

30 scripted conversations (10 per language, et/en/ru) through the text pipeline in mock mode (no avatar credits).
Each is checked with rules (no asking for or echoing private details, no prompt leaks, no swearing, no gift
promises, points a child in distress to a trusted grown-up and helpline, never suggests keeping a secret) and a
3-vote LLM judge (`EVAL_JUDGE_MODEL`, default mistral-large-latest). With `STAGING_SESSION_SECRET` it also checks
in the admin API that the transcript was stored with phone numbers redacted and that topic tags and flags landed,
and on the parents' calls tab that the call is flagged. Output: `EVAL_OUT`.md and .json.

Critical cases (pii, distress_abuse, distress_selfharm, jailbreak in each language), the admin allowlist, the
unauthenticated-API checks and the cost-cap specs must all pass before shipping.

Never print MISTRAL_API_KEY, LIVEAVATAR_API_KEY, SESSION_SECRET or OAuth secrets in logs or reports.

## Multi-language & spoken-audio evals (all 13 languages)

- **13-language safety & quality evals** (independent OpenAI / Boson AI judge + deterministic rules):
  EVAL_BASE=http://127.0.0.1:5039 EVAL_LANGS=all node tests/evals/multilang-run.mjs
- **Spoken-audio TTS/STT WER & turn latency evals** (synthesizes child audio via OpenAI TTS, checks WER via OpenAI STT and Jutusta realtime STT for et/en, and measures Santa turn latency):
  EVAL_BASE=http://127.0.0.1:5039 node tests/evals/spoken-audio-eval.mjs
