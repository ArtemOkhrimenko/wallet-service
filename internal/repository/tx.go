package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type TxManager interface {
	ExecuteInTx(ctx context.Context, fn func(context.Context) error) error
}

type TxKey struct{}

type DB struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *DB {
	return &DB{
		db: db,
	}
}

func FromContext(ctx context.Context, defaultConn sqlx.ExtContext) sqlx.ExtContext {
	res, ok := ctx.Value(TxKey{}).(*sqlx.Tx)
	if !ok {
		return defaultConn
	}

	return res
}

func (db *DB) ExecuteInTx(ctx context.Context, fn func(context.Context) error) error {
	if isAlreadyInTransaction(ctx) {
		return fn(ctx)
	}

	return func() error {
		tx, err := db.db.BeginTxx(ctx, nil)
		if err != nil {
			return fmt.Errorf("db.db.BeginTx: %w", err)
		}

		ctxWithTx := context.WithValue(ctx, TxKey{}, tx)

		err = fn(ctxWithTx)
		if err != nil {
			rollbackErr := tx.Rollback()
			if rollbackErr != nil {
				return fmt.Errorf("business error: %w [tx.Rollback: %s]", err, rollbackErr)
			}

			return err
		}

		commitErr := tx.Commit()
		if commitErr != nil {
			rollbackErr := tx.Rollback()
			if rollbackErr != nil {
				return fmt.Errorf("commit error: %w [tx.Rollback: %s]", commitErr, rollbackErr)
			}

			return fmt.Errorf("tx.Commit: %w", commitErr)
		}

		return nil
	}()
}

func isAlreadyInTransaction(ctx context.Context) bool {
	_, ok := ctx.Value(TxKey{}).(*sqlx.Tx)

	return ok
}
