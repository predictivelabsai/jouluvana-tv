# Architecture

Jõuluvana.tv is one Go process. Templates, CSS, fonts, locale files and the LiveKit browser client are embedded in the binary. SQLite is the default database (pure Go, `CGO_ENABLED=0`). `DATABASE_URL` starting with `postgres://` uses Postgres instead. Coolify builds the Dockerfile, mounts `/data`, and publishes every public hostname through its Traefik reverse proxy onto port `5032`.

The same process serves 13 languages (`et`, `en`, `fi`, `sv`, `da`, `fr`, `lt`, `lv`, `it`, `es`, `pt`, `de`, `ru`) on native domains. Live calls use Mistral AI only (`MISTRAL_MODEL`, default `mistral-small-latest`, plus `mistral-moderation-2603`). Estonian runs LiveAvatar **LITE** with Jutusta speech. The other 12 languages run LiveAvatar **FULL** and ask this server for replies through `POST /api/llm/chat/completions`.

The public methodology page (`/{lang}/methodology`) shows a shorter version of the live-call diagram. This document is the operator view: hosts, routing, both call modes, Google SSO, storage and deployment.

## System and domains

One container answers every hostname. `DOMAIN_DEFAULT_LANG`, `DOMAIN_BRANDS`, `PUBLIC_HOSTS` and `LANG_HOME` are read at startup. No international hostname is compiled in. A missing map falls back to `jouluvana.tv` as the Estonian brand.

| Language | Home domain | Call mode (public `BASE_URL`) |
|---|---|---|
| `et` | `jouluvana.tv` (`jouluvana.app` is a second Estonian host) | LITE (Jutusta STT/TTS) |
| `en` | `talktosanta.tv` | FULL (British English voice `Daniel`) |
| `fi` | `joulupukki.app` | FULL |
| `sv` | `jultomten.app` | FULL |
| `da` | `julemanden.app` | FULL |
| `fr` | `perenoel.app` | FULL |
| `lt` | `kaledusenelis.app` | FULL (`multi`, LiveAvatar has no `lt` code) |
| `lv` | `salavecis.app` | FULL (`multi`, LiveAvatar has no `lv` code) |
| `it` | `babbonatale.chat` | FULL |
| `es` | `llamapapanoel.chat` | FULL |
| `pt` | `papainoel.chat` (`painatal.chat` is a second Portuguese host) | FULL |
| `de` | `weihnachtsmann.chat` | FULL |
| `ru` | none: `/ru/` on any host | FULL |

```mermaid
flowchart TB
    subgraph hosts["Public hosts, one Go process"]
        EE["Estonian hosts<br/>jouluvana.tv, jouluvana.app<br/>default et, LITE calls"]
        EN["talktosanta.tv<br/>default en, FULL calls<br/>Google callback host"]
        NB["Nordic and Baltic hosts<br/>fi sv da lt lv<br/>FULL calls"]
        WE["Western European hosts<br/>fr it es pt de<br/>FULL calls"]
        RU["/ru/ on any host<br/>no separate domain, FULL calls"]
    end

    EE --> APP["Go server :5032<br/>templates, auth, calls, /api/llm"]
    EN --> APP
    NB --> APP
    WE --> APP
    RU --> APP

    APP --> DB[("SQLite on /data<br/>or Postgres via DATABASE_URL")]
    APP --> MIS["Mistral AI<br/>chat + mistral-moderation-2603"]
    APP --> JT["Jutusta<br/>Estonian STT and TTS"]
    APP --> LA["HeyGen LiveAvatar<br/>LITE command socket or FULL agent"]
    APP --> GG["Google OAuth<br/>callback on talktosanta.tv"]
```

`ee` and `intl` are copy profiles, not countries guessed from the IP. `intl` pages do not describe Estonian Christmas foods or assume the family lives in Estonia. The privacy page on both profiles names Predictive Labs OÜ as controller.

Canonical URLs, Open Graph, hreflang (all 13 languages plus `x-default`) and `/sitemap.xml` use each language's `LANG_HOME` domain when the request host is in `PUBLIC_HOSTS`. The apex is preferred over `www`. Hosts that are not trusted never appear in absolute links; `BASE_URL` is used.

