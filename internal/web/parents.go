package web

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// A device session ("jv_session") lets a child call Santa. The parent area needs
// a second, short cookie ("jv_unlock") that only a fresh password or Google
// sign-in creates, so a child holding the device cannot open it.
const unlockTTL = 30 * time.Minute

// maxCallerAge is the highest age accepted for a caller profile. Adults may call Santa too.
const maxCallerAge = 120

func (s *Server) unlockParent(w http.ResponseWriter, parentID string) error {
	raw, err := s.Store.CreateUnlock(parentID, unlockTTL)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: "jv_unlock", Value: raw, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: int(unlockTTL.Seconds()),
	})
	return nil
}

func (s *Server) lockParent(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("jv_unlock"); err == nil {
		_ = s.Store.DeleteUnlock(c.Value)
		http.SetCookie(w, &http.Cookie{Name: "jv_unlock", Value: "", Path: "/", MaxAge: -1})
	}
}

// unlockedParent is the signed-in parent whose parent mode is still open.
func (s *Server) unlockedParent(w http.ResponseWriter, r *http.Request) *store.Parent {
	c, err := r.Cookie("jv_unlock")
	if err != nil || c.Value == "" {
		return nil
	}
	dev := s.parent(r)
	if dev == nil {
		return nil
	}
	p, err := s.Store.ParentByUnlock(c.Value, unlockTTL)
	if err != nil || p.ID != dev.ID {
		return nil
	}
	http.SetCookie(w, &http.Cookie{
		Name: "jv_unlock", Value: c.Value, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: int(unlockTTL.Seconds()),
	})
	return &p
}

// guardParent returns the parent or answers the request: a redirect for page
// loads, 401 for everything else. Every parent route and action goes through it.
func (s *Server) guardParent(w http.ResponseWriter, r *http.Request, v *view) *store.Parent {
	if p := s.unlockedParent(w, r); p != nil {
		w.Header().Set("Cache-Control", "no-store")
		return p
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodGet && !strings.Contains(r.Header.Get("Accept"), "application/json") {
		to := langPath(v.Lang, "/parents")
		if strings.HasPrefix(r.URL.Path, "/"+v.Lang+"/parents/") {
			to += "?next=" + r.URL.Path
		}
		http.Redirect(w, r, to, http.StatusFound)
		return nil
	}
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return nil
}

func safeParentNext(next, lang string) string {
	if strings.HasPrefix(next, "/"+lang+"/parents/") && !strings.ContainsAny(next, "\r\n\\") && !strings.Contains(next, "//") {
		return next
	}
	return langPath(lang, "/parents")
}

type pKid struct {
	Child     store.Child
	Emoji     string
	Hue       int
	Calls     []pCall
	Wishes    []wishCard
	LastCall  string
	NumCalls  int
	NumWishes int
}

type pCall struct {
	At, ID, When, Duration, ChildName, Emoji, Preview, Lang, Mode string
	Hue, Lines                                                    int
	Flags                                                         []pFlag
}

type pStats struct{ Kids, Calls, Wishes, Minutes int }

type parView struct {
	Tab          string
	Kids         []pKid
	Kid          pKid
	Calls        []pCall
	Letters      []store.Letter
	Stats        pStats
	HasPassword  bool
	GoogleLinked bool
	Next         string
}

func (s *Server) parentsRoute(w http.ResponseWriter, r *http.Request, v *view, tail string) {
	v.BodyClass = "pa"
	v.NavMode = "parent"
	v.GoogleOn = s.Cfg.GoogleEnabled()
	v.OGTitle = v.Wordmark + " — " + v.D.P.Area
	switch {
	case tail == "" || tail == "/":
		s.parentEntry(w, r, v)
		return
	case tail == "/unlock":
		s.unlock(w, r, v)
		return
	}
	p := s.guardParent(w, r, v)
	if p == nil {
		return
	}
	v.Email = p.Email
	v.LoggedIn = true
	v.Nav = parentNav(v)
	v.Par.Next = ""
	switch {
	case tail == "/calls" && r.Method == http.MethodGet:
		s.parentCalls(w, r, v, p)
	case tail == "/gifts" && r.Method == http.MethodGet:
		s.parentGifts(w, r, v, p)
	case tail == "/settings" && r.Method == http.MethodGet:
		s.parentSettings(w, r, v, p)
	case tail == "/export" && r.Method == http.MethodGet:
		s.export(w, r, v, p)
	case tail == "/lock" && r.Method == http.MethodPost:
		s.lockAndHome(w, r, v)
	case tail == "/delete" && r.Method == http.MethodPost:
		s.deleteAccount(w, r, v, p)
	case tail == "/child" && r.Method == http.MethodPost:
		s.addChild(w, r, v, p)
	case strings.HasPrefix(tail, "/child/"):
		s.childRoute(w, r, v, p, strings.TrimPrefix(tail, "/child/"))
	case strings.HasPrefix(tail, "/call/") && r.Method == http.MethodGet:
		s.transcript(w, r, v, p, strings.TrimPrefix(tail, "/call/"))
	default:
		w.WriteHeader(http.StatusNotFound)
		s.render(w, r, "missing", v)
	}
}

func parentNav(v *view) []navLink {
	d := v.D.P
	items := []struct{ path, label string }{
		{"/parents", d.TabKids}, {"/parents/calls", d.TabCalls}, {"/parents/gifts", d.TabGifts}, {"/parents/settings", d.TabSettings},
	}
	var out []navLink
	for _, it := range items {
		out = append(out, navLink{Href: langPath(v.Lang, it.path), Label: it.label, Current: v.Rest == it.path})
	}
	return out
}

// parentEntry is /parents: the dashboard when unlocked, the unlock page when
// this device is signed in but locked, and the sign-in page otherwise.
func (s *Server) parentEntry(w http.ResponseWriter, r *http.Request, v *view) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if p := s.unlockedParent(w, r); p != nil {
		v.Email, v.LoggedIn = p.Email, true
		v.Nav = parentNav(v)
		s.parentKids(w, r, v, p)
		return
	}
	if s.parent(r) != nil {
		v.Par.Next = safeParentNext(r.URL.Query().Get("next"), v.Lang)
		v.LoggedIn = true
		s.render(w, r, "unlock", v)
		return
	}
	s.render(w, r, "parentgate", v)
}

