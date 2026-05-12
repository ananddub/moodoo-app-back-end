package service

import (
	"context"

	"moodo/internal/features/subscription/dto"
	"moodo/internal/features/subscription/repository"
	"moodo/internal/pkg/shopify"

	"github.com/google/uuid"
	razorpay "github.com/razorpay/razorpay-go"
	"github.com/redis/go-redis/v9"
)

type PaymentService interface {
	// Plans
	// Moved to PlanService

	// Subscriptions
	CreateSubscription(ctx context.Context, req dto.CreateSubscriptionRequest, userID uuid.UUID) (*dto.SubscriptionResponse, error)
	GetSubscriptionByID(ctx context.Context, id int32) (*dto.SubscriptionResponse, error)
	GetMySubscriptions(ctx context.Context, userID uuid.UUID) ([]dto.SubscriptionResponse, error)
	GetActiveSubscriptionByWorkspaceID(ctx context.Context, workspaceID uuid.UUID) (*dto.SubscriptionResponse, error)
	GetSubscriptionWithPlan(ctx context.Context, id int32) (*dto.SubscriptionWithPlanResponse, error)
	UpdateSubscriptionStatus(ctx context.Context, id int32, status string) (*dto.SubscriptionResponse, error)
	UpdateSubscriptionAmountPaid(ctx context.Context, id int32, amountPaid int32) error
	CancelSubscription(ctx context.Context, id int32, userID uuid.UUID) (*dto.SubscriptionResponse, error)

	// Razorpay
	VerifyPaymentSignature(ctx context.Context, req dto.VerifyPaymentRequest) (*dto.PaymentResponse, error)

	// Invoice
	GetCapturedPayment(ctx context.Context, subscriptionID int32, userID uuid.UUID) (*dto.PaymentResponse, error)
	GetInvoiceReceipt(ctx context.Context, subscriptionID int32) (*dto.InvoiceReceiptResponse, error)
}

type paymentService struct {
	repo    repository.PaymentRepository
	rzp     *razorpay.Client
	shopify *shopify.Client
	redis   *redis.Client
}

func NewPaymentService(repo repository.PaymentRepository, rzp *razorpay.Client, shopifyClient *shopify.Client, redis *redis.Client) PaymentService {
	return &paymentService{repo: repo, rzp: rzp, shopify: shopifyClient, redis: redis}
}
