package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/miekg/dns"
)

func TestFirstA(t *testing.T) {
	a := &dns.A{A: net.ParseIP("192.0.2.1")}
	cname := &dns.CNAME{Target: "example.com."}

	tests := []struct {
		name    string
		answer  []dns.RR
		want    string
		wantErr bool
	}{
		{"A record", []dns.RR{a}, "192.0.2.1", false},
		{"CNAME then A", []dns.RR{cname, a}, "192.0.2.1", false},
		{"only CNAME", []dns.RR{cname}, "", true},
		{"empty answer", nil, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := firstA(&dns.Msg{Answer: tt.answer})
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %q, %v; want %q, error: %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestUpdateDNSRecord(t *testing.T) {
	const newIP = "192.0.2.9"
	oldA := `{"id":"a1","type":"A","content":"192.0.2.1"}`
	currentA := `{"id":"a1","type":"A","content":"192.0.2.9"}`

	tests := []struct {
		name      string
		aRecords  string
		wantPatch bool
		wantErr   bool
	}{
		{"changed ip", oldA, true, false},
		{"already current", currentA, false, false},
		{"no A record", "", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patched := false
			mux := http.NewServeMux()
			reply := func(w http.ResponseWriter, result string) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"success":true,"result":%s}`, result)
			}
			mux.HandleFunc("GET /zones", func(w http.ResponseWriter, _ *http.Request) {
				reply(w, `[{"id":"z1"}]`)
			})
			mux.HandleFunc("GET /zones/z1/dns_records", func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("type"); got != "A" {
					t.Errorf("listed records of type %q, want A", got)
				}
				reply(w, "["+tt.aRecords+"]")
			})
			// Only PATCH is served: a PUT would reset the record's other settings.
			mux.HandleFunc("PATCH /zones/z1/dns_records/a1", func(w http.ResponseWriter, r *http.Request) {
				patched = true
				var got map[string]any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Error(err)
				}
				want := map[string]any{"name": "home.example.com", "type": "A", "content": newIP}
				if !maps.Equal(got, want) {
					t.Errorf("sent %v, want %v", got, want)
				}
				reply(w, currentA)
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()
			t.Setenv("CLOUDFLARE_BASE_URL", srv.URL+"/")
			t.Setenv("CLOUDFLARE_API_TOKEN", "test")

			err := updateDNSRecord(t.Context(), "home.example.com", newIP)
			if (err != nil) != tt.wantErr {
				t.Errorf("got error %v, want error: %v", err, tt.wantErr)
			}
			if patched != tt.wantPatch {
				t.Errorf("patched = %v, want %v", patched, tt.wantPatch)
			}
		})
	}
}
