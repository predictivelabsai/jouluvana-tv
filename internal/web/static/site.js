document.querySelectorAll("#site-menu a").forEach(function (a) {
  a.addEventListener("click", function () {
    var menu = document.getElementById("site-menu");
    if (menu) menu.open = false;
  });
});
document.addEventListener("keydown", function (e) {
  if (e.key === "Escape") {
    var menu = document.getElementById("site-menu");
    if (menu) menu.open = false;
  }
});

(function () {
  var screen = document.getElementById("call-screen");
  if (!screen || !screen.dataset.call) return;
  var callId = screen.dataset.call, mode = screen.dataset.mode;
  var lines = document.getElementById("call-lines");
  var statusEl = document.getElementById("live-status");
  var ws = null, room = null, micStream = null, audioCtx = null, proc = null;

  function say(t) { if (statusEl) statusEl.textContent = t || ""; }
  function addLine(role, text) {
    if (!lines) return;
    var li = document.createElement("li");
    li.className = role;
    var who = document.createElement("span");
    var label = role === "santa" ? (lines.querySelector("li.santa span") || {}).textContent : (lines.querySelector("li.child span") || {}).textContent;
    who.textContent = label || (role === "santa" ? "Santa" : "You");
    li.appendChild(who);
    li.appendChild(document.createTextNode(" " + text));
    lines.appendChild(li);
    li.scrollIntoView({ block: "nearest" });
  }
  var partial = document.createElement("p");
  partial.id = "partial";
  if (lines && lines.parentNode) lines.parentNode.insertBefore(partial, lines.nextSibling);

  function openSocket() {
    var proto = location.protocol === "https:" ? "wss://" : "ws://";
    ws = new WebSocket(proto + location.host + "/api/calls/" + callId + "/ws");
    ws.onopen = function () { ws.send(JSON.stringify({ type: "ready" })); };
    ws.onmessage = function (m) {
      var ev; try { ev = JSON.parse(m.data); } catch (e) { return; }
      if (ev.type === "line") { partial.textContent = ""; addLine(ev.role, ev.text); }
      else if (ev.type === "partial") { partial.textContent = ev.text; }
    };
    ws.onclose = function () { ws = null; };
  }

  // Text box: send over the socket when it is open so the page (and the video) stay put.
  var textForm = document.querySelector('form[action$="/turn"]');
  if (textForm) textForm.addEventListener("submit", function (e) {
    if (!ws || ws.readyState !== 1) return;
    var input = textForm.querySelector('input[name="text"]');
    var v = input && input.value.trim();
    if (!v) return;
    e.preventDefault();
    ws.send(JSON.stringify({ type: "text", text: v }));
    input.value = "";
  });
  var endForm = document.querySelector('form[action$="/end"]');
  if (endForm) endForm.addEventListener("submit", cleanup);

  function cleanup() {
    try { if (proc) proc.disconnect(); } catch (e) {}
    try { if (audioCtx) audioCtx.close(); } catch (e) {}
    try { if (micStream) micStream.getTracks().forEach(function (t) { t.stop(); }); } catch (e) {}
    try { if (room) room.disconnect(); } catch (e) {}
    try { if (ws) ws.close(); } catch (e) {}
  }
  window.addEventListener("pagehide", cleanup);

  openSocket();

  var btn = document.getElementById("live-connect");
  if (!btn) return;
  var stage = document.getElementById("santa-stage");
  var video = document.getElementById("santa-video");

  function loadLib() {
    return new Promise(function (ok, bad) {
      if (window.LivekitClient) return ok();
      var s = document.createElement("script");
      s.src = "/static/livekit-client.umd.min.js";
      s.onload = ok; s.onerror = bad;
      document.head.appendChild(s);
    });
  }

  function startMic(rate) {
    return navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, channelCount: 1 } }).then(function (stream) {
      micStream = stream;
      var AC = window.AudioContext || window.webkitAudioContext;
      try { audioCtx = new AC({ sampleRate: 16000 }); } catch (e) { audioCtx = new AC(); }
      var src = audioCtx.createMediaStreamSource(stream);
      proc = audioCtx.createScriptProcessor(4096, 1, 1);
      var sink = audioCtx.createGain(); sink.gain.value = 0;
      proc.onaudioprocess = function (e) {
        if (!ws || ws.readyState !== 1) return;
        var f = e.inputBuffer.getChannelData(0);
        var pcm = new Int16Array(f.length);
        for (var i = 0; i < f.length; i++) { var x = Math.max(-1, Math.min(1, f[i])); pcm[i] = x < 0 ? x * 0x8000 : x * 0x7fff; }
        var bytes = new Uint8Array(pcm.buffer), bin = "";
        for (var j = 0; j < bytes.length; j += 8192) bin += String.fromCharCode.apply(null, bytes.subarray(j, j + 8192));
        ws.send(JSON.stringify({ type: "audio", audio: btoa(bin), sample_rate: audioCtx.sampleRate }));
      };
      src.connect(proc); proc.connect(sink); sink.connect(audioCtx.destination);
    });
  }

  btn.addEventListener("click", function () {
    btn.disabled = true;
    say(screen.dataset.busy);
    Promise.all([loadLib(), fetch("/api/calls/" + callId + "/live", { credentials: "same-origin" }).then(function (r) {
      if (!r.ok) throw new Error("live " + r.status);
      return r.json();
    })]).then(function (res) {
      var L = window.LivekitClient, info = res[1];
      room = new L.Room({ adaptiveStream: true, dynacast: true });
      room.on(L.RoomEvent.TrackSubscribed, function (track) {
        if (track.kind === "video") { track.attach(video); stage.classList.add("live"); }
        else if (track.kind === "audio") { var a = track.attach(); a.style.display = "none"; document.body.appendChild(a); }
      });
      return room.connect(info.livekit_url, info.token).then(function () {
        if (room.startAudio) room.startAudio();
        room.remoteParticipants.forEach(function (p) {
          p.trackPublications.forEach(function (pub) {
            if (pub.track && pub.isSubscribed) {
              if (pub.track.kind === "video") { pub.track.attach(video); stage.classList.add("live"); }
              else { var a = pub.track.attach(); a.style.display = "none"; document.body.appendChild(a); }
            }
          });
        });
        say(screen.dataset.on);
        if (info.mode === "full") return room.localParticipant.setMicrophoneEnabled(true);
        return startMic();
      }).catch(function (err) {
        if (err && (err.name === "NotAllowedError" || err.name === "NotFoundError" || /Permission|getUserMedia|microphone/i.test(String(err)))) say(screen.dataset.micfail);
        else throw err;
      });
    }).catch(function (err) {
      console.error("live", err);
      btn.disabled = false;
      say(screen.dataset.fail);
    });
  });
})();
