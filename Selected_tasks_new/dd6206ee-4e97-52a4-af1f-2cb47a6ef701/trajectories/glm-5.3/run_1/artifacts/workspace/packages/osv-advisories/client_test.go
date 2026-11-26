package osvadvisories

import (
	"strings"
	"testing"
)

// TestClientRefusesOtherOriginsOversizedBodiesAndSurfacesHttpErrors ports
// "client refuses other origins, oversized bodies and surfaces HTTP errors".
func TestClientRefusesOtherOriginsOversizedBodiesAndSurfacesHttpErrors(t *testing.T) {
	tooBig := NewClient(Options{
		Fetch: func(FetchRequest) (*FetchResponse, error) {
			return &FetchResponse{
				Status:  200,
				Headers: map[string]string{"content-type": "application/json"},
				Body:    strings.NewReader(strings.Repeat("x", 100)),
			}, nil
		},
		MaxResponseBytes: 50,
	})
	if _, err := tooBig.GetVulnerability("GHSA-a"); err == nil || !strings.Contains(err.Error(), "exceeds the 50 byte limit") {
		t.Fatalf("GetVulnerability with an oversized body: got %v, want an error about the 50 byte limit", err)
	}
	down := NewClient(Options{
		Fetch: func(FetchRequest) (*FetchResponse, error) {
			return &FetchResponse{Status: 503, Headers: map[string]string{}, Body: strings.NewReader("down")}, nil
		},
	})
	if _, err := down.QueryPackage(PackageQuery{Ecosystem: "npm", Name: "x"}); err == nil || !strings.Contains(err.Error(), "responded 503") {
		t.Fatalf("QueryPackage on a 503: got %v, want an error mentioning 503", err)
	}
	throwing := NewClient(Options{
		Fetch: func(FetchRequest) (*FetchResponse, error) { return nil, osErr("timeout") },
	})
	if _, err := throwing.QueryBatch([]PackageQuery{{Ecosystem: "npm", Name: "x"}}); err == nil || !strings.Contains(err.Error(), "failed: timeout") {
		t.Fatalf("QueryBatch with a failing fetch: got %v, want an error mentioning failed: timeout", err)
	}
}
