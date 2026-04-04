package infrastructure

import (
	"moodo/internal/config"

	razorpay "github.com/razorpay/razorpay-go"
)

func NewRazorpay(cfg *config.RazorpayConfig) *razorpay.Client {
	return razorpay.NewClient(cfg.KeyID, cfg.KeySecret)
}
