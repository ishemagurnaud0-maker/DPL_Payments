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
	dsn := os.Getenv("WALLETS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WALLETS_TEST_DATABASE_URL is not set, skipping integration test")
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

func TestCreateAccount(t *testing.T) (uuid.UUID, error) {
	t.Helper()
	store,err := newStore(t)
    if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	newAcc, err := store.CreateAccount(context.Background(),newAccount)
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}

	t.Logf("Created account: %v", newAcc)
	

	return newAcc.ID, nil
}