package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestHealthDemoPlan(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["agente"] != "ara1908" || health["porta"] != float64(19080) {
		t.Errorf("health = %v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo PlanResult
	json.NewDecoder(resp.Body).Decode(&demo)
	if demo.Loaves != 2 || demo.FlourG <= 0 {
		t.Errorf("demo = %+v", demo)
	}
	resp, _ = http.Post(srv.URL+"/api/plan", "application/json",
		strings.NewReader(`{"loaves":1,"loaf_weight_g":500,"hydration_pct":65,"salt_pct":2,"yeast_pct":1,"temp_c":24,"start_at":"08:00"}`))
	if resp.StatusCode != 200 {
		t.Errorf("plan status %d", resp.StatusCode)
	}
	resp, _ = http.Post(srv.URL+"/api/plan", "application/json", strings.NewReader(`{"loaves":0}`))
	if resp.StatusCode != 400 {
		t.Errorf("bad plan status %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/")
	buf := make([]byte, 65536)
	n, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "ARA 1908") {
		t.Error("home page missing title")
	}
}

func TestTrilingualKeysAndReadmes(t *testing.T) {
	start := strings.Index(pageHTML, "const I18N=") + len("const I18N=")
	end := strings.Index(pageHTML[start:], ";\nlet lang") + start
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(pageHTML[start:end]), &dicts); err != nil {
		t.Fatal(err)
	}
	keys := func(m map[string]string) []string {
		out := []string{}
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	en := keys(dicts["en"])
	if len(en) < 15 {
		t.Fatalf("only %d en keys", len(en))
	}
	if strings.Join(en, ",") != strings.Join(keys(dicts["pt"]), ",") ||
		strings.Join(en, ",") != strings.Join(keys(dicts["es"]), ",") {
		t.Error("i18n key sets differ")
	}
	for _, lang := range []string{"en", "pt", "es"} {
		if !strings.Contains(pageHTML, `data-lang="`+lang+`"`) {
			t.Errorf("missing selector %s", lang)
		}
	}
	if !strings.Contains(pageHTML, `localStorage.getItem("ara1908-lang")`) ||
		!strings.Contains(pageHTML, `||"en"`) {
		t.Error("missing localStorage/english default")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), g) {
				t.Errorf("%s missing link %s", f, g)
			}
		}
	}
}
