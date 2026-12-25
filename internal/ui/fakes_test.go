package ui

import (
	"context"
	"errors"
	"strings"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

type fakeAPI struct {
	commissions []domain.Commission
	smiths      []domain.ProjectedSmith
	materials   []domain.Material
	checkResp   domain.CheckMaterialsResponse
	err         error
	lastAssign  string
	lastNotes   string
	lastCancel  string
}

func (f *fakeAPI) ListCommissions(_ context.Context, _ domain.CommissionFilter) (domain.CommissionListResponse, error) {
	if f.err != nil {
		return domain.CommissionListResponse{}, f.err
	}
	return domain.CommissionListResponse{Items: f.commissions, Total: len(f.commissions)}, nil
}

func (f *fakeAPI) GetCommission(_ context.Context, id string) (domain.Commission, error) {
	if f.err != nil {
		return domain.Commission{}, f.err
	}
	for _, c := range f.commissions {
		if c.ID == id {
			return c, nil
		}
	}
	return domain.Commission{}, errors.New("not found")
}

func (f *fakeAPI) ListProjectedSmiths(_ context.Context) (domain.ProjectedSmithListResponse, error) {
	return domain.ProjectedSmithListResponse{Items: f.smiths, Total: len(f.smiths)}, nil
}

func (f *fakeAPI) ListMaterials(_ context.Context) (domain.MaterialListResponse, error) {
	return domain.MaterialListResponse{Items: f.materials, Total: len(f.materials)}, nil
}

func (f *fakeAPI) SubmitCommission(_ context.Context, req domain.SubmitCommissionRequest) (domain.Commission, error) {
	if f.err != nil {
		return domain.Commission{}, f.err
	}
	c := domain.Commission{
		ID:                "comm-new",
		PatronID:          "steward-1",
		Title:             req.Title,
		Description:       req.Description,
		ItemCategory:      req.ItemCategory,
		Priority:          req.Priority,
		Status:            domain.StatusSubmitted,
		RequiredMaterials: req.RequiredMaterials,
		ReservationStatus: domain.ReservationNone,
		CreatedAt:         "2026-12-25T10:00:00Z",
	}
	f.commissions = append([]domain.Commission{c}, f.commissions...)
	return c, nil
}

func (f *fakeAPI) CheckMaterials(_ context.Context, _ string, _ domain.CheckMaterialsRequest) (domain.CheckMaterialsResponse, error) {
	if f.err != nil {
		return domain.CheckMaterialsResponse{}, f.err
	}
	return f.checkResp, nil
}

func (f *fakeAPI) ApproveCommission(_ context.Context, id string, req domain.ApproveCommissionRequest) (domain.Commission, error) {
	if f.err != nil {
		return domain.Commission{}, f.err
	}
	for i := range f.commissions {
		if f.commissions[i].ID == id {
			f.commissions[i].Status = domain.StatusApproved
			f.commissions[i].ReservationStatus = domain.ReservationReserved
			f.commissions[i].ReservationKey = "commission:" + id + ":v1"
			f.commissions[i].ReservationAttempt = 1
			f.commissions[i].QuotedAmount = req.QuotedAmount
			f.commissions[i].QuotedCurrency = req.QuotedCurrency
			f.commissions[i].AssignedSmithID = req.AssignedSmithID
			active := true
			f.commissions[i].AssignedSmithActive = &active
			return f.commissions[i], nil
		}
	}
	return domain.Commission{}, errors.New("not found")
}

func (f *fakeAPI) AssignSmith(_ context.Context, id, smithID string) (domain.Commission, error) {
	if f.err != nil {
		return domain.Commission{}, f.err
	}
	f.lastAssign = smithID
	for i := range f.commissions {
		if f.commissions[i].ID == id {
			sid := smithID
			active := true
			f.commissions[i].AssignedSmithID = &sid
			f.commissions[i].AssignedSmithActive = &active
			return f.commissions[i], nil
		}
	}
	return domain.Commission{}, errors.New("not found")
}

func (f *fakeAPI) StartCommission(_ context.Context, id string) (domain.Commission, error) {
	if f.err != nil {
		return domain.Commission{}, f.err
	}
	for i := range f.commissions {
		if f.commissions[i].ID == id {
			f.commissions[i].Status = domain.StatusInProgress
			f.commissions[i].ReservationStatus = domain.ReservationConsumed
			return f.commissions[i], nil
		}
	}
	return domain.Commission{}, errors.New("not found")
}

func (f *fakeAPI) CompleteCommission(_ context.Context, id, notes string) (domain.Commission, error) {
	if f.err != nil {
		return domain.Commission{}, f.err
	}
	f.lastNotes = notes
	for i := range f.commissions {
		if f.commissions[i].ID == id {
			f.commissions[i].Status = domain.StatusCompleted
			f.commissions[i].CompletionNotes = notes
			return f.commissions[i], nil
		}
	}
	return domain.Commission{}, errors.New("not found")
}

func (f *fakeAPI) CancelCommission(_ context.Context, id, reason string) (domain.Commission, error) {
	if f.err != nil {
		return domain.Commission{}, f.err
	}
	f.lastCancel = reason
	for i := range f.commissions {
		if f.commissions[i].ID == id {
			f.commissions[i].Status = domain.StatusCancelled
			f.commissions[i].ReservationStatus = domain.ReservationReleased
			f.commissions[i].CancellationReason = reason
			return f.commissions[i], nil
		}
	}
	return domain.Commission{}, errors.New("not found")
}

type fakeShell struct {
	toasts        []string
	invalidations []string
	navigated     []string
}

func (s *fakeShell) PushToast(tone, title, desc string) {
	s.toasts = append(s.toasts, tone+":"+title+":"+desc)
}

func (s *fakeShell) InvalidateQueries(keys ...string) {
	s.invalidations = append(s.invalidations, strings.Join(keys, "/"))
}

func (s *fakeShell) Navigate(to string) {
	s.navigated = append(s.navigated, to)
}

func stewardAuth() domain.AuthSnapshot {
	return domain.AuthSnapshot{
		User:              &domain.AuthUser{ID: "steward-1", DisplayName: "Elrond", Roles: []string{domain.RoleSteward}},
		IsSteward:         true,
		CanManageProfiles: true,
	}
}
