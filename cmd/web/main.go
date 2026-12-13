package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/call"
	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/gifts"
	"github.com/predictivelabsai/jouluvana-tv/internal/jutusta"
	"github.com/predictivelabsai/jouluvana-tv/internal/liveavatar"
	"github.com/predictivelabsai/jouluvana-tv/internal/mistral"
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
	"github.com/predictivelabsai/jouluvana-tv/internal/web"
)

func main() {
	cfg := config.Load()
	st, err := store.Open(cfg.Database, cfg.DataDir)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	if os.Getenv("PURGE_E2E_ACCOUNTS") == "1" {
		n, err := st.PurgeE2E()
		log.Printf("purged %d e2e test accounts (err=%v)", n, err)
	}
	// One-off, idempotent clean-up: wishes stored as the child's whole sentence become short item names.
	if ch, rm, err := st.CleanWishes(santa.CleanWish); err != nil {
		log.Printf("clean wishes: %v", err)
	} else if ch+rm > 0 {
		log.Printf("clean wishes: rewrote %d, removed %d duplicates", ch, rm)
	}
	brain := santa.Brain{Mistral: &mistral.Client{
		Key: cfg.MistralKey, Base: cfg.MistralURL, Model: cfg.MistralModel, ModerationModel: cfg.ModerationModel,
	}}
	calls := call.New(st, cfg, brain, gifts.New(cfg.GiftProvider, cfg.GiftTemplate), &liveavatar.Client{
		Key: cfg.LiveAvatarKey, Base: cfg.LiveAvatarURL,
	}, &jutusta.Client{Key: cfg.JutustaKey, Base: cfg.JutustaURL, Voice: cfg.JutustaVoice})
	srv, err := web.New(st, cfg, calls)
	if err != nil {
		log.Fatal(err)
	}
	if cfg.AdminClassifier {
		go srv.RunClassifier(context.Background())
	}
	addr := cfg.Host + ":" + cfg.Port
	log.Printf("jouluvana listening on %s", addr)
	server := &http.Server{
		Addr: addr, Handler: srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
