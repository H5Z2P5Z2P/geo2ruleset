package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xxxbrian/surge-geosite/internal/komari"
)

func TestKomariRenderLoon(t *testing.T) {
	cidrs := []komari.IPCIDR{
		{IP: "1.2.3.4/32", IsIPv6: false},
		{IP: "2001:db8::/64", IsIPv6: true},
	}

	gotPlain := komari.RenderLoon(cidrs, false)
	wantPlain := "IP-CIDR,1.2.3.4/32\nIP-CIDR6,2001:db8::/64"
	if gotPlain != wantPlain {
		t.Fatalf("plain 输出不匹配: got=%q want=%q", gotPlain, wantPlain)
	}

	gotNoResolve := komari.RenderLoon(cidrs, true)
	wantNoResolve := "IP-CIDR,1.2.3.4/32,no-resolve\nIP-CIDR6,2001:db8::/64,no-resolve"
	if gotNoResolve != wantNoResolve {
		t.Fatalf("no-resolve 输出不匹配: got=%q want=%q", gotNoResolve, wantNoResolve)
	}
}

func TestGeoIPLoonLANEndpoint(t *testing.T) {
	srv := NewServer(nil, nil, nil, Config{})
	mux := http.NewServeMux()
	srv.SetupRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/geoip/loon/lan", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200, 实际 %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "DOMAIN-SUFFIX,local") || !strings.Contains(body, "IP-CIDR,192.168.0.0/16") || strings.Contains(body, "no-resolve") {
		t.Fatalf("LAN 默认输出不符合预期:\n%s", body)
	}

	reqNR := httptest.NewRequest(http.MethodGet, "/geoip/loon/lan?no-resolve=true", nil)
	recNR := httptest.NewRecorder()
	mux.ServeHTTP(recNR, reqNR)
	if !strings.Contains(recNR.Body.String(), "IP-CIDR,192.168.0.0/16,no-resolve") {
		t.Fatalf("LAN no-resolve 输出不符合预期:\n%s", recNR.Body.String())
	}
}
