
(function () {
  "use strict";
  // ---- menu
  document.querySelectorAll("#site-menu a").forEach(function (a) {
    a.addEventListener("click", function () { var m = document.getElementById("site-menu"); if (m) m.open = false; });
  });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") { var m = document.getElementById("site-menu"); if (m) m.open = false; }
  });

  // ---- snow
  (function () {
    var c = document.getElementById("snow");
    if (!c || (window.matchMedia && matchMedia("(prefers-reduced-motion: reduce)").matches)) return;
    var x = c.getContext("2d"), W = 0, H = 0, fl = [], dpr = Math.min(window.devicePixelRatio || 1, 2);
    function size() { W = innerWidth; H = innerHeight; c.width = W * dpr; c.height = H * dpr; x.setTransform(dpr, 0, 0, dpr, 0, 0); }
    size(); addEventListener("resize", size);
    var n = W < 600 ? 42 : 80;
    for (var i = 0; i < n; i++) fl.push({ x: Math.random() * W, y: Math.random() * H, r: 1.6 + Math.random() * 3.6, v: .5 + Math.random() * 1.2, d: Math.random() * 6.28 });
    (function tick() {
      x.clearRect(0, 0, W, H);
      x.fillStyle = "rgba(255,255,255,.92)";
      for (var i = 0; i < fl.length; i++) {
        var f = fl[i]; f.y += f.v; f.d += .012; f.x += Math.sin(f.d) * .6;
        if (f.y > H + 6) { f.y = -6; f.x = Math.random() * W; }
        x.beginPath(); x.arc(f.x, f.y, f.r, 0, 6.3); x.fill();
      }
      requestAnimationFrame(tick);
    })();
  })();

  // ---- sounds (synthesised: no files, works offline)
  var AC = window.AudioContext || window.webkitAudioContext, actx = null;
  function ctx() {
    if (!AC) return null;
    if (!actx) actx = new AC();
    if (actx.state === "suspended") actx.resume();
    return actx;
  }
  function hoho() {
    var c = ctx(); if (!c) return;
    var t = c.currentTime + .03;
    [0, .42, .84].forEach(function (off, i) {
      var o = c.createOscillator(), g = c.createGain(), b = c.createBiquadFilter(), l = c.createBiquadFilter(), v = c.createOscillator(), vg = c.createGain();
      o.type = "sawtooth";
      o.frequency.setValueAtTime(138 - i * 8, t + off);
      o.frequency.exponentialRampToValueAtTime(88 - i * 6, t + off + .32);
      v.frequency.value = 6; vg.gain.value = 4; v.connect(vg); vg.connect(o.frequency);
      b.type = "bandpass"; b.frequency.value = 540; b.Q.value = 3;
      l.type = "lowpass"; l.frequency.value = 1500;
      g.gain.setValueAtTime(0, t + off);
      g.gain.linearRampToValueAtTime(.55, t + off + .05);
      g.gain.exponentialRampToValueAtTime(.001, t + off + .38);
      o.connect(b); b.connect(l); l.connect(g); g.connect(c.destination);
      o.start(t + off); v.start(t + off); o.stop(t + off + .42); v.stop(t + off + .42);
    });
    [1318, 1568, 2093, 2637].forEach(function (f, i) {
      var o = c.createOscillator(), g = c.createGain();
      o.type = "sine"; o.frequency.value = f;
      g.gain.setValueAtTime(0, t + 1.25 + i * .09);
      g.gain.linearRampToValueAtTime(.12, t + 1.27 + i * .09);
      g.gain.exponentialRampToValueAtTime(.001, t + 1.9 + i * .09);
      o.connect(g); g.connect(c.destination); o.start(t + 1.25 + i * .09); o.stop(t + 2 + i * .09);
    });
  }
  function ringing() {
    var c = ctx(), id = null; if (!c) return function () {};
    function chirp() {
      var t = c.currentTime + .02;
      [0, .22, .6, .82].forEach(function (off, i) {
        var o = c.createOscillator(), g = c.createGain();
        o.type = "triangle"; o.frequency.value = i % 2 ? 784 : 988;
        g.gain.setValueAtTime(0, t + off); g.gain.linearRampToValueAtTime(.18, t + off + .02); g.gain.exponentialRampToValueAtTime(.001, t + off + .2);
        o.connect(g); g.connect(c.destination); o.start(t + off); o.stop(t + off + .22);
      });
    }
    chirp(); id = setInterval(chirp, 2000);
    return function () { clearInterval(id); };
  }

  // Kid links: a jolly "ho ho ho" first, then go.
  document.querySelectorAll("[data-hoho]").forEach(function (a) {
    a.addEventListener("click", function (e) {
      if (a.dataset.go) return;
      e.preventDefault(); a.dataset.go = "1";
      var href = a.getAttribute("href");
      try { hoho(); } catch (err) {}
      setTimeout(function () { location.href = href; }, 1100);
    });
  });

  // ---- call screen
  var screen = document.getElementById("call-screen");
  if (!screen) return;
  var D = screen.dataset;
  var btn = document.getElementById("call-btn");
  if (!btn) return;
  var stage = document.getElementById("santa-stage"), video = document.getElementById("santa-video"), audioEl = document.getElementById("santa-audio");
  var statusEl = document.getElementById("live-status"), incall = document.getElementById("incall");
  var lines = document.getElementById("call-lines"), panel = document.getElementById("parent-panel");
  var callId = null, mode = null, ws = null, room = null, micStream = null, proc = null, over = false, stopRing = null;
  // Hands-free: the microphone opens by itself when the call connects. There is no mute or push-to-talk button.
  var santaAn = null, santaBuf = null, santaLoud = 0;
  function watchSanta(track) {
    try {
      var c = ctx(); if (!c || !track.mediaStreamTrack) return;
      var src = c.createMediaStreamSource(new MediaStream([track.mediaStreamTrack]));
      santaAn = c.createAnalyser(); santaAn.fftSize = 512; santaBuf = new Uint8Array(santaAn.fftSize);
      src.connect(santaAn); santaSrc = src; route();
    } catch (e) { santaAn = null; }
  }
  // Speaker: with the microphone open, a phone can play the call through the quiet ear speaker. Where the browser lists a
  // loudspeaker output (Chrome on Android) Santa is moved to it; elsewhere (iOS Safari has no output selection) he is made louder.
  var spkBtn = document.getElementById("spk-btn"), spkOn = false, santaSrc = null, boost = null;
  function louder(on) {
    try {
      if (boost) { boost.disconnect(); boost = null; }
      audioEl.muted = false;
      if (!on || !santaSrc) return;
      var c = ctx(), g = c.createGain(), k = c.createDynamicsCompressor();
      g.gain.value = 3; santaSrc.connect(g); g.connect(k); k.connect(c.destination); boost = g;
      audioEl.muted = true;
    } catch (e) { audioEl.muted = false; }
  }
  function route() {
    if (!audioEl.setSinkId || !navigator.mediaDevices || !navigator.mediaDevices.enumerateDevices) { louder(spkOn); return; }
    navigator.mediaDevices.enumerateDevices().then(function (ds) {
      var spk = ds.filter(function (d) { return d.kind === "audiooutput" && /speaker/i.test(d.label); })[0];
      if (!spk) { louder(spkOn); return; }
      louder(false);
      return audioEl.setSinkId(spkOn ? spk.deviceId : "");
    }).catch(function () { louder(spkOn); });
  }
  if (spkBtn) spkBtn.addEventListener("click", function () {
    spkOn = !spkOn;
    spkBtn.setAttribute("aria-pressed", spkOn ? "true" : "false");
    spkBtn.querySelector(".ic").textContent = spkOn ? "🔊" : "🔈";
    route();
  });
  // Listening pauses while Santa is talking (and for a moment after), so his own voice is never taken for the child's.
  function santaSpeaking() {
    if (!santaAn) return false;
    santaAn.getByteTimeDomainData(santaBuf);
    var m = 0; for (var i = 0; i < santaBuf.length; i++) { var v = Math.abs(santaBuf[i] - 128); if (v > m) m = v; }
    var now = Date.now(); if (m > 5) santaLoud = now;
    return now - santaLoud < 700;
  }
  function showTyping() { var tb = document.getElementById("type-btn"); if (tb) tb.hidden = false; }
  var SILENT = "data:audio/wav;base64,UklGRiQAAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQAAAAA=";

  function say(t) { statusEl.textContent = t || ""; }
  function addLine(role, text) {
    var li = document.createElement("li"); li.className = role;
    var who = document.createElement("span"); who.textContent = role === "santa" ? D.santa : D.you;
    li.appendChild(who); li.appendChild(document.createTextNode(" " + text)); lines.appendChild(li);
  }
  var partial = document.createElement("p"); partial.id = "partial"; lines.parentNode.insertBefore(partial, lines.nextSibling);

  // ---- subtitles: on by default; the child (or parent) can switch them off; remembered on this device
  var capsEl = document.getElementById("caps"), capYou = document.getElementById("cap-you"), capSanta = document.getElementById("cap-santa"), ccBtn = document.getElementById("cc-btn");
  var ccOn = true, santaTimer = null, hideTimer = null, youText = "", santaText = "";
  try { ccOn = localStorage.getItem("jv_cc") !== "0"; } catch (e) {}
  function ccRender() {
    stage.classList.toggle("cc-on", ccOn);
    ccBtn.setAttribute("aria-pressed", ccOn ? "true" : "false");
    ccBtn.setAttribute("aria-label", D.cc);
    capYou.textContent = youText; capYou.hidden = !youText;
    capSanta.textContent = santaText; capSanta.hidden = !santaText;
    capsEl.hidden = !ccOn || (!youText && !santaText);
  }
  ccBtn.addEventListener("click", function () {
    ccOn = !ccOn;
    try { localStorage.setItem("jv_cc", ccOn ? "1" : "0"); } catch (e) {}
    ccRender();
  });
  function ccClear() { clearTimeout(santaTimer); clearTimeout(hideTimer); youText = ""; santaText = ""; ccRender(); }
  function ccYou(text, interim) {
    clearTimeout(santaTimer); clearTimeout(hideTimer);
    santaText = ""; youText = text || "";
    capYou.classList.toggle("interim", !!interim);
    ccRender();
  }
  // Santa's reply shows in short pieces, paced like speech, so it never grows over his face.
  function ccPieces(text) {
    var out = [], parts = text.replace(/\s+/g, " ").trim().match(/[^.!?…]+[.!?…]*\s*/g) || [text], cur = "";
    parts.forEach(function (s) {
      s = s.trim(); if (!s) return;
      if (cur && (cur + " " + s).length > 70) { out.push(cur); cur = ""; }
      cur = cur ? cur + " " + s : s;
      while (cur.length > 90) { var cut = cur.lastIndexOf(" ", 80); if (cut < 20) cut = 80; out.push(cur.slice(0, cut).trim()); cur = cur.slice(cut).trim(); }
    });
    if (cur) out.push(cur);
    return out;
  }
  function ccSanta(text) {
    clearTimeout(santaTimer); clearTimeout(hideTimer);
    var pieces = ccPieces(text || ""), i = 0;
    capYou.classList.remove("interim");
    (function next() {
      if (i >= pieces.length) { hideTimer = setTimeout(ccClear, 5000); return; }
      santaText = pieces[i++]; ccRender();
      santaTimer = setTimeout(next, Math.max(1800, santaText.length * 72));
    })();
  }
  ccRender();

  document.getElementById("type-btn").addEventListener("click", function () { panel.hidden = !panel.hidden; });
  document.getElementById("panel-close").addEventListener("click", function () { panel.hidden = true; });
  document.getElementById("text-form").addEventListener("submit", function (e) {
    e.preventDefault();
    var inp = e.target.querySelector("input"), v = inp.value.trim();
    if (!v || !ws || ws.readyState !== 1) return;
    ws.send(JSON.stringify({ type: "text", text: v })); inp.value = "";
  });

  var chunksSent = 0, echoDroppedChunks = 0, micSampleRate = 0;
  function buildTelemetry(reason) {
    return JSON.stringify({
      echo_dropped_chunks: echoDroppedChunks,
      chunks_sent: chunksSent,
      sample_rate: micSampleRate,
      disconnect_reason: reason || ""
    });
  }
  function cleanup() {
    try { if (proc) proc.disconnect(); } catch (e) {}
    try { if (micStream) micStream.getTracks().forEach(function (t) { t.stop(); }); } catch (e) {}
    try { if (room) room.disconnect(); } catch (e) {}
    try { if (ws) ws.close(); } catch (e) {}
    if (stopRing) { stopRing(); stopRing = null; }
  }
  window.addEventListener("pagehide", function () {
    if (callId && !over) {
      over = true;
      var body = "csrf=" + encodeURIComponent(D.csrf) + "&reason=pagehide&telemetry=" + encodeURIComponent(buildTelemetry("pagehide"));
      try { fetch("/api/calls/" + callId + "/end", { method: "POST", credentials: "same-origin", keepalive: true, headers: { "X-CSRF": D.csrf, "Content-Type": "application/x-www-form-urlencoded" }, body: body }); } catch (e) {}
    }
    cleanup();
  });
  function hangUp(reason) {
    var why = (typeof reason === "string" && reason) ? reason : "user_hangup";
    over = true;
    cleanup();
    var rEl = document.getElementById("end-reason"), tEl = document.getElementById("end-telemetry");
    if (rEl) rEl.value = why;
    if (tEl) tEl.value = buildTelemetry(why);
    document.getElementById("end-form").submit();
  }
  document.getElementById("hang-btn").addEventListener("click", function () { hangUp("user_hangup"); });

  function post(url, extra) {
    return fetch(url, { method: "POST", credentials: "same-origin", headers: { "Accept": "application/json", "X-CSRF": D.csrf, "Content-Type": "application/x-www-form-urlencoded" }, body: "csrf=" + encodeURIComponent(D.csrf) + (extra || "") });
  }
  // A refused or failed call is shown as a big kind card, never as a tiny line the child can miss.
  var cn = document.getElementById("call-note"), cnText = document.getElementById("cn-text"), cnOk = document.getElementById("cn-ok");
  function note(msg) { if (!cn) return; cnText.textContent = msg; cn.hidden = false; try { cnOk.focus(); } catch (e) {} }
  if (cnOk) cnOk.addEventListener("click", function () { cn.hidden = true; });
  var attempt = 0, micDone = true;
  function fail(msg, reason) {
    msg = msg || D.trouble;
    attempt++;
    if (stopRing) { stopRing(); stopRing = null; }
    stage.classList.remove("ringing");
    say("😴 " + msg);
    note(msg);
    btn.disabled = false;
    if (callId) { var why = reason || "error"; post(D.start.replace(/start$/, "end"), "&reason=" + encodeURIComponent(why) + "&telemetry=" + encodeURIComponent(buildTelemetry(why))).catch(function () {}); callId = null; }
    cleanup();
    incall.hidden = true; btn.hidden = false;
  }

  function loadLib() {
    return new Promise(function (ok, bad) {
      if (window.LivekitClient) return ok();
      var s = document.createElement("script"); s.src = "/static/livekit-client.umd.min.js"; s.onload = ok; s.onerror = bad; document.head.appendChild(s);
    });
  }
  function openSocket() {
    ws = new WebSocket((location.protocol === "https:" ? "wss://" : "ws://") + location.host + "/api/calls/" + callId + "/ws");
    ws.onopen = function () { ws.send(JSON.stringify({ type: "ready" })); };
    ws.onmessage = function (m) {
      var ev; try { ev = JSON.parse(m.data); } catch (e) { return; }
      if (ev.type === "line") { partial.textContent = ""; addLine(ev.role, ev.text); if (ev.role === "santa") ccSanta(ev.text); else ccYou(ev.text); }
      else if (ev.type === "heard") ccYou(ev.text);
      else if (ev.type === "partial") { partial.textContent = ev.text; ccYou(ev.text, true); }
      else if (ev.type === "interrupted") { clearTimeout(santaTimer); santaText = ""; ccRender(); }
    };
  }
  function pump(stream) {
    var c = ctx(); if (!c || !stream) return;
    micSampleRate = c.sampleRate || 0;
    var src = c.createMediaStreamSource(stream);
    proc = c.createScriptProcessor(4096, 1, 1);
    var sink = c.createGain(); sink.gain.value = 0;
    proc.onaudioprocess = function (e) {
      if (!ws || ws.readyState !== 1) return;
      if (santaSpeaking()) { echoDroppedChunks++; return; }
      chunksSent++;
      var f = e.inputBuffer.getChannelData(0), rate = c.sampleRate, out = f;
      if (rate !== 16000) {
        var ratio = rate / 16000, n = Math.floor(f.length / ratio); out = new Float32Array(n);
        for (var i = 0; i < n; i++) { var s0 = Math.floor(i * ratio), e0 = Math.min(f.length, Math.floor((i + 1) * ratio)), sum = 0; for (var j = s0; j < e0; j++) sum += f[j]; out[i] = sum / Math.max(1, e0 - s0); }
      }
      var pcm = new Int16Array(out.length);
      for (var k = 0; k < out.length; k++) { var v = Math.max(-1, Math.min(1, out[k])); pcm[k] = v < 0 ? v * 0x8000 : v * 0x7fff; }
      var bytes = new Uint8Array(pcm.buffer), bin = "";
      for (var q = 0; q < bytes.length; q += 8192) bin += String.fromCharCode.apply(null, bytes.subarray(q, q + 8192));
      ws.send(JSON.stringify({ type: "audio", audio: btoa(bin), sample_rate: 16000 }));
    };
    src.connect(proc); proc.connect(sink); sink.connect(c.destination);
  }
  function live() {
    stage.classList.remove("ringing"); stage.classList.add("live");
    if (stopRing) { stopRing(); stopRing = null; }
    btn.hidden = true; incall.hidden = false; say(D.on); var onTxt = D.on; setTimeout(function () { if (statusEl.textContent === onTxt) say(""); }, 5000);
  }

  btn.addEventListener("click", function () {
    if (btn.disabled) return;
    btn.disabled = true; over = false; chunksSent = 0; echoDroppedChunks = 0; micSampleRate = 0;
    // Everything that needs a user gesture happens right here, in the tap.
    hoho(); stopRing = null;
    setTimeout(function () { if (!over && !stage.classList.contains("live")) stopRing = ringing(); }, 1500);
    try { audioEl.src = SILENT; audioEl.play().catch(function () {}); video.muted = true; video.play().catch(function () {}); } catch (e) {}
    stage.classList.add("ringing"); say(D.busy);
    if (cn) cn.hidden = true;
    var my = ++attempt;
    // The call never waits for the microphone prompt: a laptop tap that sits on an unanswered prompt used to look like nothing happening.
    micDone = false;
    var micP = (navigator.mediaDevices && navigator.mediaDevices.getUserMedia)
      ? navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true, channelCount: 1 } }).catch(function () { return null; })
      : Promise.resolve(null);
    // The microphone is handed to the call when the call is ready; if the prompt takes longer than 3.5 s the call goes on
    // without it and the stream is attached as soon as it arrives. A stream is never stopped while the call is still starting.
    var micGate = new Promise(function (ok) {
      var gateOpen = true;
      micP.then(function (s) {
        micDone = true;
        if (gateOpen) { gateOpen = false; ok(s); return; }
        // late arrival, after the call went on without the microphone
        if (!s) { if (callId && !over && !micStream) { say("🎤 " + D.micfail); showTyping(); } return; }
        if (over || my !== attempt || !callId || mode === "full" || micStream) { s.getTracks().forEach(function (t) { t.stop(); }); return; }
        micStream = s; say(""); if (ws && ws.readyState <= 1) pump(s);
      });
      setTimeout(function () { if (gateOpen) { gateOpen = false; ok(null); } }, 3500);
    });
    setTimeout(function () { if (my === attempt && !micDone && !stage.classList.contains("live")) say("🎤 " + D.micask); }, 1200);
    // Never leave the child waiting for ever.
    setTimeout(function () { if (my === attempt && !over && !stage.classList.contains("live")) fail(D.trouble, "connect_timeout"); }, 30000);
    var startP = post(D.start).then(function (r) {
      return r.text().then(function (t) {
        var j = null; try { j = JSON.parse(t); } catch (e) {}
        if (!r.ok || !j || !j.call_id) throw new Error((j && j.error) || D.trouble);
        return j;
      });
    }, function () { throw new Error(D.trouble); });
    Promise.all([startP, micGate, loadLib()]).then(function (res) {
      if (my !== attempt) { if (res[0] && res[0].call_id) post(D.start.replace(/start$/, "end")).catch(function () {}); if (res[1]) res[1].getTracks().forEach(function (t) { t.stop(); }); return; }
      var j = res[0]; micStream = res[1]; callId = j.call_id; mode = j.mode;
      if (j.mode === "mock") { fail(j.notice || D.trouble); return; }
      openSocket();
      return fetch("/api/calls/" + callId + "/live", { credentials: "same-origin" }).then(function (r) { if (!r.ok) throw new Error(D.fail); return r.json(); }).then(function (info) {
        var L = window.LivekitClient;
        room = new L.Room({ adaptiveStream: true, dynacast: true, audioCaptureDefaults: { echoCancellation: true, noiseSuppression: true, autoGainControl: true } });
        room.on(L.RoomEvent.TrackSubscribed, function (track) {
          if (track.kind === "video") { track.attach(video); video.muted = true; video.play().catch(function () {}); live(); }
          else if (track.kind === "audio") { watchSanta(track); track.attach(audioEl); audioEl.muted = false; audioEl.play().catch(function () { room.startAudio(); }); }
        });
        // Russian (FULL) calls: LiveAvatar's own transcript events, sent on the agent-response topic.
        room.on(L.RoomEvent.DataReceived, function (payload, participant, kind, topic) {
          if (topic && topic !== "agent-response") return;
          var ev; try { ev = JSON.parse(new TextDecoder().decode(payload)); } catch (e) { return; }
          var type = ev.event_type || ev.type, text = ev.text || (ev.data && ev.data.text) || "";
          if (type === "user.transcription" && text) { ccYou(text); addLine("child", text); }
          else if (type === "avatar.transcription" && text) { ccSanta(text); addLine("santa", text); }
          else if (type === "user.speak_started") { clearTimeout(santaTimer); santaText = ""; ccRender(); }
        });
        room.on(L.RoomEvent.Disconnected, function () { if (!over && callId) hangUp("livekit_disconnected"); });
        return room.connect(info.livekit_url, info.token).then(function () {
          if (room.startAudio) room.startAudio();
          if (info.mode === "full") { if (micStream) micStream.getTracks().forEach(function (t) { t.stop(); }); return room.localParticipant.setMicrophoneEnabled(true).catch(function () { say(D.micfail); showTyping(); }); }
          if (micStream) pump(micStream); else { say("🎤 " + (micDone ? D.micfail : D.micask)); if (micDone) showTyping(); }
        });
      });
    }).catch(function (err) { console.error("call", err); if (my !== attempt) return; fail(err && err.message && !/^(TypeError|Failed|NetworkError|Load failed)/.test(err.message) && err.message.length < 160 ? err.message : D.trouble); });
  });
})();

