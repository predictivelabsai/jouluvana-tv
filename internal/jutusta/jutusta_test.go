package jutusta

import "testing"

func TestURLs(t *testing.T) {
	c := Client{Key: "sk_jt_test", Base: "https://jutusta.ee/api/v1", Voice: "tanel"}
	stt, err := c.STTURL("et")
	if err != nil {
		t.Fatal(err)
	}
	if stt != "wss://jutusta.ee/api/v1/speech-to-text/realtime?audio_format=pcm_16000&commit_strategy=vad&language_code=et&vad_silence_threshold_secs=0.8" &&
		!containsAll(stt, "wss://jutusta.ee/api/v1/speech-to-text/realtime", "language_code=et", "commit_strategy=vad") {
		t.Fatal(stt)
	}
	tts, err := c.TTSURL("", "en")
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(tts, "/text-to-speech/tanel/stream-input", "language=en") {
		t.Fatal(tts)
	}
	if _, err := (Client{}).STTURL("et"); err != ErrNoKey {
		t.Fatal(err)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !contains(s, p) {
			return false
		}
	}
	return true
}

func contains(s, part string) bool {
	return len(s) >= len(part) && (s == part || len(part) == 0 || (len(s) > 0 && (indexOf(s, part) >= 0)))
}

func indexOf(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}
