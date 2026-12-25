package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

// Controller coordinates user intents, API calls, state transitions, and Host notifications.
type Controller struct {
	state    *State
	api      CommissionsAPI
	shell    ShellNotifier
	onChange func()
}

// NewController constructs a Controller with explicit dependencies.
func NewController(state *State, api CommissionsAPI, shell ShellNotifier, onChange func()) *Controller {
	return &Controller{
		state:    state,
		api:      api,
		shell:    shell,
		onChange: onChange,
	}
}

// State exposes the underlying view state for rendering and inspection.
func (c *Controller) State() *State {
	return c.state
}

// SetAuth updates the auth snapshot and triggers a re-render.
func (c *Controller) SetAuth(auth domain.AuthSnapshot) {
	c.state.Auth = auth
	c.notify()
}

// LoadInitial loads commissions, materials catalog, and (for staff) projected smiths.
func (c *Controller) LoadInitial(ctx context.Context) {
	c.state.Loading = true
	c.state.Error = ""
	c.notify()

	commResp, err := c.api.ListCommissions(ctx, c.state.Filter)
	if err != nil {
		c.state.Loading = false
		c.state.Error = err.Error()
		c.notify()
		return
	}
	c.state.Commissions = commResp.Items

	if matResp, matErr := c.api.ListMaterials(ctx); matErr == nil {
		c.state.Materials = matResp.Items
	}
	if domain.IsStaff(c.state.Auth) {
		if smResp, smErr := c.api.ListProjectedSmiths(ctx); smErr == nil {
			c.state.Smiths = smResp.Items
		}
	}

	c.state.Loading = false
	c.notify()
}

// Refresh reloads commissions (and refreshes catalog/smiths in the background).
func (c *Controller) Refresh(ctx context.Context) {
	c.state.Refreshing = true
	c.state.Error = ""
	c.notify()

	commResp, err := c.api.ListCommissions(ctx, c.state.Filter)
	if err != nil {
		c.state.Refreshing = false
		c.state.Error = err.Error()
		c.notify()
		return
	}
	c.state.Commissions = commResp.Items
	if matResp, matErr := c.api.ListMaterials(ctx); matErr == nil {
		c.state.Materials = matResp.Items
	}
	if domain.IsStaff(c.state.Auth) {
		if smResp, smErr := c.api.ListProjectedSmiths(ctx); smErr == nil {
			c.state.Smiths = smResp.Items
		}
	}
	c.state.Refreshing = false
	c.notify()
}

// SelectCommission opens the drawer and refreshes the selected commission from the API.
func (c *Controller) SelectCommission(ctx context.Context, id string) {
	c.state.OpenDrawer(id)
	c.notify()

	fresh, err := c.api.GetCommission(ctx, id)
	if err != nil {
		c.state.Drawer.Error = err.Error()
		c.notify()
		return
	}
	c.state.UpsertCommission(fresh)
	if fresh.AssignedSmithID != nil && domain.IsAssignedSmithActive(fresh) {
		c.state.Drawer.AssignSmithID = *fresh.AssignedSmithID
	}
	c.notify()
}

// SubmitCommission validates SubmitDraft and creates a new commission.
func (c *Controller) SubmitCommission(ctx context.Context) {
	d := &c.state.SubmitDraft
	req, err := domain.ValidateSubmitInput(d.Title, d.Description, d.Category, d.Priority, d.Materials)
	if err != nil {
		d.Error = err.Error()
		c.notify()
		return
	}
	d.Error = ""
	d.Submitting = true
	c.notify()

	created, err := c.api.SubmitCommission(ctx, req)
	if err != nil {
		d.Submitting = false
		d.Error = err.Error()
		c.notify()
		return
	}

	c.state.UpsertCommission(created)
	c.state.ShowSubmit = false
	c.state.OpenDrawer(created.ID)
	c.shell.PushToast("success", "Commission submitted", created.Title)
	c.notify()
}

// CheckApproveMaterials runs POST /v1/commissions/{id}/check-materials for the Approve modal draft.
func (c *Controller) CheckApproveMaterials(ctx context.Context) {
	d := &c.state.Approve
	reqs, err := domain.ParseMaterialRows(d.Materials)
	if err != nil {
		d.CheckError = err.Error()
		c.notify()
		return
	}
	d.CheckError = ""
	d.Checking = true
	c.notify()

	res, err := c.api.CheckMaterials(ctx, d.CommissionID, domain.CheckMaterialsRequest{
		RequiredMaterials: reqs,
	})
	d.Checking = false
	if err != nil {
		d.CheckError = err.Error()
		c.notify()
		return
	}
	d.CheckResult = &res
	c.notify()
}

