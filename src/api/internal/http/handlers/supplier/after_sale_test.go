package supplier

import (
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/service"
)

func TestSupplierAfterSaleDetailResponseMasksCardAndAdminHistory(t *testing.T) {
	now := time.Now()
	detail := &service.AfterSaleDetail{
		Ticket: &models.AfterSaleTicket{
			ID:                1,
			TicketNo:          "AS-TEST-001",
			ProductID:         10,
			SKUID:             20,
			Status:            models.AfterSaleStatusWaitingSupplier,
			Reason:            "invalid_card",
			Description:       "card cannot be used",
			DesiredResolution: "replace",
			CreatedAt:         now,
			UpdatedAt:         now,
		},
		Card: &models.CardSecret{
			ID:              30,
			ProductID:       10,
			SKUID:           20,
			Secret:          "abcd1234wxyz9876",
			Status:          models.CardSecretStatusUsed,
			ProblemStatus:   models.CardSecretProblemStatusReported,
			AfterSaleStatus: models.CardSecretAfterSaleStatusReported,
			SourceType:      models.CardSecretSourceSupplier,
		},
		Messages: []models.AfterSaleMessage{
			{
				ID:          40,
				TicketID:    1,
				ActorType:   service.AfterSaleActorAdmin,
				MessageType: models.AfterSaleMessageTypeAdmin,
				Visibility:  models.AfterSaleVisibilitySupplier,
				Content:     "admin visible to supplier",
				CreatedAt:   now,
			},
		},
		History: []models.AfterSaleStatusHistory{
			{
				ID:         50,
				TicketID:   1,
				FromStatus: models.AfterSaleStatusPending,
				ToStatus:   models.AfterSaleStatusWaitingSupplier,
				ActorType:  service.AfterSaleActorAdmin,
				Remark:     "admin internal routing note",
				CreatedAt:  now,
			},
			{
				ID:         51,
				TicketID:   1,
				FromStatus: models.AfterSaleStatusWaitingSupplier,
				ToStatus:   models.AfterSaleStatusSupplierResolved,
				ActorType:  service.AfterSaleActorSupplier,
				Remark:     "supplier resolved",
				CreatedAt:  now,
			},
		},
		CanHandle:            false,
		HandleDisabledReason: "not_assigned",
	}

	resp := newSupplierAfterSaleDetailResponse(detail, nil, false)
	if resp.ProblemCard == nil {
		t.Fatalf("problem card response is nil")
	}
	if resp.ProblemCard.SecretMasked != true || resp.ProblemCard.Secret == detail.Card.Secret || !strings.Contains(resp.ProblemCard.Secret, "****") {
		t.Fatalf("problem card was not masked: %#v", resp.ProblemCard)
	}
	if len(resp.Messages) != 1 || resp.Messages[0].Content != "admin visible to supplier" {
		t.Fatalf("supplier messages response = %#v", resp.Messages)
	}
	if len(resp.History) != 2 {
		t.Fatalf("history response length = %d, want 2", len(resp.History))
	}
	if resp.History[0].Remark != "" {
		t.Fatalf("admin history remark leaked to supplier: %q", resp.History[0].Remark)
	}
	if resp.History[1].Remark != "supplier resolved" {
		t.Fatalf("supplier history remark = %q", resp.History[1].Remark)
	}
	if resp.CanHandle || resp.HandleDisabledReason != "not_assigned" {
		t.Fatalf("handle state = %v reason=%q", resp.CanHandle, resp.HandleDisabledReason)
	}
}
