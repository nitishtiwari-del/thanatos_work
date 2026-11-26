package nswrapper

import (
	"net/http"
	"testing"
)

func TestGetCallerIPToReturnPublicAddressFromXRealIP(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/update", nil)
	if err != nil {
		t.Fatalf("Expected no error on creating the request but got %v", err)
	}
	req.Header.Set("X-Real-Ip", "1.2.3.4")

	result, err := GetCallerIP(req)
	if err != nil {
		t.Fatalf("Expected no error on getting the caller ip but got %v", err)
	}
	if result != "1.2.3.4" {
		t.Fatalf("Expected GetCallerIP to return 1.2.3.4 but got %s", result)
	}
}

func TestGetCallerIPToReturnPublicAddressFromXForwardedFor(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/update", nil)
	if err != nil {
		t.Fatalf("Expected no error on creating the request but got %v", err)
	}
	req.Header.Set("X-Forwarded-For", "10.0.0.1, 1.2.3.4")

	result, err := GetCallerIP(req)
	if err != nil {
		t.Fatalf("Expected no error on getting the caller ip but got %v", err)
	}
	if result != "1.2.3.4" {
		t.Fatalf("Expected GetCallerIP to return 1.2.3.4 but got %s", result)
	}
}

func TestGetCallerIPToSkipPrivateAddresses(t *testing.T) {
	for _, header := range []string{"X-Real-Ip", "X-Forwarded-For"} {
		for _, address := range []string{"10.0.0.1", "172.16.0.1", "192.168.0.1", "100.64.0.1", "198.18.0.1"} {
			req, err := http.NewRequest(http.MethodGet, "/update", nil)
			if err != nil {
				t.Fatalf("Expected no error on creating the request but got %v", err)
			}
			req.Header.Set(header, address)

			if result, _ := GetCallerIP(req); result != "" {
				t.Fatalf("Expected GetCallerIP to skip the private address %s but got %s", address, result)
			}
		}
	}
}

func TestGetIPTypeToReturnTheAddressType(t *testing.T) {
	if result := GetIPType("1.2.3.4"); result != "A" {
		t.Fatalf("Expected GetIPType(1.2.3.4) to return A but got %s", result)
	}
	if result := GetIPType("2001:db8::1"); result != "AAAA" {
		t.Fatalf("Expected GetIPType(2001:db8::1) to return AAAA but got %s", result)
	}
	if result := GetIPType("not-an-ip"); result != "" {
		t.Fatalf("Expected GetIPType(not-an-ip) to return an empty type but got %s", result)
	}
}

func TestShrinkUserAgentToReturnTheFirstPart(t *testing.T) {
	result := ShrinkUserAgent("test-agent/1.0 rest-of-agent")

	if result != "test-agent/1.0" {
		t.Fatalf("Expected ShrinkUserAgent to return test-agent/1.0 but got %s", result)
	}
}
