// The package wallet is for the wallet service
package wallet

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/apperrors"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/wallets/walletsDb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type (
	Account        = walletsDb.Account
	AccountBalance = walletsDb.AccountBalance
	Entry          = walletsDb.Entry
	NewEntry       = walletsDb.CreateEntryParams
	NewAccount     = walletsDb.CreateAccountParams
	Direction      = walletsDb.EntryDirection
)

const (
	Debit  = walletsDb.EntryDirectionDebit
	Credit = walletsDb.EntryDirectionCredit
)

// ErrAccountNotFound is returned when an account does not exist
var ErrAccountNotFound = fmt.Errorf("Account %w", apperrors.ErrNotFound)

type Store struct {
	pool *pgxpool.Pool
	q    *walletsDb.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		pool: pool,
		q:    walletsDb.New(pool),
	}
}

// CreateAccount opens new accounts but system accounts have owner_id as nil

func (s *Store) CreateAccount(ctx context.Context, acc NewAccount) (Account, error) {
	account, err := s.q.CreateAccount(ctx, acc)
	if err != nil {
		return Account{}, fmt.Errorf("create account: failed, %w", err)
	}

	return account, nil
}

func (s *Store) GetAccount(ctx context.Context, id uuid.UUID) (Account, error) {
	account, err := s.q.GetAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}

	if err != nil {
		return Account{}, fmt.Errorf("get account: failed, %w", err)
	}

	return account, nil
}

func (s *Store) GetAccountBalance(ctx context.Context, accountID uuid.UUID) (AccountBalance, error) {
	balance, err := s.q.GetAccountBalance(ctx, accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return AccountBalance{}, ErrAccountNotFound
	}
	if err != nil {
		return AccountBalance{}, fmt.Errorf("get account balance: failed, %w", err)
	}
	return balance, nil
}

func (s *Store) ListEntriesByAccount(ctx context.Context, accountID uuid.UUID, beforeID int64, limit int32) ([]Entry, error) {
	if beforeID <= 0 {
		beforeID = math.MaxInt64
	}
	entries, err := s.q.ListEntriesByAccount(ctx, walletsDb.ListEntriesByAccountParams{
		AccountID: accountID,
		BeforeID:  beforeID,
		PageSize:  limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list entries by account: failed, %w", err)
	}
	return entries, nil
}

func (s *Store) CreateEntry(ctx context.Context, new_entry_args NewEntry) (Entry, error) {
	new_entry, err := s.q.CreateEntry(ctx, new_entry_args)
	if err != nil {
		return Entry{}, fmt.Errorf("create entry: failed, %w", err)
	}

	return new_entry, nil
}