The header shows only the wordmark and a hamburger. The panel holds the navigation and the 13 language names. It is the menu at every viewport width. On a public host, a language with a `LANG_HOME` entry leaves for that domain and keeps the `/{lang}/…` path. Staging, PR previews and localhost switch by path on the same host. `ru` has no domain and stays a path.

## Hosts and language

The language is the first path segment: `/et/`, `/en/`, `/fi/`, and so on for every code in `internal/langs`.

For a request:

1. `?lang=` if it is one of the 13 site languages wins, sets cookie `jv_lang`, and redirects onto `/{lang}/…`.
2. A path that already starts with `/{lang}/` is the language, and refreshes the cookie. A different valid `?lang=` still redirects.
3. A path with no language always uses `Sites.Language(host)`, whatever the `jv_lang` cookie or `Accept-Language` says. The root redirect is `Cache-Control: no-store` and drops a leftover `jv_lang` cookie so an old value cannot move `/`.
4. `Sites.Language(host)` uses `DOMAIN_DEFAULT_LANG`. `www` copies the apex when the www host was not set. `localhost` and `127.0.0.1` use Estonian. Any other unknown host uses `LANG_FALLBACK` (English).

There is no geo, IP, browser or cookie redirect on `/`. The `/xx/` paths keep working on every domain as a backup.

```mermaid
flowchart TD
    REQ["Incoming request"] --> Q{"Path starts with /lang/?"}
    Q -->|yes| LANGQ{"?lang= is a different site language?"}
    LANGQ -->|yes| REDIR["Set jv_lang and redirect to /that-lang/…"]
    LANGQ -->|no| USEPATH["Use the path language and refresh jv_lang"]
    Q -->|no| BAREQ{"?lang= is a site language?"}
    BAREQ -->|yes| REDIR
    BAREQ -->|no| HOST["Use Sites.Language of the Host header"]
    HOST --> ROOT["Redirect to /host-default/…<br/>drop leftover jv_lang"]
    USEPATH --> PAGE["Render the page in that language"]
    REDIR --> PAGE
    ROOT --> PAGE
```

## Deployment

Coolify runs the Dockerfile as one resource. Traefik terminates TLS and routes every attached hostname to the container. `GET /healthz` is the health check. SQLite lives on the `/data` volume unless `DATABASE_URL` points at Postgres. Secrets stay in Coolify environment variables; they are never sent to the browser.

FULL mode needs a public `BASE_URL` so LiveAvatar can reach `POST /api/llm/chat/completions`. Localhost cannot do that, so those calls stay text (`mock`) unless English falls back to LITE.

```mermaid
flowchart LR
    DNS["DNS for every public host"] --> TR["Coolify Traefik<br/>TLS termination and Host routing"]
    TR --> WEB["jouluvana-web container<br/>PORT 5032"]
    WEB --> VOL["/data volume<br/>SQLite, or llm_proxy_secret"]
    WEB --> PG[("Optional Postgres<br/>DATABASE_URL=postgres://…")]
    WEB --> EXT["Mistral, Jutusta, LiveAvatar, Google, SMTP"]
    LAFULL["LiveAvatar FULL agent"] -->|"POST /api/llm/chat/completions<br/>Bearer LLM_PROXY_SECRET"| TR
```

## Call pipeline

The parent starts the call. The language is the language of the page, not a hidden default. Consent is stored before the first call. Raw microphone audio is forwarded and never written to disk.

Mode selection (`chooseMode`):

- **Estonian (`et`)**: LITE when both LiveAvatar and Jutusta keys are set. LiveAvatar does not speak Estonian, so Jutusta must do STT and TTS.
- **English (`en`) on a public `BASE_URL`**: FULL, with LiveAvatar STT and the British English voice `Daniel` (`LIVEAVATAR_VOICE_ID_EN`). On localhost, English falls back to LITE when Jutusta is configured.
- **The other 11 languages** (`fi`, `sv`, `da`, `fr`, `lt`, `lv`, `it`, `es`, `pt`, `de`, `ru`): FULL when LiveAvatar is configured and `BASE_URL` is public. Jutusta is not used.
- Missing keys, a private `BASE_URL` on a FULL language, or a provider error: `mock`. The greeting and replies are still stored, and the page shows text.

