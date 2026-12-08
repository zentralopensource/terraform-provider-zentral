package provider

import "testing"

func TestACMEIssuerDefaultKeySize(t *testing.T) {
	for keyType, want := range map[string]int64{"ECSECPrimeRandom": 384, "RSA": 2048} {
		if got := acmeIssuerDefaultKeySize(keyType); got != want {
			t.Errorf("%s: got %d, want %d", keyType, got, want)
		}
	}
}
