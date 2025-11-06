package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestVerifyRazorpaySignature(t *testing.T) {
	orderID := "order_123"
	paymentID := "pay_456"
	secret := "test_secret"

	// Create a valid signature manually
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(orderID + "|" + paymentID))
	validSignature := hex.EncodeToString(h.Sum(nil))

	// Should pass for valid signature
	if !VerifyRazorpaySignature(orderID, paymentID, validSignature, secret) {
		t.Errorf("Expected signature to be valid")
	}

	// Should fail for invalid signature
	invalidSig := "wrong_signature"
	if VerifyRazorpaySignature(orderID, paymentID, invalidSig, secret) {
		t.Errorf("Expected signature to be invalid")
	}
}
