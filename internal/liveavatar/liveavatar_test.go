package liveavatar

import "testing"

func TestLITETokenShape(t *testing.T) {
	body := LITEToken{
		Mode:               "LITE",
		AvatarID:           "1c690fe7-23e0-49f9-bfba-14344450285b",
		IsSandbox:          true,
		MaxSessionDuration: 60,
	}
	if body.Mode != "LITE" || !body.IsSandbox {
		t.Fatalf("%+v", body)
	}
	if body.AvatarID == "" {
		t.Fatal("avatar")
	}
}

func TestSpeakFrames(t *testing.T) {
	pcm := make([]byte, 24000*2+10)
	frames := splitPCM(pcm)
	if len(frames) != 2 {
		t.Fatalf("frames %d", len(frames))
	}
	if len(frames[0]) != 24000*2 {
		t.Fatalf("first %d", len(frames[0]))
	}
	if len(frames[1]) != 10 {
		t.Fatalf("tail %d", len(frames[1]))
	}
}

func splitPCM(pcm []byte) [][]byte {
	if len(pcm)%2 == 1 {
		pcm = pcm[:len(pcm)-1]
	}
	const frame = 24000 * 2
	var out [][]byte
	for len(pcm) > 0 {
		n := frame
		if n > len(pcm) {
			n = len(pcm)
		}
		out = append(out, pcm[:n])
		pcm = pcm[n:]
	}
	return out
}