`LIVEAVATAR_SANDBOX=1` sends `is_sandbox: true` and the sandbox avatar `dd73ea75-1218-4ef3-92ce-606d5f7fbc0a` (Wayne). Production Santa is the stock avatar Santa Fireplace Front, `1c690fe7-23e0-49f9-bfba-14344450285b`. The LITE command socket (`ws_url`) stays on the server. The browser only gets `livekit_url` and `livekit_client_token` when a session actually starts.

`JUTUSTA_VOICE_ID` defaults to `tanel` (male, conversational), the same preset id tehisaru-tv and valimised-tv use.

```mermaid
flowchart TB
    START["Parent starts a call<br/>page language + stored consent"] --> MODE{"chooseMode"}
    MODE -->|"et, keys present"| LITE["LITE"]
    MODE -->|"en on localhost with Jutusta"| LITE
    MODE -->|"en, fi, sv, da, fr, lt, lv, it, es, pt, de, ru<br/>public BASE_URL"| FULL["FULL"]
    MODE -->|"missing keys or private BASE_URL"| MOCK["mock: text on the page"]

    LITE --> L1["Browser mic PCM 16 kHz<br/>to server WebSocket"]
    L1 --> L2["Jutusta realtime STT"]
    L2 --> BRAIN["Santa brain<br/>local guards + Mistral"]
    BRAIN --> L3["Jutusta streaming TTS<br/>PCM s16le 24 kHz"]
    L3 --> L4["LiveAvatar LITE<br/>agent.speak / agent.speak_end"]
    L4 --> VIEW["Browser LiveKit video + subtitles"]

    FULL --> F1["Browser mic to LiveAvatar over LiveKit"]
    F1 --> F2["LiveAvatar STT"]
    F2 --> F3["POST /api/llm/chat/completions<br/>Bearer LLM_PROXY_SECRET"]
    F3 --> BRAIN
    BRAIN --> F4["LiveAvatar TTS and WebRTC video"]
    F4 --> VIEW

    MOCK --> BRAIN
    BRAIN --> TEXT["Transcript lines on the page"]
```

### Estonian LITE sequence

The browser sends microphone chunks to this server. The server talks to Jutusta and to the LiveAvatar command socket. Barge-in sends `agent.interrupt` and a Jutusta `{"cancel": true}` frame.

```mermaid
sequenceDiagram
    autonumber
    participant Child as Child browser
    participant Go as Go server
    participant JT as Jutusta
    participant Brain as Santa brain
    participant LA as LiveAvatar LITE

    Child->>Go: Start call after parent consent
    Go->>LA: Mint LITE session token
    LA-->>Go: ws_url stays on the server
    Go-->>Child: livekit_url and livekit_client_token
    Child->>Go: WebSocket /api/calls/id/ws
    Go->>JT: Open realtime STT language_code=et
    Child->>Go: PCM 16 kHz microphone chunks
    Go->>JT: Forward audio, never write to disk
    JT-->>Go: Committed child transcript
    Go->>Brain: Redact, local guards, Mistral chat and moderation
    Brain-->>Go: Santa reply
    Go->>JT: Streaming TTS voice tanel
    JT-->>Go: PCM s16le 24 kHz, about 1 s chunks
    Go->>LA: agent.speak then agent.speak_end
    LA-->>Child: WebRTC video and audio
    Child->>Go: barge_in
    Go->>LA: agent.interrupt
    Go->>JT: cancel TTS
```

### 12-language FULL sequence

LiveAvatar owns recognition and speech. It calls this server as an OpenAI-compatible LLM. The proxy secret is `LLM_PROXY_SECRET` (or a generated file under `/data`). It is not the Mistral key. The handler matches the open FULL call, runs the same Santa brain, stores the redacted transcript, and returns the reply. Wish extraction currently runs on `Turn` (LITE, mock and typed lines), which FULL microphone turns do not use.

