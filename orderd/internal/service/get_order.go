package service

import (
	"context"
	"errors"

	order "github.com/abhisheksinghvi09/grpc-ecom/pb/proto/order/v1"
)

// GetOrder API to be order details
// Permission: authenticated user who created the order
func (s *service) GetOrder(ctx context.Context, req *order.GetOrderRequest) (*order.GetOrderResponse, error) {
	// Authorizer user
	userID, err := s.authorize(ctx)
	if err != nil {
		return nil, err
	}

	// Get order from database
	orderID := req.GetId()
	if orderID == "" {
		return nil, errors.New("order id is required")
	}
	resOrder, err := s.DBProvider.GetOrderById(orderID)
	if err != nil {
		ordersFetchedMetrics.WithLabelValues(failedResultLabel, orderID).Inc()
		return nil, err
	}

	// Check if user is authorized to get the order
	if resOrder.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return &order.GetOrderResponse{
		Order: resOrder.AsAPIOrder(),
	}, nil
}
