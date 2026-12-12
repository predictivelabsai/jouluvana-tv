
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
  var callId = null, mode = null, ws = null, room = null, micStream = null, proc = null, muted = false, over = false, stopRing = null;
  var SILENT = "data:audio/wav;base64,UklGRiQAAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQAAAAA=";

  function say(t) { statusEl.textContent = t || ""; }
  function addLine(role, text) {
    var li = document.createElement("li"); li.className = role;
    var who = document.createElement("span"); who.textContent = role === "santa" ? D.santa : D.you;
    li.appendChild(who); li.appendChild(document.createTextNode(" " + text)); lines.appendChild(li);
  }
  var partial = document.createElement("p"); partial.id = "partial"; lines.parentNode.insertBefore(partial, lines.nextSibling);

  document.getElementById("type-btn").addEventListener("click", function () { panel.hidden = !panel.hidden; });
  document.getElementById("panel-close").addEventListener("click", function () { panel.hidden = true; });
  document.getElementById("text-form").addEventListener("submit", function (e) {
    e.preventDefault();
    var inp = e.target.querySelector("input"), v = inp.value.trim();
    if (!v || !ws || ws.readyState !== 1) return;
    ws.send(JSON.stringify({ type: "text", text: v })); inp.value = "";
  });
  document.getElementById("mute-btn").addEventListener("click", function () {
    muted = !muted;
    this.setAttribute("aria-pressed", muted ? "true" : "false");
    document.getElementById("mute-ic").textContent = muted ? "🔇" : "🎤";
    document.getElementById("mute-tx").textContent = muted ? D.talk : D.mute;
    if (micStream) micStream.getAudioTracks().forEach(function (t) { t.enabled = !muted; });
    if (room && mode === "full") room.localParticipant.setMicrophoneEnabled(!muted);
  });

  function cleanup() {
    try { if (proc) proc.disconnect(); } catch (e) {}
    try { if (micStream) micStream.getTracks().forEach(function (t) { t.stop(); }); } catch (e) {}
    try { if (room) room.disconnect(); } catch (e) {}
    try { if (ws) ws.close(); } catch (e) {}
    if (stopRing) { stopRing(); stopRing = null; }
  }
  window.addEventListener("pagehide", cleanup);
  function hangUp() { over = true; cleanup(); document.getElementById("end-form").submit(); }
  document.getElementById("hang-btn").addEventListener("click", hangUp);

  function post(url, extra) {
    return fetch(url, { method: "POST", credentials: "same-origin", headers: { "Accept": "application/json", "X-CSRF": D.csrf, "Content-Type": "application/x-www-form-urlencoded" }, body: "csrf=" + encodeURIComponent(D.csrf) + (extra || "") });
  }
  function fail(msg) {
    if (stopRing) { stopRing(); stopRing = null; }
    stage.classList.remove("ringing");
    say("😴 " + msg);
    btn.disabled = false;
    if (callId) { post(D.start.replace(/start$/, "end")).catch(function () {}); callId = null; }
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
      if (ev.type === "line") { partial.textContent = ""; addLine(ev.role, ev.text); }
      else if (ev.type === "partial") partial.textContent = ev.text;
    };
  }
  function pump(stream) {
    var c = ctx(); if (!c || !stream) return;
    var src = c.createMediaStreamSource(stream);
    proc = c.createScriptProcessor(4096, 1, 1);
    var sink = c.createGain(); sink.gain.value = 0;
    proc.onaudioprocess = function (e) {
      if (!ws || ws.readyState !== 1 || muted) return;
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
    btn.hidden = true; incall.hidden = false; say("");
  }

  btn.addEventListener("click", function () {
    if (btn.disabled) return;
    btn.disabled = true; over = false;
    // Everything that needs a user gesture happens right here, in the tap.
    hoho(); stopRing = null;
    setTimeout(function () { if (!over && !stage.classList.contains("live")) stopRing = ringing(); }, 1500);
    try { audioEl.src = SILENT; audioEl.play().catch(function () {}); video.muted = true; video.play().catch(function () {}); } catch (e) {}
    stage.classList.add("ringing"); say(D.busy);
    var micP = (navigator.mediaDevices && navigator.mediaDevices.getUserMedia)
      ? navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, channelCount: 1 } }).catch(function () { return null; })
      : Promise.resolve(null);
    var startP = post(D.start).then(function (r) { return r.json().then(function (j) { if (!r.ok) throw new Error(j.error || D.fail); return j; }); });
    Promise.all([startP, micP, loadLib()]).then(function (res) {
      var j = res[0]; micStream = res[1]; callId = j.call_id; mode = j.mode;
      if (j.mode === "mock") { fail(j.notice || D.fail); return; }
      openSocket();
      return fetch("/api/calls/" + callId + "/live", { credentials: "same-origin" }).then(function (r) { if (!r.ok) throw new Error(D.fail); return r.json(); }).then(function (info) {
        var L = window.LivekitClient;
        room = new L.Room({ adaptiveStream: true, dynacast: true });
        room.on(L.RoomEvent.TrackSubscribed, function (track) {
          if (track.kind === "video") { track.attach(video); video.muted = true; video.play().catch(function () {}); live(); }
          else if (track.kind === "audio") { track.attach(audioEl); audioEl.muted = false; audioEl.play().catch(function () { room.startAudio(); }); }
        });
        room.on(L.RoomEvent.Disconnected, function () { if (!over && callId) hangUp(); });
        return room.connect(info.livekit_url, info.token).then(function () {
          if (room.startAudio) room.startAudio();
          if (info.mode === "full") { if (micStream) micStream.getTracks().forEach(function (t) { t.stop(); }); return room.localParticipant.setMicrophoneEnabled(true).catch(function () { say(D.micfail); }); }
          if (micStream) pump(micStream); else say("🎤 " + D.micfail);
        });
      });
    }).catch(function (err) { console.error("call", err); fail(err && err.message ? err.message : D.fail); });
  });
})();
