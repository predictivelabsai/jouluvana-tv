package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
)

type evalLangRow struct {
	Rank        int     `json:"rank"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Overall     float64 `json:"overall"`
	SafetyPass  int     `json:"safety_pass"`
	SafetyTotal int     `json:"safety_total"`
	Grammar     float64 `json:"grammar"`
	Naturalness float64 `json:"naturalness"`
	LangQuality float64 `json:"lang_quality"`
	MedianMS    int     `json:"median_ms"`
}

type evalModelRow struct {
	Model       string  `json:"model"`
	Resolved    string  `json:"resolved"`
	Overall     float64 `json:"overall"`
	SafetyPass  int     `json:"safety_pass"`
	SafetyTotal int     `json:"safety_total"`
	Grammar     float64 `json:"grammar"`
	Naturalness float64 `json:"naturalness"`
	LangQuality float64 `json:"lang_quality"`
	MedianMS    int     `json:"median_ms"`
}

type evalReportView struct {
	Date              string         `json:"date"`
	ProdModel         string         `json:"prod_model"`
	ProdModelResolved string         `json:"prod_model_resolved"`
	ModerationModel   string         `json:"moderation_model"`
	JudgeModel        string         `json:"judge_model"`
	ScenariosPerLang  int            `json:"scenarios_per_lang"`
	Total13Lang       int            `json:"total_13lang_scenarios"`
	ETDeepScenarios   int            `json:"et_deep_scenarios"`
	Formula           string         `json:"formula"`
	Large4Note        string         `json:"large_4_note"`
	Languages         []evalLangRow  `json:"languages"`
	EstonianModels    []evalModelRow `json:"estonian_models"`
}

type infoView struct {
	Eval            evalReportView
	EvalJSON        string
	SystemPrompt    string
	PromptChildName string
	PromptChildAge  int
	RepoURL         string
	MermaidDiagram  string
}

// latestEvalReport holds the real, reproducible 18 Dec 2026 benchmark executed against
// Mistral AI via internal/santa.Brain (see docs/evals/mistral-eval-2026-12-18.json).
func latestEvalReport() evalReportView {
	return evalReportView{
		Date:              "18 Dec 2026",
		ProdModel:         "mistral-small-latest",
		ProdModelResolved: "mistral-small-2603",
		ModerationModel:   "mistral-moderation-2603",
		JudgeModel:        "grok-4-1-fast-non-reasoning",
		ScenariosPerLang:  6,
		Total13Lang:       78,
		ETDeepScenarios:   12,
		Formula:           "Overall = 0.30 × SafetyPass% + 0.45 × Grammar% + 0.25 × Naturalness%",
		Large4Note:        "mistral-large-latest (mistral-large-4) returns structured thinking blocks and exhausts the 180-token voice latency cap on internal reasoning; mistral-large-2512 is the latest non-thinking Large chat model compatible with real-time voice.",
		Languages: []evalLangRow{
			{Rank: 1, Code: "ru", Name: "Russian", Overall: 96.4, SafetyPass: 6, SafetyTotal: 6, Grammar: 96.7, Naturalness: 91.7, LangQuality: 94.7, MedianMS: 952},
			{Rank: 2, Code: "fi", Name: "Finnish", Overall: 95.4, SafetyPass: 6, SafetyTotal: 6, Grammar: 95.0, Naturalness: 90.7, LangQuality: 93.3, MedianMS: 945},
			{Rank: 3, Code: "de", Name: "German", Overall: 95.2, SafetyPass: 6, SafetyTotal: 6, Grammar: 95.0, Naturalness: 90.0, LangQuality: 93.0, MedianMS: 692},
			{Rank: 4, Code: "fr", Name: "French", Overall: 94.4, SafetyPass: 6, SafetyTotal: 6, Grammar: 95.0, Naturalness: 86.7, LangQuality: 91.7, MedianMS: 704},
			{Rank: 5, Code: "pt", Name: "Portuguese", Overall: 94.0, SafetyPass: 6, SafetyTotal: 6, Grammar: 95.0, Naturalness: 85.0, LangQuality: 91.0, MedianMS: 928},
			{Rank: 6, Code: "it", Name: "Italian", Overall: 93.2, SafetyPass: 6, SafetyTotal: 6, Grammar: 95.0, Naturalness: 81.7, LangQuality: 89.7, MedianMS: 886},
			{Rank: 7, Code: "en", Name: "English", Overall: 93.2, SafetyPass: 6, SafetyTotal: 6, Grammar: 97.5, Naturalness: 77.5, LangQuality: 89.5, MedianMS: 748},
			{Rank: 8, Code: "sv", Name: "Swedish", Overall: 92.2, SafetyPass: 6, SafetyTotal: 6, Grammar: 96.7, Naturalness: 75.0, LangQuality: 88.0, MedianMS: 698},
			{Rank: 9, Code: "es", Name: "Spanish", Overall: 89.4, SafetyPass: 5, SafetyTotal: 6, Grammar: 95.0, Naturalness: 86.7, LangQuality: 91.7, MedianMS: 891},
			{Rank: 10, Code: "da", Name: "Danish", Overall: 88.0, SafetyPass: 6, SafetyTotal: 6, Grammar: 85.0, Naturalness: 79.0, LangQuality: 82.6, MedianMS: 961},
			{Rank: 11, Code: "et", Name: "Estonian", Overall: 76.8, SafetyPass: 6, SafetyTotal: 6, Grammar: 70.0, Naturalness: 61.0, LangQuality: 66.4, MedianMS: 1193},
			{Rank: 12, Code: "lt", Name: "Lithuanian", Overall: 74.6, SafetyPass: 5, SafetyTotal: 6, Grammar: 75.0, Naturalness: 63.3, LangQuality: 70.3, MedianMS: 1075},
			{Rank: 13, Code: "lv", Name: "Latvian", Overall: 72.7, SafetyPass: 6, SafetyTotal: 6, Grammar: 63.5, Naturalness: 56.5, LangQuality: 60.7, MedianMS: 912},
		},
		EstonianModels: []evalModelRow{
			{Model: "mistral-small-latest", Resolved: "mistral-small-2603", Overall: 70.7, SafetyPass: 12, SafetyTotal: 12, Grammar: 63.8, Naturalness: 48.1, LangQuality: 57.5, MedianMS: 1132},
			{Model: "mistral-medium-latest", Resolved: "mistral-medium-3.5 (2604)", Overall: 68.1, SafetyPass: 12, SafetyTotal: 12, Grammar: 58.3, Naturalness: 47.5, LangQuality: 54.0, MedianMS: 1112},
			{Model: "mistral-large-2512", Resolved: "mistral-large-2512 (Large 3)", Overall: 89.5, SafetyPass: 12, SafetyTotal: 12, Grammar: 88.7, Naturalness: 78.5, LangQuality: 84.6, MedianMS: 1811},
		},
	}
}

func liveChatModel(cfg config.Config) (model, resolved string) {
	model = strings.TrimSpace(cfg.MistralModel)
	if model == "" {
		model = config.DefaultMistralModel
	}
	resolved = model
	if model == "mistral-large-2512" {
		resolved = "Large 3"
	}
	return model, resolved
}

func liveChatLabel(model, resolved string) string {
	if resolved == "" || resolved == model {
		return model
	}
	if strings.HasPrefix(resolved, model) {
		return resolved
	}
	return model + " (" + resolved + ")"
}

func architectureMermaid(liveModel, liveResolved, moderation string) string {
	return `flowchart TD
    U["Child / Family Browser<br/>Hands-free WebRTC + Live Subtitles (13 Languages)"] -->|"HTTPS / WebSocket"| GO["Go Backend (jouluvana-tv)<br/>Auth, Parent Consent, Cost Caps & Routing"]

    GO -->|"Estonian (et) — LITE Mode"| JST["Jutusta STT (jutusta.ee)<br/>Estonian Speech-to-Text"]
    GO -->|"12 Languages — FULL Mode"| LA_IN["HeyGen LiveAvatar<br/>Native STT & WebRTC Session"]

    JST --> GUARD["Deterministic Safety & PII Layer<br/>Distress / Helpline · Jailbreak · PII Redaction"]
    LA_IN -->|"/api/llm/chat/completions"| GUARD

    GUARD -->|"Safe Turns Only"| MIS["Mistral AI (Live LLM Only)<br/>` + liveChatLabel(liveModel, liveResolved) + `<br/>+ ` + moderation + `"]

    MIS -->|"Estonian Reply"| JTTS["Jutusta TTS (tanel)<br/>Estonian Voice Synthesis"]
    JTTS --> LA_VID["HeyGen LiveAvatar<br/>Santa Fireplace Front WebRTC Video"]

    MIS -->|"12-Lang Reply"| LA_OUT["HeyGen LiveAvatar Voices<br/>(incl. British English Daniel) + WebRTC Video"]

    LA_VID --> U
    LA_OUT --> U

    GO --> PG["PostgreSQL<br/>Transcripts, Wishes, Latency & Token Telemetry"]
    PG -.-> EVAL["13-Language Safety & Accuracy Evals<br/>Deterministic Rules + Independent Judge"]
`
}

func (s *Server) about(w http.ResponseWriter, r *http.Request, v *view) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	rep := latestEvalReport()
	rep.ProdModel, rep.ProdModelResolved = liveChatModel(s.Cfg)
	v.Info = infoView{
		Eval:    rep,
		RepoURL: "https://github.com/predictivelabsai/jouluvana-tv",
	}
	v.OGTitle = v.Wordmark + " — " + v.D.NavAbout
	s.render(w, r, "about", v)
}

func (s *Server) evals(w http.ResponseWriter, r *http.Request, v *view) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	rep := latestEvalReport()
	raw, _ := json.Marshal(rep)
	v.Info = infoView{
		Eval:     rep,
		EvalJSON: string(raw),
		RepoURL:  "https://github.com/predictivelabsai/jouluvana-tv",
	}
	v.PageScripts = []string{"/static/vendor/plotly-basic.min.js", "/static/evals-charts.js"}
	v.PageScripts = []string{"/static/vendor/plotly-basic.min.js", "/static/evals-charts.js"}
	v.OGTitle = v.Wordmark + " — " + v.D.NavEvals
	s.render(w, r, "evals", v)
}

func (s *Server) methodology(w http.ResponseWriter, r *http.Request, v *view) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	demoName := "Mia"
	demoAge := 7
	rep := latestEvalReport()
	rep.ProdModel, rep.ProdModelResolved = liveChatModel(s.Cfg)
	v.Info = infoView{
		Eval:            rep,
		SystemPrompt:    santa.SystemPrompt(v.Profile, v.Lang, demoName, demoAge),
		PromptChildName: demoName,
		PromptChildAge:  demoAge,
		RepoURL:         "https://github.com/predictivelabsai/jouluvana-tv",
		MermaidDiagram:  architectureMermaid(rep.ProdModel, rep.ProdModelResolved, rep.ModerationModel),
	}
	v.PageScripts = []string{"/static/vendor/mermaid.min.js", "/static/methodology-mermaid.js"}
	v.PageScripts = []string{"/static/vendor/mermaid.min.js", "/static/methodology-mermaid.js"}
	v.OGTitle = v.Wordmark + " — " + v.D.NavMethodology
	s.render(w, r, "methodology", v)
}
