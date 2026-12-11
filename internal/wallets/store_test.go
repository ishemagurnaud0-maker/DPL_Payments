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

//newAccount creates a new USD account for testing purposes
var newAccount = wallet.NewAccount{
	Name:	 "Test Account",
	Currency: "USD",
	NormalBalance: "debit",
	
}

func TestCreateAccount(t *testing.T, store *wallet.Store) uuid.UUID {
	t.Helper()

	newAcc, err := store.CreateAccount(context.Background(), newAccount)
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}

	t.Logf("Created account id: %v", newAcc.ID)
	return newAcc.ID
}


func TestGetBalance(t *testing.T, id uuid.UUID, store *wallet.Store) int64 {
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
	bank := TestCreateAccount(t, s)
	alice := TestCreateAccount(t, s)


}

 

