package entities

import (
	"context"
)

type SpreadsheetsAPI interface {
	AppendRow(ctx context.Context, sheetName string, row []string) error
}

type ReceiptsService interface {
	IssueReceipt(ctx context.Context, request IssueReceiptRequest) error
	PutFilesFileIdContentWithTextBodyWithResponse(ctx context.Context, fileId string, body string) error
}

type IssueReceiptRequest struct {
	TicketID       string
	Price          Money
	IdempotencyKey string
}
