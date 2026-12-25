package ui

import (
	"context"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

// FieldUpdateResult instructs the DOM adapter how to update after a field change.
type FieldUpdateResult struct {
	FullRender bool
	GridRender bool
	Refresh    bool
}

// ApplyFieldUpdate mutates view state for a form or filter field without requiring DOM re-renders on text input.
func ApplyFieldUpdate(s *State, field string, index int, value string) FieldUpdateResult {
	switch field {
	case "filter.search":
		s.Filter.Search = value
		return FieldUpdateResult{GridRender: true}
	case "filter.status":
		s.Filter.Status = value
		return FieldUpdateResult{Refresh: true}
	case "filter.category":
		s.Filter.ItemCategory = value
		return FieldUpdateResult{Refresh: true}
	case "filter.priority":
		s.Filter.Priority = value
		return FieldUpdateResult{Refresh: true}
	case "filter.smith":
		s.Filter.AssignedSmithID = value
		return FieldUpdateResult{Refresh: true}
	case "submit.title":
		s.SubmitDraft.Title = value
	case "submit.description":
		s.SubmitDraft.Description = value
	case "submit.category":
		s.SubmitDraft.Category = value
	case "submit.priority":
		s.SubmitDraft.Priority = value
	case "submit.mat.id":
		if index >= 0 && index < len(s.SubmitDraft.Materials) {
			s.SubmitDraft.Materials[index].MaterialID = value
		}
	case "submit.mat.qty":
		if index >= 0 && index < len(s.SubmitDraft.Materials) {
			s.SubmitDraft.Materials[index].Quantity = value
		}
	case "approve.mat.id":
		if index >= 0 && index < len(s.Approve.Materials) {
			s.Approve.Materials[index].MaterialID = value
			s.Approve.CheckResult = nil
		}
	case "approve.mat.qty":
		if index >= 0 && index < len(s.Approve.Materials) {
			s.Approve.Materials[index].Quantity = value
			s.Approve.CheckResult = nil
		}
	case "approve.quotedAmount":
		s.Approve.QuotedAmount = value
	case "approve.quotedCurrency":
		s.Approve.QuotedCurrency = value
	case "approve.ttl":
		s.Approve.TTLSeconds = value
	case "approve.smith":
		s.Approve.AssignedSmithID = value
	case "drawer.assignSmithId":
		s.Drawer.AssignSmithID = value
	case "drawer.completionNotes":
		s.Drawer.CompletionNotes = value
	case "drawer.cancelReason":
		s.Drawer.CancelReason = value
	}
	return FieldUpdateResult{}
}

// HandleAction dispatches a discrete data-action click intent on the controller.
func HandleAction(ctx context.Context, ctrl *Controller, action, id string, index int) {
	s := ctrl.State()
	switch action {
	case "refresh":
		ctrl.Refresh(ctx)
	case "open-submit":
		s.OpenSubmitModal()
		ctrl.notify()
	case "close-modals":
		s.CloseModals()
		ctrl.notify()
	case "close-drawer":
		s.CloseDrawer()
		ctrl.notify()
	case "select-commission":
		if id != "" {
			ctrl.SelectCommission(ctx, id)
		}
	case "open-approve":
		if c := s.SelectedCommission(); c != nil {
			s.OpenApproveModal(*c)
			ctrl.notify()
		}
	case "submit-add-material":
		s.SubmitDraft.Materials = append(s.SubmitDraft.Materials, domain.MaterialDraftRow{})
		ctrl.notify()
	case "submit-remove-material":
		s.SubmitDraft.Materials = removeMaterialRow(s.SubmitDraft.Materials, index)
		ctrl.notify()
	case "approve-add-material":
		s.Approve.Materials = append(s.Approve.Materials, domain.MaterialDraftRow{})
		s.Approve.CheckResult = nil
		ctrl.notify()
	case "approve-remove-material":
		s.Approve.Materials = removeMaterialRow(s.Approve.Materials, index)
		s.Approve.CheckResult = nil
		ctrl.notify()
	case "approve-check-materials":
		ctrl.CheckApproveMaterials(ctx)
	case "start-commission":
		ctrl.StartCommission(ctx)
	}
}

// HandleFormSubmit dispatches a data-form submission on the controller.
func HandleFormSubmit(ctx context.Context, ctrl *Controller, formName string) {
	switch formName {
	case "submit":
		ctrl.SubmitCommission(ctx)
	case "approve":
		ctrl.ApproveCommission(ctx)
	case "assign":
		ctrl.AssignSmith(ctx)
	case "complete":
		ctrl.CompleteCommission(ctx)
	case "cancel":
		ctrl.CancelCommission(ctx)
	}
}

// HandleEscape closes any open modal first, or the detail drawer if no modal is open.
func HandleEscape(ctrl *Controller) {
	s := ctrl.State()
	if s.ShowSubmit || s.ShowApprove {
		s.CloseModals()
		ctrl.notify()
		return
	}
	if s.SelectedID != "" {
		s.CloseDrawer()
		ctrl.notify()
	}
}

func removeMaterialRow(rows []domain.MaterialDraftRow, idx int) []domain.MaterialDraftRow {
	if idx < 0 || idx >= len(rows) {
		return rows
	}
	out := make([]domain.MaterialDraftRow, 0, len(rows))
	out = append(out, rows[:idx]...)
	out = append(out, rows[idx+1:]...)
	if len(out) == 0 {
		out = append(out, domain.MaterialDraftRow{})
	}
	return out
}
