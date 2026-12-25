package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

func TestFullCommissionWorkflowAndRendering(t *testing.T) {
	ctx := context.Background()
	smithID := "smith-1"
	inactive := false
	apiStub := &fakeAPI{
		commissions: []domain.Commission{
			{
				ID:                  "comm-1",
				PatronID:            "patron-1",
				Title:               "Anduril Reforging",
				Description:         "Ancient shards",
				ItemCategory:        "blades",
				Priority:            domain.PriorityRoyal,
				Status:              domain.StatusApproved,
				AssignedSmithID:     &smithID,
				AssignedSmithActive: &inactive,
				ReservationStatus:   domain.ReservationReserved,
				ReservationKey:      "commission:comm-1:v1",
				ReservationAttempt:  1,
				CreatedAt:           "2026-12-25T09:00:00Z",
			},
		},
		smiths: []domain.ProjectedSmith{
			{IdentityID: "smith-2", DisplayName: "Celebrimbor", Rank: "master", Availability: "available", Specialties: []string{"blades"}, Active: true},
			{IdentityID: "smith-1", DisplayName: "Retired Smith", Rank: "journeyman", Availability: "unavailable", Active: false},
		},
		materials: []domain.Material{
			{ID: "mat-1", Name: "Mithril", Unit: "ingot", AvailableQty: 12},
		},
		checkResp: domain.CheckMaterialsResponse{
			AllSufficient: true,
			Items:         []domain.MaterialAvailabilityItem{{MaterialID: "mat-1", RequestedQuantity: 2, AvailableQuantity: 12, Sufficient: true, Found: true}},
		},
	}
	shell := &fakeShell{}
	changes := 0
	ctrl := NewController(NewState(stewardAuth()), apiStub, shell, func() { changes++ })

	if html := RenderApp(ctrl.State()); !strings.Contains(html, "mf-skeleton") {
		t.Fatalf("expected skeleton while loading")
	}

	ctrl.LoadInitial(ctx)
	if ctrl.State().Loading || len(ctrl.State().Commissions) != 1 || len(ctrl.State().ActiveSmiths()) != 1 {
		t.Fatalf("unexpected initial state: %+v", ctrl.State())
	}
	if _, ok := ctrl.State().FindMaterial("mat-1"); !ok {
		t.Fatalf("expected FindMaterial hit")
	}
	if _, ok := ctrl.State().FindMaterial("missing"); ok {
		t.Fatalf("expected FindMaterial miss")
	}
	if _, ok := ctrl.State().FindSmith("smith-2"); !ok {
		t.Fatalf("expected FindSmith hit")
	}
	if _, ok := ctrl.State().FindSmith("missing"); ok {
		t.Fatalf("expected FindSmith miss")
	}

	pageHTML := RenderApp(ctrl.State())
	if !strings.Contains(pageHTML, "Anduril Reforging") || !strings.Contains(pageHTML, "Assigned smith deactivated") {
		t.Fatalf("expected card title and deactivated warning in HTML")
	}

	// Submit new commission
	HandleAction(ctx, ctrl, "open-submit", "", -1)
	if !strings.Contains(RenderApp(ctrl.State()), "New Commission") {
		t.Fatalf("expected submit modal")
	}
	ApplyFieldUpdate(ctrl.State(), "submit.title", -1, "Elven Bow")
	ApplyFieldUpdate(ctrl.State(), "submit.description", -1, "Mallorn stave")
	ApplyFieldUpdate(ctrl.State(), "submit.category", -1, "archery_fletching")
	ApplyFieldUpdate(ctrl.State(), "submit.priority", -1, "urgent")
	ApplyFieldUpdate(ctrl.State(), "submit.mat.id", 0, "mat-1")
	ApplyFieldUpdate(ctrl.State(), "submit.mat.qty", 0, "2")
	HandleAction(ctx, ctrl, "submit-add-material", "", -1)
	HandleAction(ctx, ctrl, "submit-remove-material", "", 1)
	HandleFormSubmit(ctx, ctrl, "submit")

	if ctrl.State().ShowSubmit || ctrl.State().SelectedID != "comm-new" {
		t.Fatalf("expected new commission selected in drawer")
	}

	// Approve flow with live CheckMaterials preview
	HandleAction(ctx, ctrl, "open-approve", "comm-new", -1)
	ApplyFieldUpdate(ctrl.State(), "approve.quotedAmount", -1, "1200")
	ApplyFieldUpdate(ctrl.State(), "approve.quotedCurrency", -1, "silver_pieces")
	ApplyFieldUpdate(ctrl.State(), "approve.ttl", -1, "0")
	ApplyFieldUpdate(ctrl.State(), "approve.smith", -1, "smith-2")
	HandleAction(ctx, ctrl, "approve-add-material", "", -1)
	HandleAction(ctx, ctrl, "approve-remove-material", "", 1)
	HandleAction(ctx, ctrl, "approve-check-materials", "", -1)
	if !strings.Contains(RenderApp(ctrl.State()), "All required materials are available") {
		t.Fatalf("expected check-materials result in approve modal HTML")
	}
	HandleFormSubmit(ctx, ctrl, "approve")
	if ctrl.State().ShowApprove || len(shell.invalidations) < 2 {
		t.Fatalf("expected approve modal closed and inventory caches invalidated")
	}

	// Assign, Start, Complete lifecycle
	ApplyFieldUpdate(ctrl.State(), "drawer.assignSmithId", -1, "smith-2")
	HandleFormSubmit(ctx, ctrl, "assign")
	if apiStub.lastAssign != "smith-2" {
		t.Fatalf("expected smith-2 assigned")
	}
	HandleAction(ctx, ctrl, "start-commission", "", -1)
	if ctrl.State().SelectedCommission().Status != domain.StatusInProgress {
		t.Fatalf("expected in_progress status")
	}
	ApplyFieldUpdate(ctrl.State(), "drawer.completionNotes", -1, "Balanced and etched")
	HandleFormSubmit(ctx, ctrl, "complete")
	if ctrl.State().SelectedCommission().Status != domain.StatusCompleted || apiStub.lastNotes != "Balanced and etched" {
		t.Fatalf("expected completed status and notes")
	}

	// Cancel original approved commission
	HandleAction(ctx, ctrl, "select-commission", "comm-1", -1)
	if !strings.Contains(RenderApp(ctrl.State()), "Assigned smith is deactivated") {
		t.Fatalf("expected deactivated smith alert in drawer")
	}
	ApplyFieldUpdate(ctrl.State(), "drawer.cancelReason", -1, "Patron changed mind")
	HandleFormSubmit(ctx, ctrl, "cancel")
	if ctrl.State().SelectedCommission().Status != domain.StatusCancelled || apiStub.lastCancel != "Patron changed mind" {
		t.Fatalf("expected cancelled commission")
	}

	// Escape, search, and filters
	HandleAction(ctx, ctrl, "open-submit", "", -1)
	HandleEscape(ctrl)
	if ctrl.State().ShowSubmit {
		t.Fatalf("escape should close modal first")
	}
	HandleEscape(ctrl)
	if ctrl.State().SelectedID != "" {
		t.Fatalf("second escape should close drawer")
	}

	if res := ApplyFieldUpdate(ctrl.State(), "filter.search", -1, "nonexistent"); !res.GridRender {
		t.Fatalf("search should request grid render")
	}
	if !strings.Contains(RenderGrid(ctrl.State()), "No commissions found") {
		t.Fatalf("expected empty grid message")
	}
	if !ApplyFieldUpdate(ctrl.State(), "filter.status", -1, "approved").Refresh ||
		!ApplyFieldUpdate(ctrl.State(), "filter.category", -1, "blades").Refresh ||
		!ApplyFieldUpdate(ctrl.State(), "filter.priority", -1, "royal").Refresh ||
		!ApplyFieldUpdate(ctrl.State(), "filter.smith", -1, "smith-2").Refresh {
		t.Fatalf("expected refresh on filter selects")
	}
	HandleAction(ctx, ctrl, "refresh", "", -1)
	HandleAction(ctx, ctrl, "close-modals", "", -1)
	HandleAction(ctx, ctrl, "close-drawer", "", -1)
	ctrl.SetAuth(domain.AuthSnapshot{})
	if changes == 0 {
		t.Fatalf("expected onChange notifications")
	}
}