// ---- installable app (PWA): service worker + optional install link on phones
(function () {
  "use strict";
  if ("serviceWorker" in navigator && (location.protocol === "https:" || location.hostname === "localhost")) {
    window.addEventListener("load", function () {
      navigator.serviceWorker.register("/sw.js", { scope: "/", updateViaCache: "none" }).catch(function () {});
    });
  }
  var box = document.getElementById("install");
  if (!box) return; // not on this page (e.g. the child call screen)
  var KEY = "jv_install_dismissed";
  function stored() { try { return localStorage.getItem(KEY) === "1"; } catch (e) { return false; } }
  function standalone() {
    return (window.matchMedia && (matchMedia("(display-mode: standalone)").matches || matchMedia("(display-mode: fullscreen)").matches || matchMedia("(display-mode: minimal-ui)").matches)) || navigator.standalone === true;
  }
  var ua = navigator.userAgent || "";
  var iOS = /iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1);
  var small = window.matchMedia && matchMedia("(max-width: 899px)").matches;
  var touch = (navigator.maxTouchPoints || 0) > 0 || /Android|Mobile/.test(ua);
  var phone = small && (touch || iOS);
  if (!phone || standalone() || stored()) return;
  var go = document.getElementById("install-go"), ios = document.getElementById("install-ios"), x = document.getElementById("install-x");
  function hide() { box.hidden = true; }
  x.addEventListener("click", function () { try { localStorage.setItem(KEY, "1"); } catch (e) {} hide(); });
  window.addEventListener("appinstalled", function () { try { localStorage.setItem(KEY, "1"); } catch (e) {} hide(); });
  if (iOS) {
    // iOS has no install prompt: only Safari can add to the Home Screen.
    var otherBrowser = /CriOS|FxiOS|EdgiOS|OPiOS/.test(ua);
    if (otherBrowser) return;
    ios.hidden = false; box.hidden = false; box.dataset.kind = "ios";
    return;
  }
  var deferred = null;
  window.addEventListener("beforeinstallprompt", function (e) {
    e.preventDefault();
    deferred = e;
    if (stored() || standalone()) return;
    go.hidden = false; box.hidden = false; box.dataset.kind = "android";
  });
  go.addEventListener("click", function () {
    if (!deferred) return;
    var p = deferred; deferred = null;
    p.prompt();
    Promise.resolve(p.userChoice).then(function (c) { if (c && c.outcome === "accepted") hide(); else hide(); }).catch(hide);
  });
})();