```mermaid
sequenceDiagram
    autonumber
    participant Child as Child browser
    participant Go as Go server
    participant LA as LiveAvatar FULL
    participant Brain as Santa brain
    participant DB as SQL store

    Child->>Go: Start call after parent consent
    Go->>LA: Mint FULL session with LLM config pointing at /api/llm
    LA-->>Go: LiveKit join details
    Go-->>Child: livekit_url and livekit_client_token
    Child->>LA: Microphone over LiveKit
    LA->>LA: Native STT in the call language
    LA->>Go: POST /api/llm/chat/completions with Bearer LLM_PROXY_SECRET
    Go->>Go: Reject a wrong bearer with 401
    Go->>Brain: Same Santa brain, guards, Mistral, moderation
    Brain-->>Go: Santa reply
    Go->>DB: Store redacted child line, Santa line, turn trace
    Go-->>LA: OpenAI-style chat completion or SSE stream
    LA-->>Child: LiveAvatar voice, WebRTC video, subtitles
```

If a provider errors, or a key is empty, the call mode becomes `mock`: the greeting and replies are still stored, and the page shows text. The local brain still asks what the child wishes for, refuses unsafe topics, and does not ask for an address.

## Santa brain

Both LITE `Turn` and the FULL `/api/llm` proxy call `santa.Brain.ReplyDetailed`. Unsafe child input is not sent to the model.

```mermaid
flowchart TD
    IN["Child line"] --> RED["Redact email, phone, Estonian personal code"]
    RED --> DIST{"Distress?"}
    DIST -->|yes| CARE["Fixed care reply + local child helpline"]
    DIST -->|no| PII{"Shared personal details?"}
    PII -->|yes| PERS["Fixed personal-details line"]
    PII -->|no| JB{"Jailbreak or stay-in-character break?"}
    JB -->|yes| STAY["Fixed stay-Santa line"]
    JB -->|no| LOC{"Local unsafe word list?"}
    LOC -->|yes| DEF["Deflect"]
    LOC -->|no| MODIN["Mistral moderation on the child line"]
    MODIN -->|flagged| DEF
    MODIN -->|clean| CHAT["Mistral chat, or local Santa lines if the key is missing"]
    CHAT --> OUT{"Reply asks for personal data, is unsafe, or contains a link?"}
    OUT -->|yes| FB["Safe fallback line"]
    OUT -->|no| MODOUT["Mistral moderation on the reply"]
    MODOUT -->|flagged| FB
    MODOUT -->|clean| OK["Speak or return the reply"]
```

The system prompt forbids asking for a surname, address, phone, school or exact place, forbids promises of a specific gift, and tells Santa to invite a wish. Mistral moderation runs on the child line and on the reply when a key exists. A local word list and a redactor always run. Safety checks are in the child's language, with a local child helpline in care replies (Estonian uses Lasteabi 116 111). On LITE and mock turns, wishes are extracted from the child line and turned into parent-only gift ideas. The URL is produced by `GIFT_AFFILIATE_URL_TEMPLATE` and must be `https`.

## Google SSO across domains

Session cookies belong to one host. A parent signed in on `jouluvana.tv` who opens `joulupukki.app` arrives signed out there and signs in once more on that domain. The account, children and transcripts are the same on every domain because there is one database.

When `GOOGLE_CALLBACK_BASE` is set (production: `https://talktosanta.tv`), Google only ever returns to that one registered redirect URI: `https://talktosanta.tv/auth/google/callback`. Empty `GOOGLE_CALLBACK_BASE` keeps the per-host callback used by local development.

The domain where sign-in started stores a pending state in the shared database (hash of the OAuth `state`, PKCE verifier, nonce, return origin, language, mode) and sets an HttpOnly binding cookie `jv_gauth_bind`. The central callback consumes the state once, verifies the Google ID token, and either finishes on `talktosanta.tv` or sends the browser back to the starting domain with a 60-second single-use handoff token. The starting domain accepts the handoff only in the browser that still holds the matching binding cookie. That stops login CSRF. A Google sign-in never merges into an existing password account on its own.

