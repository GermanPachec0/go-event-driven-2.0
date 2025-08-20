package main

import (
	"context"
)

type PaymentTaken struct {
	PaymentID string
	Amount    int
}

type PaymentsHandler struct {
	repo        *PaymentsRepository
	paymentsMap map[string]struct{}
}

func NewPaymentsHandler(repo *PaymentsRepository) *PaymentsHandler {
	return &PaymentsHandler{repo: repo, paymentsMap: map[string]struct{}{}}
}

func (p *PaymentsHandler) HandlePaymentTaken(ctx context.Context, event *PaymentTaken) error {
	_, present := p.paymentsMap[event.PaymentID]
	if present {
		return nil
	}
	p.paymentsMap[event.PaymentID] = struct{}{}
	return p.repo.SavePaymentTaken(ctx, event)
}

type PaymentsRepository struct {
	payments []PaymentTaken
}

func (p *PaymentsRepository) Payments() []PaymentTaken {
	return p.payments
}

func NewPaymentsRepository() *PaymentsRepository {
	return &PaymentsRepository{}
}

func (p *PaymentsRepository) SavePaymentTaken(ctx context.Context, event *PaymentTaken) error {
	p.payments = append(p.payments, *event)
	return nil
}
