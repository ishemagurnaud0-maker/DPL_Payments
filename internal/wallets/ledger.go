package wallet

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/wallets/walletsDb"
)

// Posting is one line of a transaction : money in or out of one account.

type Posting struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    int64
	Currency  string
}

type NewTransaction struct {
	Description string
	Postings    []Posting
}

// A transaction is a posted journal entry, together with its entries.

type Transaction struct {
	walletsDb.Transaction
	Entries []Entry `json:"entries"`
}

func (s *Store) inTx(ctx context.Context, fn func(q *walletsDb.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

func (s *Store) PostTransaction(ctx context.Context, newTx NewTransaction) (Transaction, error) {
	var posted Transaction

	err := s.inTx(ctx, func(q *walletsDb.Queries) error {

		journal, err := q.CreateTransaction(ctx, newTx.Description)
		if err != nil {
			return fmt.Errorf("insert transaction: %w", err)
		}
		posted.Transaction = journal

		for _, p := range newTx.Postings {
			entry, err := q.CreateEntry(ctx, walletsDb.CreateEntryParams{
				TransactionID: journal.ID,
				AccountID:     p.AccountID,
				Direction:     p.Direction,
				Amount:        p.Amount,
				Currency:      p.Currency,
			})
			if err != nil {
				return fmt.Errorf("insert entry: %w", err)
			}
			posted.Entries = append(posted.Entries, entry)
		}
		return nil
	})

	if err != nil {
		return Transaction{}, fmt.Errorf("post transaction: %w", err)
	}

	return posted, nil
}
