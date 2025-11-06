package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"razorpay-demo/utils"
	"testing"

	"github.com/gin-gonic/gin"
)

// Setup gin for testing
func setupRouter() *gin.Engine {
	r := gin.Default()
	r.POST("/create-order", CreateOrder)
	r.POST("/verify-payment", VerifyPayment)
	return r
}

func TestVerifyPayment_ValidSignature(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := setupRouter()

	orderID := "order_123"
	paymentID := "pay_456"
	secret := "test_secret"

	// Generate a valid signature
	validSig := utils.GenerateTestSignature(orderID, paymentID, secret)
	os.Setenv("RAZORPAY_KEY_SECRET", secret)

	reqBody := map[string]string{
		"razorpay_order_id":   orderID,
		"razorpay_payment_id": paymentID,
		"razorpay_signature":  validSig,
	}
	body, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/verify-payment", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

}
