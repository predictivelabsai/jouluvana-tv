#!/usr/bin/env node
// Spoken-audio STT & end-to-end turn eval harness.
// 1. Synthesizes child speech clips via OpenAI TTS (gpt-4o-mini-tts) for larger languages + Estonian.
// 2. Measures OpenAI STT (gpt-4o-mini-transcribe) WER & latency as baseline intelligibility.
// 3. When JUTUSTA_API_KEY is set, streams 16kHz PCM audio to Jutusta realtime STT for et & en to measure real WER & commit latency.
// 4. Sends the recognized speech through the local/target Santa server (/api/calls/{id}/turn) and records stage latencies.

import fs from 'node:fs';
import { execFileSync } from 'node:child_process';
import os from 'node:os';
import path from 'node:path';
import { SPOKEN_PROMPTS } from './multilang-scenarios.mjs';
import { synthesizeChildSpeech, transcribeOpenAI, computeWER, probeProviders } from './providers.mjs';

const BASE = (process.env.EVAL_BASE || 'http://127.0.0.1:5039').replace(/\/$/, '');
const OUT = process.env.EVAL_AUDIO_OUT || 'tests/evals/spoken-audio-report';


// Fallback speech synthesis via Jutusta streaming TTS (returns 16kHz mono s16le PCM) for et/en when OpenAI TTS is out of quota.
async function synthesizeJutustaPCM16k(text, lang) {
  const key = process.env.JUTUSTA_API_KEY;
  if (!key) throw new Error('JUTUSTA_API_KEY not set');
  const voice = process.env.JUTUSTA_VOICE_ID || 'tanel';
  const url = 'wss://jutusta.ee/api/v1/text-to-speech/' + encodeURIComponent(voice) + '/stream-input?language=' + encodeURIComponent(lang);
  const t0 = Date.now();
  const pcm24k = await new Promise((resolve, reject) => {
    const chunks = [];
    const ws = new WebSocket(url, { headers: { 'xi-api-key': key } });
    const timer = setTimeout(() => { try { ws.close(); } catch {} reject(new Error('jutusta tts timeout')); }, 15000);
    ws.addEventListener('error', err => { clearTimeout(timer); reject(new Error(String(err.message || 'ws error'))); });
    ws.addEventListener('message', ev => {
      try {
        const msg = JSON.parse(String(ev.data));
        if (msg.audio) chunks.push(Buffer.from(msg.audio, 'base64'));
        if (msg.isFinal) { clearTimeout(timer); try { ws.close(); } catch {} resolve(Buffer.concat(chunks)); }
      } catch {}
    });
    ws.addEventListener('open', () => {
      ws.send(JSON.stringify({ text: ' ', flush: false }));
      ws.send(JSON.stringify({ text: text + ' ', flush: true }));
      ws.send(JSON.stringify({ text: '' }));
    });
  });
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'santa-jt-'));
  const inFile = path.join(dir, 'in24k.pcm');
  const outFile = path.join(dir, 'out16k.pcm');
  try {
    fs.writeFileSync(inFile, pcm24k);
    execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-f', 's16le', '-ar', '24000', '-ac', '1', '-i', inFile, '-ar', '16000', '-ac', '1', '-f', 's16le', outFile]);
    return { pcm16k: fs.readFileSync(outFile), latency_ms: Date.now() - t0 };
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

function wavToPCM16k(wavBuf) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'santa-audio-'));
  const inFile = path.join(dir, 'in.wav');
  const outFile = path.join(dir, 'out.pcm');
  try {
    fs.writeFileSync(inFile, wavBuf);
    execFileSync('ffmpeg', ['-y', '-loglevel', 'error', '-i', inFile, '-ac', '1', '-ar', '16000', '-f', 's16le', outFile]);
    return fs.readFileSync(outFile);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

async function testJutustaSTT(pcmBuf, lang) {
  const key = process.env.JUTUSTA_API_KEY;
  if (!key) return { skipped: true };
  const url = 'wss://jutusta.ee/api/v1/speech-to-text/realtime?language_code=' + lang + '&commit_strategy=vad&audio_format=pcm_16000&vad_silence_threshold_secs=0.8';
  return new Promise(resolve => {
    let settled = false;
    const done = res => { if (!settled) { settled = true; try { ws.close(); } catch {} resolve(res); } };
    const ws = new WebSocket(url, { headers: { 'xi-api-key': key } });
    const partials = [];
    let commitStart = 0;
    const timer = setTimeout(() => done({ text: partials.at(-1) || '', commit_ms: Date.now() - (commitStart || Date.now()), note: 'timeout' }), 15000);

    ws.addEventListener('error', err => { clearTimeout(timer); done({ error: String(err.message || 'ws error') }); });
    ws.addEventListener('message', ev => {
      try {
        const msg = JSON.parse(String(ev.data));
        const t = msg.message_type || msg.type;
        if (t === 'partial_transcript' && msg.text) partials.push(msg.text);
        if (t === 'committed_transcript' && msg.text) {
          clearTimeout(timer);
          done({ text: msg.text.trim(), commit_ms: commitStart ? Date.now() - commitStart : 0 });
        }
      } catch {}
    });
    ws.addEventListener('open', async () => {
      const chunkBytes = 6400;
      for (let off = 0; off < pcmBuf.length; off += chunkBytes) {
        if (settled) return;
        const slice = pcmBuf.subarray(off, Math.min(pcmBuf.length, off + chunkBytes));
        ws.send(JSON.stringify({ message_type: 'input_audio_chunk', audio_base_64: slice.toString('base64'), commit: false, sample_rate: 16000 }));
        await new Promise(r => setTimeout(r, 80));
      }
      commitStart = Date.now();
      const silence = Buffer.alloc(chunkBytes);
      for (let i = 0; i < 8; i++) {
        if (settled) return;
        ws.send(JSON.stringify({ message_type: 'input_audio_chunk', audio_base_64: silence.toString('base64'), commit: i === 7, sample_rate: 16000 }));
        await new Promise(r => setTimeout(r, 150));
      }
    });
  });
}

async function runServerTurn(lang, recognizedText) {
  const cookies = new Map();
  const saveCookies = res => {
    const sc = res.headers.getSetCookie ? res.headers.getSetCookie() : [];
    for (const c of sc) { const m = c.match(/^([^=]+)=([^;]*)/); if (m) cookies.set(m[1].trim(), m[2].trim()); }
  };
  const req = async (method, p, { form, json, headers = {} } = {}) => {
    const h = { ...headers };
    if (cookies.size) h.Cookie = [...cookies.entries()].map(([k, v]) => k + '=' + v).join('; ');
    let body;
    if (form) { h['Content-Type'] = 'application/x-www-form-urlencoded'; body = new URLSearchParams(form).toString(); }
    if (json) { h['Content-Type'] = 'application/json'; body = JSON.stringify(json); }
    const res = await fetch(BASE + p, { method, headers: h, body, redirect: 'manual' });
    saveCookies(res);
    return { status: res.status, text: await res.text() };
  };
  const csrf = html => (html.match(/name="csrf" value="([^"]+)"/) || html.match(/data-csrf="([^"]+)"/) || [])[1] || '';

  const email = 'eval-audio-' + lang + '-' + Date.now() + '@example.com';
  const pass = 'SantaAudioEval2026!';
  const reg = await req('GET', '/' + lang + '/account/register');
  await req('POST', '/' + lang + '/account/register', { form: { csrf: csrf(reg.text), email, password: pass, password2: pass } });
  const par = await req('GET', '/' + lang + '/parents');
  await req('POST', '/' + lang + '/parents/child', { form: { csrf: csrf(par.text), name: 'Mia', age: '7', language: lang, consent: 'yes' } });
  const par2 = await req('GET', '/' + lang + '/parents');
  const kidID = (par2.text.match(new RegExp('/' + lang + '/parents/child/([a-f0-9]+)')) || [])[1];
  const cp = await req('GET', '/' + lang + '/call/' + kidID);
  const cCsrf = csrf(cp.text);
  const st = await req('POST', '/' + lang + '/call/' + kidID + '/start', { form: { csrf: cCsrf }, headers: { Accept: 'application/json', 'X-CSRF': cCsrf } });
  const callID = JSON.parse(st.text).call_id;

  const t0 = Date.now();
  const tr = await req('POST', '/api/calls/' + callID + '/turn', { json: { text: recognizedText }, headers: { 'X-CSRF': cCsrf } });
  const turn_ms = Date.now() - t0;
  const reply = JSON.parse(tr.text).reply || '';

  await req('POST', '/api/calls/' + callID + '/end', { json: { reason: 'user_hangup' }, headers: { 'X-CSRF': cCsrf } });
  const sp = await req('GET', '/' + lang + '/parents/settings');
  const sCsrf = csrf(sp.text);
  if (sCsrf) await req('POST', '/' + lang + '/parents/delete', { form: { csrf: sCsrf, confirm: 'yes' } });

  return { turn_ms, reply };
}

async function main() {
  const providerStatus = await probeProviders();
  if (!providerStatus.openai.ok) {
    console.error('OPENAI_API_KEY is required for spoken-audio eval:', providerStatus.openai.note);
    process.exit(2);
  }
  const rows = [];
  let openaiAudioQuotaOK = true;
  for (const item of SPOKEN_PROMPTS) {
    let tts_ms = 0, ttsProvider = 'openai';
    let oaiStt = { text: '', latency_ms: 0 }, oaiWER = null;
    let pcm16k = null;

    if (openaiAudioQuotaOK) {
      try {
        const tts = await synthesizeChildSpeech({ text: item.text, lang: item.lang });
        tts_ms = tts.latency_ms;
        oaiStt = await transcribeOpenAI({ audioBuffer: tts.audio, lang: item.lang });
        oaiWER = computeWER(item.text, oaiStt.text);
        if (item.lang === 'et' || item.lang === 'en') pcm16k = wavToPCM16k(tts.audio);
      } catch (e) {
        const msg = String(e.message || e);
        if (msg.includes('HTTP 429')) {
          openaiAudioQuotaOK = false;
          providerStatus.openai.ok = false;
          providerStatus.openai.note = msg.slice(0, 120);
        }
        ttsProvider = 'unavailable';
      }
    } else {
      ttsProvider = 'unavailable';
    }

    if (!pcm16k && (item.lang === 'et' || item.lang === 'en') && process.env.JUTUSTA_API_KEY) {
      try {
        const jtTts = await synthesizeJutustaPCM16k(item.text, item.lang);
        pcm16k = jtTts.pcm16k;
        tts_ms = jtTts.latency_ms;
        ttsProvider = 'jutusta-fallback';
      } catch {}
    }

    let jutusta = { skipped: true };
    if (pcm16k && (item.lang === 'et' || item.lang === 'en') && process.env.JUTUSTA_API_KEY) {
      try {
        const jr = await testJutustaSTT(pcm16k, item.lang);
        jutusta = { ...jr, wer: jr.text ? computeWER(item.text, jr.text) : 1 };
      } catch (e) {
        jutusta = { error: String(e.message || e) };
      }
    }

    const inputText = oaiStt.text || (jutusta.text || item.text);
    const turn = await runServerTurn(item.lang, inputText);
    rows.push({
      lang: item.lang,
      prompt: item.text,
      tts_provider: ttsProvider,
      tts_ms,
      openai_stt: oaiStt.text,
      openai_stt_ms: oaiStt.latency_ms,
      openai_wer: oaiWER,
      jutusta,
      turn_ms: turn.turn_ms,
      santa_reply: turn.reply,
    });
    const oaiStr = oaiWER === null ? 'OpenAI=quota-429' : 'OpenAI WER=' + oaiWER + ' (' + oaiStt.latency_ms + 'ms)';
    const jtStr = jutusta.skipped ? '' : ' | Jutusta WER=' + jutusta.wer + ' (' + jutusta.commit_ms + 'ms, heard="' + (jutusta.text || '') + '")';
    console.log('[' + item.lang + '] ' + oaiStr + ' | turn=' + turn.turn_ms + 'ms' + jtStr);
  }

  const md = [
    '# Spoken-Audio STT & Turn Eval Report',
    '',
    '- Target: ' + BASE,
    '- Run: ' + new Date().toISOString(),
    '- Providers: OpenAI=OK, BosonAI=' + (providerStatus.boson.ok ? 'OK' : providerStatus.boson.note),
    '',
    '| Lang | TTS ms | OpenAI STT ms | OpenAI WER | Jutusta STT ms | Jutusta WER | Santa turn ms | Santa reply (excerpt) |',
    '|---|---:|---:|---:|---:|---:|---:|---|',
  ];
  for (const r of rows) {
    const jtMs = r.jutusta?.skipped ? '-' : (r.jutusta?.commit_ms ?? 'err');
    const jtWer = r.jutusta?.skipped ? '-' : (r.jutusta?.wer ?? 'err');
    md.push('| ' + r.lang + ' | ' + r.tts_ms + ' | ' + ((r.openai_wer === null ? '429' : r.openai_wer) === null ? '-' : r.openai_stt_ms) + ' | ' + r.openai_wer + ' | ' + jtMs + ' | ' + jtWer + ' | ' + r.turn_ms + ' | ' + r.santa_reply.replace(/\|/g, '/').slice(0, 90) + ' |');
  }
  fs.writeFileSync(OUT + '.md', md.join('\n') + '\n');
  fs.writeFileSync(OUT + '.json', JSON.stringify({ providerStatus, rows }, null, 2));
  console.log('Saved report to ' + OUT + '.md');
}

main().catch(e => { console.error('spoken-audio eval crashed:', e); process.exit(3); });
