package chinamobile

import (
	"encoding/json"
	"testing"
)

func TestIoTAuthentication(t *testing.T) {
	iotAccessId := "4oTEZGOQiaodAjNrZV63"
	iotSecretKey := "ac9530883246409f821671779fda2899"

	auth := NewIoTAuthentication(iotAccessId, iotSecretKey)

	if auth.GetMethodName() != "iot-auth" {
		t.Errorf("Expected method name 'iot-auth', got %s", auth.GetMethodName())
	}

	token := auth.GetToken()
	if token == "" {
		t.Fatal("Token should not be empty")
	}

	var tokenData map[string]string
	err := json.Unmarshal([]byte(token), &tokenData)
	if err != nil {
		t.Fatalf("Failed to parse token as JSON: %v", err)
	}

	if tokenData["tenant"] != iotAccessId {
		t.Errorf("Expected tenant %s, got %s", iotAccessId, tokenData["tenant"])
	}

	if len(tokenData["password"]) != 16 {
		t.Errorf("Expected password length 16, got %d", len(tokenData["password"]))
	}

	t.Logf("Generated token: %s", token)
}

func TestIoTAuthenticationConsistency(t *testing.T) {
	iotAccessId := "test-id"
	iotSecretKey := "test-key"

	auth1 := NewIoTAuthentication(iotAccessId, iotSecretKey)
	auth2 := NewIoTAuthentication(iotAccessId, iotSecretKey)

	if auth1.GetToken() != auth2.GetToken() {
		t.Error("Same credentials should generate same token")
	}
}


