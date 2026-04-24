package chinamobile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type IoTAuthentication struct {
	iotAccessId  string
	iotSecretKey string
	token        string
}

func NewIoTAuthentication(iotAccessId, iotSecretKey string) *IoTAuthentication {
	auth := &IoTAuthentication{
		iotAccessId:  iotAccessId,
		iotSecretKey: iotSecretKey,
	}
	auth.generateToken()
	return auth
}

func (a *IoTAuthentication) generateToken() {
	hash1 := sha256.Sum256([]byte(a.iotSecretKey))
	hash1Hex := hex.EncodeToString(hash1[:])

	combined := a.iotAccessId + hash1Hex
	hash2 := sha256.Sum256([]byte(combined))
	hash2Hex := hex.EncodeToString(hash2[:])

	password := hash2Hex[4:20]

	a.token = fmt.Sprintf(`{"tenant":"%s","password":"%s"}`, a.iotAccessId, password)
}

func (a *IoTAuthentication) GetToken() string {
	return a.token
}

func (a *IoTAuthentication) GetMethodName() string {
	return "iot-auth"
}