func TestControllerErrorBranches(t *testing.T) {
	ctx := context.Background()
	apiStub := &fakeAPI{err: errors.New("backend unavailable")}
	ctrl := NewController(NewState(stewardAuth()), apiStub, &fakeShell{}, nil)

	ctrl.LoadInitial(ctx)
	if ctrl.State().Error != "backend unavailable" || !strings.Contains(RenderApp(ctrl.State()), "backend unavailable") {
		t.Fatalf("expected load error rendered")
	}
	ctrl.Refresh(ctx)
	if ctrl.State().Error != "backend unavailable" {
		t.Fatalf("expected refresh error")
	}
	ctrl.SelectCommission(ctx, "missing")
	if ctrl.State().Drawer.Error != "backend unavailable" {
		t.Fatalf("expected drawer select error")
	}

	ctrl.State().OpenSubmitModal()
	ctrl.SubmitCommission(ctx)
	if !strings.Contains(ctrl.State().SubmitDraft.Error, "title is required") {
		t.Fatalf("expected title validation error")
	}
	ctrl.State().SubmitDraft.Title = "Valid Title"
	ctrl.SubmitCommission(ctx)
	if ctrl.State().SubmitDraft.Error != "backend unavailable" {
		t.Fatalf("expected submit API error")
	}

	ctrl.State().OpenApproveModal(domain.Commission{ID: "c1"})
	ApplyFieldUpdate(ctrl.State(), "approve.mat.id", 0, "mat-1")
	ApplyFieldUpdate(ctrl.State(), "approve.mat.qty", 0, "0")
	ctrl.CheckApproveMaterials(ctx)
	if !strings.Contains(ctrl.State().Approve.CheckError, "positive integer") {
		t.Fatalf("expected check validation error")
	}
	ApplyFieldUpdate(ctrl.State(), "approve.mat.qty", 0, "2")
	ctrl.CheckApproveMaterials(ctx)
	if ctrl.State().Approve.CheckError != "backend unavailable" {
		t.Fatalf("expected check API error")
	}
	ApplyFieldUpdate(ctrl.State(), "approve.quotedAmount", -1, "-5")
	ctrl.ApproveCommission(ctx)
	if !strings.Contains(ctrl.State().Approve.Error, "non-negative") {
		t.Fatalf("expected approve validation error")
	}
	ApplyFieldUpdate(ctrl.State(), "approve.quotedAmount", -1, "500")
	ctrl.ApproveCommission(ctx)
	if ctrl.State().Approve.Error != "backend unavailable" {
		t.Fatalf("expected approve API error")
	}

	ctrl.State().UpsertCommission(domain.Commission{ID: "c1", Status: domain.StatusApproved})
	ctrl.State().OpenDrawer("c1")
	ctrl.AssignSmith(ctx)
	if !strings.Contains(ctrl.State().Drawer.Error, "Select an active smith") {
		t.Fatalf("expected missing smith error")
	}
	ctrl.State().Drawer.AssignSmithID = "smith-2"
	ctrl.AssignSmith(ctx)
	if ctrl.State().Drawer.Error != "backend unavailable" {
		t.Fatalf("expected assign API error")
	}
}
