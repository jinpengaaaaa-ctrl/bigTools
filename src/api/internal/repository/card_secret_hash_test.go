package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/cardhash"
	"github.com/dujiao-next/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestCardSecretRepositoryCountByCardHashes(t *testing.T) {
	dsn := fmt.Sprintf("file:card_secret_hash_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.CardSecret{}); err != nil {
		t.Fatalf("migrate card secrets: %v", err)
	}

	duplicateHash, ok := cardhash.Generate("TEST-CARD-001")
	if !ok {
		t.Fatal("generate duplicate hash")
	}
	uniqueHash, ok := cardhash.Generate("TEST-CARD-002")
	if !ok {
		t.Fatal("generate unique hash")
	}
	otherProductHash, ok := cardhash.Generate("TEST-CARD-003")
	if !ok {
		t.Fatal("generate other product hash")
	}

	rows := []models.CardSecret{
		{ProductID: 1, SKUID: 10, Secret: "sample-1", CardHash: &duplicateHash, Status: models.CardSecretStatusAvailable},
		{ProductID: 1, SKUID: 10, Secret: "sample-2", CardHash: &duplicateHash, Status: models.CardSecretStatusAvailable},
		{ProductID: 1, SKUID: 10, Secret: "sample-3", CardHash: &uniqueHash, Status: models.CardSecretStatusAvailable},
		{ProductID: 2, SKUID: 10, Secret: "sample-4", CardHash: &otherProductHash, Status: models.CardSecretStatusAvailable},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create card secret fixtures: %v", err)
	}

	repo := NewCardSecretRepository(db)
	counts, err := repo.CountByCardHashes(1, 10, []string{duplicateHash, uniqueHash, duplicateHash, ""})
	if err != nil {
		t.Fatalf("count by card hashes: %v", err)
	}

	byHash := make(map[string]int64, len(counts))
	for _, row := range counts {
		byHash[row.CardHash] = row.Total
	}
	if byHash[duplicateHash] != 2 {
		t.Fatalf("duplicate hash count = %d, want 2", byHash[duplicateHash])
	}
	if byHash[uniqueHash] != 1 {
		t.Fatalf("unique hash count = %d, want 1", byHash[uniqueHash])
	}

	otherProductCounts, err := repo.CountByCardHashes(1, 10, []string{otherProductHash})
	if err != nil {
		t.Fatalf("count by other product hash: %v", err)
	}
	if len(otherProductCounts) != 0 {
		t.Fatal("hash from another product must not be counted")
	}
}
