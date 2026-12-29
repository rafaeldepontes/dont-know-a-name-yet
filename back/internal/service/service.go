package service

import (
	"context"

	"github.com/rafaeldepontes/back/internal/domain/transfer"
)

type TransferService interface {
	Create(context.Context, transfer.Transfer) error
}
