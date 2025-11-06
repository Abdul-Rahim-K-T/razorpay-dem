package handlers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"razorpay-demo/utils"

	"github.com/gin-gonic/gin"
)

type (
	OrderRequest struct {
		Amount int `json:"amount"`
	}

	OrderResponse struct {
		OrderID string `json:"order_id"`
		Key     string `json:"key"`
		Amount  int    `json:"amount"`
	}

	VerifyRequest struct {
		RazorpayOrderID   string `json:"razorpay_order_id"`
		RazorpayPaymentID string `json:"razorpay_payment_id"`
		RazorpaySignature string `json:"razorpay_signature"`
	}
)

// Create Razorpay order
func CreateOrder(c *gin.Context) {
	var req OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Println("KEY_ID", os.Getenv("RAZORPAY_KEY_ID"))
	log.Println("KEY_SECRET:", os.Getenv("RAZORPAY_KEY_SECRET"))

	payload := map[string]interface{}{
		"amount":   req.Amount * 100, // convert to paise
		"currency": "INR",
		"receipt":  "receipt#1",
	}
	jsonData, _ := json.Marshal(payload)

	request, _ := http.NewRequest("POST", "https://api.razorpay.com/v1/orders", bytes.NewBuffer(jsonData))
	request.SetBasicAuth(os.Getenv("RAZORPAY_KEY_ID"), os.Getenv("RAZORPAY_KEY_SECRET"))
	request.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	// Log Razorpay response status and body
	var res map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode Razorpay response", "details": err.Error()})
		return
	}

	// Check if rezorpay returned an error
	if resp.StatusCode != http.StatusOK {
		c.JSON(resp.StatusCode, gin.H{"error": "Razorpay API error", "response": res})
		return
	}

	log.Printf("Razor API Error: %v\n", res)
	c.JSON(http.StatusOK, OrderResponse{
		OrderID: res["id"].(string),
		Key:     os.Getenv("RAZORPAY_KEY_ID"),
		Amount:  req.Amount * 100,
	})
}

// Verify payment signature
func VerifyPayment(c *gin.Context) {
	var body VerifyRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if utils.VerifyRazorpaySignature(body.RazorpayOrderID, body.RazorpayPaymentID, body.RazorpaySignature, os.Getenv("RAZORPAY_KEY_SECRET")) {
		c.JSON(http.StatusOK, gin.H{"status": "Payment verified successfully ✅"})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"status": "Signature verification ❌"})
	}
}

func GenerateTestSignature(orderID, paymentID, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(orderID + "|" + paymentID))
	return hex.EncodeToString(h.Sum(nil))
}
