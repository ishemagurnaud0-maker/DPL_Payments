package wallet_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/postgres"
	wallet "github.com/ishemagurnaud0-maker/DPL-Payments/internal/wallets"
)


func newStore(t *testing.T) (*wallet.Store, error) {
	t.Helper()

	dsn := os.Getenv("TEST_WALLETS_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_WALLETS_DATABASE_URL is not set, skipping integration test")
	}
	
	pool, err := postgres.NewPool(context.Background(), dsn)
	if err != nil {
		t.Fatalf("failed to create database connection pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return wallet.NewStore(pool), nil

}

//newAccount creates a new RWF account for testing purposes


func CreateAccount(t *testing.T, store *wallet.Store, direction wallet.Direction, name string) uuid.UUID {
	t.Helper()
    
	newAcc, err := store.CreateAccount(context.Background(), wallet.NewAccount{
		Name: name,
		Currency: "RWF",
		NormalBalance: direction,
	})
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}

	t.Logf("Created account id: %v", newAcc.ID)
	return newAcc.ID
}


func Balance(t *testing.T, id uuid.UUID, store *wallet.Store) int64 {
	t.Helper()

	bal, err := store.GetAccountBalance(t.Context(), id)
	if err != nil {
		t.Fatalf("failed to get account balance: %v", err)
	}
    t.Logf("account balance: %v", bal.Balance)
	return bal.Balance
}


func TestPostTransactions(t *testing.T) {
	t.Parallel()
	s,_ := newStore(t)
	bank := CreateAccount(t, s, wallet.Debit, "bank")
	alice := CreateAccount(t, s, wallet.Credit, "alice")

	tx, err := s.PostTransaction(t.Context(), wallet.NewTransaction{
		Description: "Alice deposits 50,000RWF",
		Postings: []wallet.Posting{
			{AccountID: bank, Direction: wallet.Debit, Amount: 50000, Currency: "RWF"},
			{AccountID: alice, Direction: wallet.Credit, Amount: 50000, Currency: "RWF"},
		},
	})

	if err != nil {
		t.Fatalf("failed to create a new transaction: %v", err)
	}

   
	if got := Balance(t, alice, s); got != 50000 {
		t.Errorf("Bank balance not adding up: %d", got)
	}

	entries, err := s.ListEntriesByAccount(t.Context(), alice, 0, 10)
	if err != nil {
		t.Fatalf("failed to list entries: %v", err)
	}
	if len(entries) != 1 || entries[0].TransactionID != tx.ID {
		t.Errorf("alice has %d entries, want 1 in transaction %s", len(entries), tx.ID)
	}


}

 

