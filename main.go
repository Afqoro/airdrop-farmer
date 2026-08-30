package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Afqoro/airdrop-farmer/internal/classify"
	"github.com/Afqoro/airdrop-farmer/internal/feed"
	"github.com/Afqoro/airdrop-farmer/internal/notify"
	"github.com/Afqoro/airdrop-farmer/internal/state"
)

const maxNotify = 10 // batas item per notifikasi biar nggak spam

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[airdrop-farmer] ")

	var (
		mode     = flag.String("mode", "once", "once | daemon")
		interval = flag.Duration("interval", 30*time.Minute, "poll interval (daemon mode)")
		feeds    = flag.String("feeds", "https://decrypt.co/feed,https://cointelegraph.com/rss", "comma-separated RSS/Atom feed URLs")
		keywords = flag.String("keywords", "airdrop", "comma-separated keyword filter (kosong = semua item)")
		tgToken  = flag.String("tg-token", os.Getenv("TG_BOT_TOKEN"), "Telegram bot token (atau env TG_BOT_TOKEN)")
		tgChat   = flag.String("tg-chat", os.Getenv("TG_CHAT_ID"), "Telegram chat ID (atau env TG_CHAT_ID)")
		stateDir = flag.String("state", defaultStatePath(), "path file state JSON")
	)
	flag.Parse()

	if *mode != "once" && *mode != "daemon" {
		log.Fatalf("mode tidak valid: %q (pilih once atau daemon)", *mode)
	}

	kws := splitAndTrim(*keywords)
	urls := splitAndTrim(*feeds)

	store, err := state.Load(*stateDir)
	if err != nil {
		log.Fatalf("load state: %v", err)
	}
	tg := &notify.Telegram{Token: *tgToken, ChatID: *tgChat}

	run := func() {
		items, errs := feed.FetchAll(urls)
		for _, e := range errs {
			log.Printf("feed warn: %v", e)
		}

		var fresh []feed.Item
		for _, it := range items {
			if store.HasSeen(it.Link) || !matchAny(it.Title, kws) {
				continue
			}
			fresh = append(fresh, it)
			store.Mark(it.Link)
		}

		if len(fresh) == 0 {
			log.Printf("tidak ada item baru (total di-feed: %d)", len(items))
			return
		}

		limited := fresh
		note := ""
		if len(limited) > maxNotify {
			limited = limited[:maxNotify]
			note = fmt.Sprintf("\n(+%d lainnya di-skip notifikasi, tapi sudah ditandai seen)", len(fresh)-maxNotify)
		}

		// Klasifikasi tiap item untuk penanda kelayakan garap.
		var actionable, spec, unclear int
		for _, it := range limited {
			lvl, _ := classify.Classify(it.Title)
			switch lvl {
			case classify.Actionable:
				actionable++
			case classify.Speculation:
				spec++
			default:
				unclear++
			}
		}

		var sb strings.Builder
		fmt.Fprintf(&sb, "🪂 %d item baru — ✅%d actionable, ⚠️%d spekulasi, ❔%d belum jelas:\n",
			len(fresh), actionable, spec, unclear)
		for i, it := range limited {
			lvl, hits := classify.Classify(it.Title)
			icon := classify.Icon(lvl)
			label := classify.Label(lvl)
			detail := ""
			if len(hits) > 0 {
				detail = fmt.Sprintf(" (sinyal: %s)", strings.Join(hits, ", "))
			}
			fmt.Fprintf(&sb, "\n%d. %s %s\n%s%s\n%s", i+1, icon, it.Title, label, detail, it.Link)
		}
		sb.WriteString(note)

		fmt.Println(sb.String())
		if err := tg.Send(sb.String()); err != nil {
			log.Printf("telegram: %v", err)
		}
		if err := store.Save(*stateDir); err != nil {
			log.Printf("save state: %v", err)
		}
	}

	if *mode == "daemon" {
		log.Printf("daemon mode: poll tiap ~%s (dengan jitter)", *interval)
		for {
			run()
			time.Sleep(jitter(*interval))
		}
	}
	run()
}

// jitter menambah variasi acak ±6% biar interval poll nggak terlalu metronomik.
func jitter(d time.Duration) time.Duration {
	spread := d / 8
	if spread <= 0 {
		return d
	}
	delta := time.Duration(rand.Int63n(int64(2*spread))) - spread
	return d + delta
}

func splitAndTrim(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func matchAny(title string, kws []string) bool {
	if len(kws) == 0 {
		return true
	}
	t := strings.ToLower(title)
	for _, k := range kws {
		if strings.Contains(t, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

func defaultStatePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "state.json"
	}
	return filepath.Join(home, ".airdrop-farmer", "state.json")
}