func (s *Server) unlock(w http.ResponseWriter, r *http.Request, v *view) {
	dev := s.parent(r)
	if dev == nil {
		if r.Method == http.MethodGet {
			http.Redirect(w, r, langPath(v.Lang, "/parents"), http.StatusFound)
			return
		}
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	v.LoggedIn = true
	v.Par.Next = safeParentNext(r.FormValue("next"), v.Lang)
	if r.Method != http.MethodPost {
		s.render(w, r, "unlock", v)
		return
	}
	if !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	if !auth.CheckPassword(dev.PasswordHash, r.FormValue("password")) {
		v.FormError = v.D.P.ErrUnlock
		w.WriteHeader(http.StatusUnauthorized)
		s.render(w, r, "unlock", v)
		return
	}
	if err := s.unlockParent(w, dev.ID); err != nil {
		v.FormError = v.D.ErrGeneric
		s.render(w, r, "unlock", v)
		return
	}
	http.Redirect(w, r, v.Par.Next, http.StatusFound)
}

func (s *Server) lockAndHome(w http.ResponseWriter, r *http.Request, v *view) {
	if !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	s.lockParent(w, r)
	http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
}

func (s *Server) tz(v *view) *time.Location {
	name := "Europe/Tallinn"
	if v.Profile == "intl" {
		name = "Europe/London"
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

func (s *Server) fmtWhen(v *view, ts string) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	t = t.In(s.tz(v))
	if v.Lang == "en" {
		return t.Format("2 Jan 2006, 15:04")
	}
	return t.Format("02.01.2006 15:04")
}

func fmtDur(sec int) string {
	if sec <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return string(r)
}

func (s *Server) buildKid(v *view, k store.Child) pKid {
	e, h := kidFace(k.ID)
	pk := pKid{Child: k, Emoji: e, Hue: h}
	calls, _ := s.Store.CallsByChild(k.ID)
	for _, c := range calls {
		lines, _ := s.Store.Lines(c.ID)
		preview := ""
		for _, ln := range lines {
			if ln.Role != "santa" && strings.TrimSpace(ln.Body) != "" {
				preview = clip(ln.Body, 90)
				break
			}
		}
		if preview == "" && len(lines) > 0 {
			preview = clip(lines[0].Body, 90)
		}
		pk.Calls = append(pk.Calls, pCall{
			At: c.StartedAt, ID: c.ID, When: s.fmtWhen(v, c.StartedAt), Duration: fmtDur(c.DurationSec), ChildName: k.FirstName,
			Emoji: e, Hue: h, Preview: preview, Lang: strings.ToUpper(c.Language), Mode: c.Mode, Lines: len(lines),
			Flags: s.callFlags(c.ID, v.Lang),
		})
	}
	pk.NumCalls = len(pk.Calls)
	if len(calls) > 0 {
		pk.LastCall = s.fmtWhen(v, calls[0].StartedAt)
	}
	wishes, _ := s.Store.Wishes(k.ID)
	for _, wi := range wishes {
		gifts, _ := s.Store.Gifts(wi.ID)
		pk.Wishes = append(pk.Wishes, wishCard{Wish: wi, Gifts: gifts})
	}
	pk.NumWishes = len(pk.Wishes)
	return pk
}

// loadParent fills every list the dashboard tabs need, newest calls first.
func (s *Server) loadParent(v *view, p *store.Parent) {
	kids, _ := s.Store.Children(p.ID)
	sec := 0
	for _, k := range kids {
		pk := s.buildKid(v, k)
		v.Par.Kids = append(v.Par.Kids, pk)
		v.Par.Stats.Wishes += pk.NumWishes
		calls, _ := s.Store.CallsByChild(k.ID)
		for _, c := range calls {
			sec += c.DurationSec
		}
		v.Par.Calls = append(v.Par.Calls, pk.Calls...)
	}
	v.Par.Stats.Kids = len(kids)
	v.Par.Stats.Calls = len(v.Par.Calls)
	v.Par.Stats.Minutes = (sec + 30) / 60
	sort.SliceStable(v.Par.Calls, func(i, j int) bool { return v.Par.Calls[i].At > v.Par.Calls[j].At })
	if len(v.Par.Calls) > 60 {
		v.Par.Calls = v.Par.Calls[:60]
	}
	v.Par.Letters, _ = s.Store.Letters(p.ID)
}

func (s *Server) parentKids(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent) {
	v.Par.Tab = "kids"
	s.loadParent(v, p)
	s.render(w, r, "pkids", v)
}

func (s *Server) parentCalls(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent) {
	v.Par.Tab = "calls"
	s.loadParent(v, p)
	s.render(w, r, "pcalls", v)
}

func (s *Server) parentGifts(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent) {
	v.Par.Tab = "gifts"
	s.loadParent(v, p)
	s.render(w, r, "pgifts", v)
}

func (s *Server) parentSettings(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent) {
	v.Par.Tab = "settings"
	s.loadParent(v, p)
	v.Par.HasPassword = strings.TrimSpace(p.PasswordHash) != ""
	v.Par.GoogleLinked = s.Store.HasIdentity(p.ID, "google")
	s.render(w, r, "psettings", v)
}

func (s *Server) failParent(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent, msg string) {
	v.FormError = msg
	s.loadParent(v, p)
	v.Par.Tab = "kids"
	w.WriteHeader(http.StatusBadRequest)
	s.render(w, r, "pkids", v)
}

func (s *Server) addChild(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent) {
	if !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	name, ok := cleanName(r.FormValue("name"))
	age, err := strconv.Atoi(strings.TrimSpace(r.FormValue("age")))
	lang := r.FormValue("language")
	if !ok {
		s.failParent(w, r, v, p, v.D.ErrName)
		return
	}
	if err != nil || age < 1 || age > maxCallerAge {
		s.failParent(w, r, v, p, v.D.ErrAge)
		return
	}
	if r.FormValue("consent") != "yes" {
		s.failParent(w, r, v, p, v.D.ErrConsent)
		return
	}
	if !validLang(lang) {
		lang = v.Lang
	}
	child, err := s.Store.CreateChild(p.ID, name, lang, age)
	if err != nil {
		s.failParent(w, r, v, p, v.D.ErrGeneric)
		return
	}
	_ = s.Store.SetConsent(child.ID, p.ID)
	s.flash(w, "saved")
	http.Redirect(w, r, langPath(v.Lang, "/parents"), http.StatusFound)
}

func (s *Server) childRoute(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent, tail string) {
	id, action, _ := strings.Cut(tail, "/")
	child, err := s.Store.Child(id, p.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodGet && action == "" {
		v.Par.Tab = "kids"
		v.Par.Kid = s.buildKid(v, child)
		v.Email = p.Email
		s.render(w, r, "pchild", v)
		return
	}
	if r.Method != http.MethodPost || !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	back := langPath(v.Lang, "/parents/child/"+child.ID)
	switch action {
	case "edit":
		name, ok := cleanName(r.FormValue("name"))
		age, aerr := strconv.Atoi(strings.TrimSpace(r.FormValue("age")))
		lang := r.FormValue("language")
		if !ok || aerr != nil || age < 1 || age > maxCallerAge || !validLang(lang) {
			v.FormError = v.D.ErrName
			if ok {
				v.FormError = v.D.ErrAge
			}
			v.Par.Tab = "kids"
			v.Par.Kid = s.buildKid(v, child)
			w.WriteHeader(http.StatusBadRequest)
			s.render(w, r, "pchild", v)
			return
		}
		if err := s.Store.UpdateChild(child.ID, p.ID, name, lang, age); err != nil {
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
	case "consent":
		if r.FormValue("consent") != "yes" {
			http.Redirect(w, r, back, http.StatusFound)
			return
		}
		_ = s.Store.SetConsent(child.ID, p.ID)
	case "delete":
		if err := s.Store.DeleteChild(child.ID, p.ID); err != nil {
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
		back = langPath(v.Lang, "/parents")
	default:
		http.NotFound(w, r)
		return
	}
	s.flash(w, "saved")
	http.Redirect(w, r, back, http.StatusFound)
}

func (s *Server) deleteAccount(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent) {
	if !s.checkCSRF(r) || r.FormValue("confirm") != "yes" {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	if err := s.Store.DeleteParent(p.ID); err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	s.lockParent(w, r)
	if c, err := r.Cookie("jv_session"); err == nil {
		_ = s.Store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "jv_session", Value: "", Path: "/", MaxAge: -1})
	s.flash(w, "deleted")
	http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
}

func (s *Server) export(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=jouluvana.txt")
	fmt.Fprintf(w, "account %s\n\n", p.Email)
	kids, _ := s.Store.Children(p.ID)
	for _, k := range kids {
		fmt.Fprintf(w, "child %s age %d lang %s consent %s\n", k.FirstName, k.Age, k.Language, k.ConsentAt)
		wishes, _ := s.Store.Wishes(k.ID)
		for _, wish := range wishes {
			fmt.Fprintf(w, "  wish %s\n", wish.Body)
		}
		calls, _ := s.Store.CallsByChild(k.ID)
		for _, c := range calls {
			fmt.Fprintf(w, "  call %s %s mode %s\n", c.StartedAt, c.Language, c.Mode)
			lines, _ := s.Store.Lines(c.ID)
			for _, ln := range lines {
				fmt.Fprintf(w, "    %s: %s\n", ln.Role, ln.Body)
			}
		}
	}
}

func (s *Server) transcript(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent, id string) {
	c, err := s.Store.CallForParent(id, p.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	child, _ := s.Store.Child(c.ChildID, p.ID)
	lines, _ := s.Store.Lines(c.ID)
	e, h := kidFace(child.ID)
	v.Par.Tab = "calls"
	v.Transcript = transcriptView{ChildName: child.FirstName, When: s.fmtWhen(v, c.StartedAt), Lines: lines}
	v.Par.Kid = pKid{Child: child, Emoji: e, Hue: h}
	v.Par.Calls = []pCall{{ID: c.ID, Duration: fmtDur(c.DurationSec), Lang: strings.ToUpper(c.Language), Mode: c.Mode, Flags: s.callFlags(c.ID, v.Lang)}}
	s.render(w, r, "ptranscript", v)
}
