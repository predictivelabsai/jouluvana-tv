# Jõuluvana.tv — European Sovereign Santa

![Live video call with Santa on talktosanta.tv](media/santa-call-en.gif)

Video calls with Santa for children, run by their parents, in **13 languages**: Estonian, English, Finnish, Swedish, Danish, French, Lithuanian, Latvian, Italian, Spanish, Portuguese, German and Russian. Built and operated by **Predictive Labs OÜ** (Estonia), with a European LLM (Mistral AI) and Estonian speech technology (Jutusta) for the Estonian voice pipeline.

<details>
<summary>More previews: Parents Area and Estonian</summary>

**Parents Area (English)** — [talktosanta.tv](https://talktosanta.tv)

![Parents Area dashboard on talktosanta.tv](media/parents-area-en.gif)

**Live call with Jõuluvana (Estonian)** — [jouluvana.tv](https://jouluvana.tv)

![Live video call with Jõuluvana on jouluvana.tv](media/santa-call-et.gif)

**Vanemate ala (Estonian)** — [jouluvana.tv](https://jouluvana.tv)

![Vanemate ala on jouluvana.tv](media/parents-area-et.gif)

</details>

The program is a Go web server: one container, Coolify, environment variables only.

Without API keys the site still runs. Calls are text on the page, wishes are still saved, and nothing is charged.

## Live sites

| Language | Domain(s) | Santa |
|---|---|---|
| et | [jouluvana.tv](https://jouluvana.tv), [jouluvana.app](https://jouluvana.app) | Jõuluvana |
| en | [talktosanta.tv](https://talktosanta.tv) | Santa |
| fi | [joulupukki.app](https://joulupukki.app) | Joulupukki |
| fr | [perenoel.app](https://perenoel.app) | le Père Noël |
| sv | [jultomten.app](https://jultomten.app) | Jultomten |
| da | [julemanden.app](https://julemanden.app) | Julemanden |
| lt | [kaledusenelis.app](https://kaledusenelis.app) | Kalėdų Senelis |
| lv | [salavecis.app](https://salavecis.app) | Salavecis |
| it | [babbonatale.chat](https://babbonatale.chat) | Babbo Natale |
| es | [llamapapanoel.chat](https://llamapapanoel.chat) | Papá Noel |
| pt | [papainoel.chat](https://papainoel.chat), [painatal.chat](https://painatal.chat) | Papai Noel / Pai Natal |
| de | [weihnachtsmann.chat](https://weihnachtsmann.chat) | der Weihnachtsmann |
| ru | `/ru/` on any host (no separate domain) | Дед Мороз |

Domains, language switching and sign-in per domain: [docs/LANGUAGES.md](docs/LANGUAGES.md).

## Architecture

- **Backend:** one Go process (`net/http`, embedded templates, CSS, fonts and the LiveKit browser client). Details in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
- **LLM and moderation:** Mistral AI writes Santa's replies (`MISTRAL_MODEL`, default `mistral-small-latest`) and moderates the child's line and the reply (`mistral-moderation-2603`). Local rules always run as well: a word list, redaction of emails, phone numbers and Estonian personal codes, and fixed Santa lines for private-detail, distress and rule-breaking cases. Safety checks are in the child's language, with a local child helpline in care replies (Estonian uses Lasteabi 116 111).
- **Video avatar:** HeyGen LiveAvatar renders Santa. The server creates session tokens; the browser only receives a LiveKit client token.
  - **LITE mode** (Estonian, and English when Jutusta is configured): the browser microphone goes through the server to Jutusta realtime speech-to-text, Mistral writes the reply, Jutusta streaming text-to-speech returns the audio, and the server sends it to the avatar.
  - **FULL mode** (Russian, Finnish, Swedish, Danish, French, Lithuanian, Latvian, Italian, Spanish, Portuguese, German): LiveAvatar does speech recognition and speech with its own multilingual voices, and asks this server for replies through `POST /api/llm/chat/completions`, which runs the same Santa brain and stores the transcript.
- **Speech, Estonian:** [Jutusta](https://jutusta.ee) STT and TTS (Estonian and English).
- **Database:** SQLite by default (pure Go), or Postgres when `DATABASE_URL` starts with `postgres://`.
- **Privacy:** raw microphone audio is never stored. Parents own the account; children never sign in.

## Run

```bash
cp .env.example .env
docker compose up --build
```

Open http://localhost:5032 . Localhost uses the Estonian brand and Estonian as the default language. A parent can register with email and password, add a child, consent, and hold a mock call.

To preview another host on the same process, send a `Host` header (or point DNS).

## Languages

The language is the first path segment: `/et/`, `/ru/`, `/en/`.

Order:

1. `?lang=et|ru|en` sets the `jv_lang` cookie and redirects to that prefix.
2. A `/{lang}/` URL is an explicit choice and refreshes the cookie.
3. A path with no language, including `/`, always uses the host default from `DOMAIN_DEFAULT_LANG`. The saved `jv_lang` cookie does not change it.
4. Otherwise the host default from `DOMAIN_DEFAULT_LANG` is used.
5. Unknown hosts use `LANG_FALLBACK` (English). `localhost` and `127.0.0.1` use Estonian unless you list them in `DOMAIN_DEFAULT_LANG`.

`www` follows the apex unless you set the www host yourself.

The menu is a hamburger on every width. Inside it: the pages, and Eesti / Русский / English.

## Brands

`DOMAIN_BRANDS` is `host:profile:Wordmark`, comma-separated.

- `ee` is the Estonian site: Jõuluvana, Korvatunturi, Estonian Christmas.
- `intl` is the international site: UK/US-neutral English, no Estonian-only dishes or “in Estonia” framing. The legal privacy page still names Predictive Labs OÜ.

`PUBLIC_HOSTS` is the allow-list for canonical URLs, Open Graph, hreflang and the sitemap. The apex is the canonical host when both apex and www are listed. A request host that is not trusted does not get written into links; `BASE_URL` is used instead.

Each host serves `/robots.txt` and `/sitemap.xml` for itself.

## Calls

The call uses the language of the page the parent is on.

- Estonian: LiveAvatar LITE. Browser mic audio goes to Jutusta realtime speech-to-text (`language_code=et`), Mistral writes the reply, Jutusta streaming TTS returns PCM 16-bit 24 kHz mono, and the server sends `agent.speak` / `agent.speak_end`. Barge-in sends `agent.interrupt` and a Jutusta `cancel` frame.
- English: the same LITE pipeline when Jutusta is configured, because Jutusta TTS and STT both include English. If Jutusta is missing and LiveAvatar can reach this site, English uses FULL mode.
- Russian: Jutusta’s speech synthesis does not offer Russian (models are Estonian, English and Finnish). FULL mode runs LiveAvatar’s own speech, with Mistral behind `POST /api/llm/chat/completions`.

Session tokens are created on the server. The browser receives a LiveKit client token only. `LIVEAVATAR_SANDBOX=1` (the default) uses the Wayne test avatar and does not spend credits. Set it to `0` for Santa Fireplace Front (`1c690fe7-23e0-49f9-bfba-14344450285b`).

`JUTUSTA_VOICE_ID` defaults to `tanel`, the stock male conversational preset also used by tehisaru-tv and valimised-tv.

Missing keys degrade to a text call. Raw audio is never stored.

## Parents

Register with email and password, or request a magic link when SMTP is set. In development, with no SMTP, the link is shown once on the page. Add a child (first name, age, language), consent, start the call. The desk shows the transcript, an extracted wish list, and gift ideas. Gift URLs come only from `GIFT_AFFILIATE_URL_TEMPLATE` (`{query}`, `{lang}`, `{age}`), so a shop can be attached later. The child never sees those links.

Delete one child, or delete the whole account. Download a text export from the desk.

## Child view and parents' area

The child view is Santa and a call button. Children never sign in and see no parent content. A parent signs in once per device (a year); that only lets the device place calls. The parents' area (`/{lang}/parents`: children, call history with transcripts, wishes with gift ideas, settings) needs a fresh password or Google sign-in, stays open for 30 idle minutes, and locks again whenever the child view is opened. Every parent route and action is checked on the server: page loads redirect, other requests get 401.

## Google sign-in

Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` to show "Continue with Google" on sign-in and sign-up. Create an OAuth client of type *Web application* and add each domain's callback as an authorized redirect URI: `https://jouluvana.tv/auth/google/callback`, `https://www.jouluvana.tv/auth/google/callback`, `https://talktosanta.tv/auth/google/callback`, `https://www.talktosanta.tv/auth/google/callback`. No JavaScript origins are needed (server-side code flow with PKCE). A Google sign-in never merges into an existing password account on its own; connect Google from Settings while signed in.

Limits: `MAX_CALL_SECONDS` (default 300, and 60 while sandboxed), `MAX_CALLS_PER_CHILD_PER_DAY`, `GLOBAL_DAILY_MINUTES`, `MAX_CONCURRENT_CALLS`. The day boundary is Europe/Tallinn.

## Environment

See `.env.example`. The keys the brief names:

| Variable | Role |
|---|---|
| `LIVEAVATAR_API_KEY` | Session tokens. Never sent to the browser. |
| `JUTUSTA_API_KEY` | Header `xi-api-key` on the server only. |
| `JUTUSTA_VOICE_ID` | Preset voice, default `tanel`. |
| `MISTRAL_API_KEY` | Chat and moderation. |
| `MISTRAL_MODEL` | Default `mistral-small-latest`. |
| `DATABASE_URL` | Empty for SQLite in `DATA_DIR`. `postgres://` for Postgres. |
| `BASE_URL` | Fallback origin for links. |
| `DOMAIN_DEFAULT_LANG` | `host:et,host:en` |
| `DOMAIN_BRANDS` | `host:ee:Wordmark,host:intl:Wordmark` |
| `PUBLIC_HOSTS` | Canonical host allow-list. |
| `MAX_CALL_SECONDS` and the other limits | Cost caps. |

Also: `SESSION_SECRET`, `LLM_PROXY_SECRET`, `LIVEAVATAR_SANDBOX`, `CONTACT_EMAIL`, `GIFT_AFFILIATE_URL_TEMPLATE`, optional SMTP.

## Coolify

Same pattern as tehisaru-tv.

1. New resource from this Git repository, build pack Dockerfile.
2. Port `5032`. Health check `GET /healthz`.
3. Persistent volume mounted at `/data` (SQLite, unless you set `DATABASE_URL`).
4. Set `BASE_URL=https://jouluvana.tv`, `APP_ENV=production`, `SESSION_SECRET`, and the API keys.
5. Set `DOMAIN_DEFAULT_LANG`, `DOMAIN_BRANDS` and `PUBLIC_HOSTS` for every hostname this container should answer. Point both domains at the service.
6. Leave `LIVEAVATAR_SANDBOX=1` until a real Santa session is wanted, then set `0`.
7. Russian (and English without Jutusta) FULL mode needs LiveAvatar to reach `BASE_URL`. Use the public https origin, not localhost.
8. Optional deploy webhook, as on tehisaru-tv: `COOLIFY_TOKEN` and `COOLIFY_WEBHOOK_URL`.

## Tests

```bash
go test ./...
```

End-to-end tests and Santa conversation evals (the shipping gate): see [tests/README.md](tests/README.md). Short version: `cd tests/e2e && npm ci && E2E_TARGET=staging npm test`.


## License

This project is licensed under the [MIT License](LICENSE), Copyright (c) 2026 Predictive Labs OÜ.

## Third-party notices

The MIT license covers this repository's own code. Bundled third-party files keep their own licenses:

- **LiveKit client 2.9.9** (`internal/web/static/livekit-client.umd.min.js`), © LiveKit, Inc., licensed under the Apache License 2.0. https://github.com/livekit/client-sdk-js
- **Nunito** (The Nunito Project Authors), **Fredoka** (Milena Brandão, Hafontia), **Roboto** (Google) and **Fraunces** (The Fraunces Project Authors, bundled but currently unused), in `internal/web/static/fonts/`, each licensed under the SIL Open Font License 1.1. https://openfontlicense.org
- Go module dependencies (see `go.mod`) keep their own licenses.
