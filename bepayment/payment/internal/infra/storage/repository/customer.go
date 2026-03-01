package repository

import (
	"context"

	"github.com/chonlatee/payment/internal/infra/storage/sqlc/customerdb"
	"github.com/jackc/pgx/v5"
)

type CustomerRepo struct {
	db *pgx.Conn
	q  *customerdb.Queries
}

func NewCustomerRepo(db *pgx.Conn) *CustomerRepo {
	return &CustomerRepo{
		db: db,
		q:  customerdb.New(db),
	}
}

func (c *CustomerRepo) GetByID(ctx context.Context, id string) {
}
