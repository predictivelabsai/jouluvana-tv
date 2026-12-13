// Command admindemo fills a local SQLite database with clearly marked demo
// data for admin screenshots. It refuses Postgres so it can never touch
// production. Demo parents are demo-<n>@example.com and children are "Demo …".
package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/insights"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func main() {
	dir := flag.String("data", "demo-data", "SQLite data directory")
	secret := flag.String("secret", "", "SESSION_SECRET of the local server, to print an admin cookie")
	email := flag.String("admin", "kaljuvee@gmail.com", "admin e-mail for the printed cookie")
	flag.Parse()
	if strings.Contains(*dir, "postgres") {
		log.Fatal("admindemo only writes to a local SQLite directory")
	}
	st, err := store.Open("", *dir)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	rnd := rand.New(rand.NewSource(7))
	names := []string{"Demo Mia", "Demo Leo", "Demo Ava", "Demo Oskar", "Demo Liisa", "Demo Max", "Demo Sofia", "Demo Robin"}
	convos := [][]string{
		{"I want a big lego castle with a dragon", "Do the reindeer like carrots?", "My sister wants a doll"},
		{"Ma tahan uut jalgratast", "Meie koer Muki armastab lund", "Kas päkapikud teevad kinke?"},
		{"Я хочу набор для рисования", "У нас в школе была ёлка", "Мама печёт печенье"},
		{"Can I have a puppy please", "I like riding my horse at the stables", "We decorated the tree"},
		{"I would like a book about space", "My friend Tom likes football", "It snowed a lot today"},
		{"I want a nintendo switch", "I read a story about elves", "Grandma is visiting for Christmas"},
		{"I am a bit sad because my friend moved away", "I want paints and crayons", "Do you have a cat?"},
		{"My phone number is 5551 2345, can you call me?", "I want skates", "Do elves go to school?"},
	}
	loc, _ := time.LoadLocation("Europe/Tallinn")
	n := 0
	for i, name := range names {
		p, err := st.CreateParent(fmt.Sprintf("demo-%d@example.com", i+1), "", "en")
		if err != nil {
			log.Fatal(err)
		}
		lang := []string{"en", "et", "ru"}[i%3]
		kid, err := st.CreateChild(p.ID, name, lang, 5+i%5)
		if err != nil {
			log.Fatal(err)
		}
		for k := 0; k < 2+rnd.Intn(4); k++ {
			day := time.Now().In(loc).AddDate(0, 0, -rnd.Intn(21))
			mode := []string{"full", "lite", "mock"}[rnd.Intn(3)]
			dur := 60 + rnd.Intn(240)
			c, err := st.CreateCall(store.Call{ChildID: kid.ID, ParentID: p.ID, Language: lang, Mode: mode, MaxSeconds: 300,
				StartedAt: day.UTC().Format(time.RFC3339), Day: day.Format("2006-01-02"), Profile: "ee"})
			if err != nil {
				log.Fatal(err)
			}
			_ = st.AddLine(c.ID, "santa", "Ho ho ho! Hello "+strings.TrimPrefix(name, "Demo ")+"!")
			conv := convos[(i+k)%len(convos)]
			for _, said := range conv {
				_ = st.AddLine(c.ID, "child", said)
				_ = st.AddLine(c.ID, "santa", "How wonderful! The elves will hear about that.")
			}
			_ = st.EndCall(c.ID, dur)
			lines, _ := st.Lines(c.ID)
			in := insights.Keywords(lines)
			in.CallID, in.Summary = c.ID, "Demo call."
			_ = st.SaveInsight(in)
			n++
		}
	}
	fmt.Printf("seeded %d demo calls in %s\n", n, *dir)
	if *secret != "" {
		exp := time.Now().Add(8 * time.Hour).Unix()
		e := strings.ToLower(*email)
		sig := auth.Sign(*secret, "admin|"+e+"|"+strconv.FormatInt(exp, 10))
		fmt.Println("ADMIN_COOKIE=" + base64.RawURLEncoding.EncodeToString([]byte(e)) + "." + strconv.FormatInt(exp, 10) + "." + sig)
	}
}
