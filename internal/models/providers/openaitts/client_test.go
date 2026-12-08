package openaitts

import "testing"

func TestSpeechURLKeepsVendorVersionSegment(t *testing.T) {
	cases := map[string]string{
		// Alibaba documents .../compatible-mode/v1; appending /v1 again makes
		// DashScope answer 400 InvalidParameter "url error".
		"https://token-plan.cn-beijing.maas.aliyuncs.com/compatible-mode/v1": "https://token-plan.cn-beijing.maas.aliyuncs.com/compatible-mode/v1/audio/speech",
		"https://api.openai.com/v1":   "https://api.openai.com/v1/audio/speech",
		"https://api.openai.com/v1/":  "https://api.openai.com/v1/audio/speech",
		"https://api.openai.com":      "https://api.openai.com/v1/audio/speech",
		"https://gw.example.com/v1beta": "https://gw.example.com/v1beta/audio/speech",
		"http://192.168.1.9:8000":     "http://192.168.1.9:8000/v1/audio/speech",
	}
	for base, want := range cases {
		if got := speechURL(base); got != want {
			t.Errorf("speechURL(%q) = %q, want %q", base, got, want)
		}
	}
}