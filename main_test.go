package main

import (
	"net"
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