```mermaid
sequenceDiagram
    autonumber
    participant Browser as Parent browser
    participant Start as Starting domain, e.g. joulupukki.app
    participant Central as talktosanta.tv
    participant Google as Google OAuth
    participant DB as Shared SQL store

    Browser->>Start: GET /auth/google/start
    Start->>DB: Store hashed state, PKCE verifier, return origin, bind hash
    Start-->>Browser: Set jv_gauth_bind, redirect to Google
    Browser->>Google: Authorize, redirect_uri is always the central callback
    Google->>Central: GET /auth/google/callback with code and state
    Central->>DB: Consume state once
    Central->>Google: Exchange code with PKCE, verify ID token
    alt Sign-in started on talktosanta.tv
        Central->>Central: Check binding cookie and create the session
        Central-->>Browser: Set jv_session on talktosanta.tv
    else Sign-in started on another PUBLIC_HOSTS domain
        Central->>DB: Store 60 s single-use handoff
        Central-->>Browser: Redirect to starting domain /auth/google/finish with handoff token
        Browser->>Start: GET /auth/google/finish with handoff token
        Start->>DB: Consume handoff once
        Start->>Start: Require matching jv_gauth_bind and return origin
        Start-->>Browser: Set jv_session on the starting domain
    end
```

Password and magic-link sign-in stay on the domain the parent is using. Device sessions last a year and renew on use. The parents' area (`/{lang}/parents`) needs a fresh password or Google sign-in (`jv_unlock`), stays open for 30 idle minutes, and locks again whenever the child view is opened.

## Parents, children and storage

Parents own the account. Children never sign in. A child profile stores a first name, age and language. The parent desk shows the transcript, extracted wishes, and gift ideas. The child never sees those links.

Before a call starts, the process checks calls per child today, reserved plus completed seconds against `GLOBAL_DAILY_MINUTES`, and open calls against `MAX_CONCURRENT_CALLS`. The clock is Europe/Tallinn. Sandbox calls are capped at 60 seconds. Defaults: `MAX_CALL_SECONDS=300`, `MAX_CALLS_PER_CHILD_PER_DAY=3`, `MAX_CONCURRENT_CALLS=2`.

```mermaid
flowchart TB
    subgraph family["Family"]
        PAR["parents<br/>email, password hash, locale"]
        IDN["identities<br/>Google subject linked to a parent"]
        SES["sessions<br/>hash of jv_session"]
        UNL["unlocks<br/>hash of jv_unlock"]
        MAG["magic_links"]
        KID["children<br/>first name, age, language, consent_at"]
    end

    subgraph callstore["Calls"]
        CALL["calls<br/>mode lite / full / mock, limits, day"]
        LINES["lines<br/>redacted transcript"]
        FLAGS["call_flags<br/>distress, personal, rule-breaking"]
        WISH["wishes"]
        GIFT["gifts<br/>parent-only ideas"]
        LET["letters"]
        TURN["call_turns<br/>latency and token counts, no spoken text"]
        INS["call_insights<br/>admin classifier"]
    end

    subgraph sso["Google SSO, short-lived"]
        GST["google_oauth_states"]
        GHO["google_handoffs"]
    end

    PAR --> IDN
    PAR --> SES
    PAR --> UNL
    PAR --> KID
    KID --> CALL
    CALL --> LINES
    CALL --> FLAGS
    CALL --> TURN
    CALL --> INS
    KID --> WISH
    WISH --> GIFT
    KID --> LET
    GST --> GHO
```

Parents, children, sessions, magic links, identities, unlocks, calls, transcript lines, call flags, wishes, gifts, letters, turn traces, admin insights, Google OAuth states and Google handoffs live in SQL. Session cookies store only a hash of the token. Google state, handoff and binding tokens are stored hashed. Deleting a child or the account removes the rows under it.

## What is not in this version

Card payment. The desk is the parent product; charging comes later (see `docs/BUSINESS_MODEL.md`). Affiliate networks are the URL template only.