// ApproveCommission validates ApproveDraft, reserves materials via gRPC, and updates state.
func (c *Controller) ApproveCommission(ctx context.Context) {
	d := &c.state.Approve
	req, err := domain.ValidateApproveInput(d.Materials, d.QuotedAmount, d.QuotedCurrency, d.TTLSeconds, d.AssignedSmithID)
	if err != nil {
		d.Error = err.Error()
		c.notify()
		return
	}
	d.Error = ""
	d.Submitting = true
	c.notify()

	updated, err := c.api.ApproveCommission(ctx, d.CommissionID, req)
	if err != nil {
		d.Submitting = false
		d.Error = err.Error()
		c.notify()
		return
	}

	c.state.UpsertCommission(updated)
	c.state.ShowApprove = false
	c.state.OpenDrawer(updated.ID)
	c.invalidateInventoryCaches()
	c.shell.PushToast("success", "Commission approved", fmt.Sprintf("%s — materials reserved", updated.Title))
	c.notify()
}

// AssignSmith assigns the selected active smith to the currently open commission.
func (c *Controller) AssignSmith(ctx context.Context) {
	comm := c.state.SelectedCommission()
	if comm == nil {
		return
	}
	smithID := strings.TrimSpace(c.state.Drawer.AssignSmithID)
	if smithID == "" {
		c.state.Drawer.Error = "Select an active smith to assign."
		c.notify()
		return
	}
	c.runDrawerMutation(ctx, "assign", func() (domain.Commission, error) {
		return c.api.AssignSmith(ctx, comm.ID, smithID)
	}, "Smith assigned", false)
}

// StartCommission starts forging and consumes reserved materials.
func (c *Controller) StartCommission(ctx context.Context) {
	comm := c.state.SelectedCommission()
	if comm == nil {
		return
	}
	c.runDrawerMutation(ctx, "start", func() (domain.Commission, error) {
		return c.api.StartCommission(ctx, comm.ID)
	}, "Forging started", true)
}

// CompleteCommission completes the currently open commission with optional notes.
func (c *Controller) CompleteCommission(ctx context.Context) {
	comm := c.state.SelectedCommission()
	if comm == nil {
		return
	}
	notes := strings.TrimSpace(c.state.Drawer.CompletionNotes)
	c.runDrawerMutation(ctx, "complete", func() (domain.Commission, error) {
		return c.api.CompleteCommission(ctx, comm.ID, notes)
	}, "Commission completed", false)
}

// CancelCommission cancels the currently open commission and releases reserved materials if any.
func (c *Controller) CancelCommission(ctx context.Context) {
	comm := c.state.SelectedCommission()
	if comm == nil {
		return
	}
	hadReservation := comm.ReservationStatus == domain.ReservationReserved
	reason := strings.TrimSpace(c.state.Drawer.CancelReason)
	c.runDrawerMutation(ctx, "cancel", func() (domain.Commission, error) {
		return c.api.CancelCommission(ctx, comm.ID, reason)
	}, "Commission cancelled", hadReservation)
}

func (c *Controller) runDrawerMutation(
	_ context.Context,
	action string,
	fn func() (domain.Commission, error),
	toastTitle string,
	invalidateInventory bool,
) {
	c.state.Drawer.BusyAction = action
	c.state.Drawer.Error = ""
	c.notify()

	updated, err := fn()
	c.state.Drawer.BusyAction = ""
	if err != nil {
		c.state.Drawer.Error = err.Error()
		c.notify()
		return
	}

	c.state.UpsertCommission(updated)
	c.state.Drawer.CompletionNotes = ""
	c.state.Drawer.CancelReason = ""
	if updated.AssignedSmithID != nil && domain.IsAssignedSmithActive(updated) {
		c.state.Drawer.AssignSmithID = *updated.AssignedSmithID
	}
	if invalidateInventory {
		c.invalidateInventoryCaches()
	}
	c.shell.PushToast("success", toastTitle, updated.Title)
	c.notify()
}

func (c *Controller) invalidateInventoryCaches() {
	c.shell.InvalidateQueries("materials")
	c.shell.InvalidateQueries("material-reservations")
}

func (c *Controller) notify() {
	if c.onChange != nil {
		c.onChange()
	}
}
