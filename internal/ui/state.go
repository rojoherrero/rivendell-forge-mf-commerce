package ui

import (
	"strconv"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

// SubmitDraft stores form values for SubmitCommissionModal.
type SubmitDraft struct {
	Title       string
	Description string
	Category    string
	Priority    string
	Materials   []domain.MaterialDraftRow
	Error       string
	Submitting  bool
}

// ApproveDraft stores form values and live availability preview for ApproveCommissionModal.
type ApproveDraft struct {
	CommissionID    string
	Materials       []domain.MaterialDraftRow
	QuotedAmount    string
	QuotedCurrency  string
	TTLSeconds      string
	AssignedSmithID string
	Checking        bool
	CheckResult     *domain.CheckMaterialsResponse
	CheckError      string
	Error           string
	Submitting      bool
}

// DrawerDraft stores inline form inputs inside CommissionDetailDrawer.
type DrawerDraft struct {
	AssignSmithID   string
	CompletionNotes string
	CancelReason    string
	BusyAction      string
	Error           string
}

// State holds the complete pure-Go view state for the Commerce MFE.
type State struct {
	Auth        domain.AuthSnapshot
	Filter      domain.CommissionFilter
	Commissions []domain.Commission
	Smiths      []domain.ProjectedSmith
	Materials   []domain.Material
	Loading     bool
	Refreshing  bool
	Error       string

	SelectedID  string
	Drawer      DrawerDraft
	ShowSubmit  bool
	SubmitDraft SubmitDraft
	ShowApprove bool
	Approve     ApproveDraft
}

// NewState initializes a default State with the given auth snapshot.
func NewState(auth domain.AuthSnapshot) *State {
	return &State{
		Auth:    auth,
		Loading: true,
	}
}

// FilteredCommissions returns commissions matching the client-side search filter.
func (s *State) FilteredCommissions() []domain.Commission {
	return domain.FilterBySearch(s.Commissions, s.Filter.Search)
}

// SelectedCommission returns the currently selected commission for the drawer, if any.
func (s *State) SelectedCommission() *domain.Commission {
	if s.SelectedID == "" {
		return nil
	}
	for i := range s.Commissions {
		if s.Commissions[i].ID == s.SelectedID {
			return &s.Commissions[i]
		}
	}
	return nil
}

// FindMaterial looks up a material by UUID from the cached catalog.
func (s *State) FindMaterial(id string) (domain.Material, bool) {
	for _, m := range s.Materials {
		if m.ID == id {
			return m, true
		}
	}
	return domain.Material{}, false
}

// FindSmith looks up a projected smith by identity UUID.
func (s *State) FindSmith(id string) (domain.ProjectedSmith, bool) {
	for _, sm := range s.Smiths {
		if sm.IdentityID == id {
			return sm, true
		}
	}
	return domain.ProjectedSmith{}, false
}

// ActiveSmiths returns only active projected smiths suitable for assignment.
func (s *State) ActiveSmiths() []domain.ProjectedSmith {
	out := make([]domain.ProjectedSmith, 0, len(s.Smiths))
	for _, sm := range s.Smiths {
		if sm.Active {
			out = append(out, sm)
		}
	}
	return out
}

// CountByStatus counts loaded commissions in a given status.
func (s *State) CountByStatus(status string) int {
	n := 0
	for _, c := range s.Commissions {
		if c.Status == status {
			n++
		}
	}
	return n
}

// UpsertCommission updates an existing commission in-place or prepends it if new.
func (s *State) UpsertCommission(updated domain.Commission) {
	for i := range s.Commissions {
		if s.Commissions[i].ID == updated.ID {
			s.Commissions[i] = updated
			return
		}
	}
	s.Commissions = append([]domain.Commission{updated}, s.Commissions...)
}

// OpenSubmitModal initializes and opens SubmitCommissionModal.
func (s *State) OpenSubmitModal() {
	s.ShowApprove = false
	s.ShowSubmit = true
	s.SubmitDraft = SubmitDraft{
		Category:  "blades",
		Priority:  domain.PriorityStandard,
		Materials: []domain.MaterialDraftRow{{}},
	}
}

// OpenApproveModal initializes and opens ApproveCommissionModal for the given commission.
func (s *State) OpenApproveModal(c domain.Commission) {
	rows := make([]domain.MaterialDraftRow, 0, len(c.RequiredMaterials)+1)
	for _, req := range c.RequiredMaterials {
		rows = append(rows, domain.MaterialDraftRow{
			MaterialID: req.MaterialID,
			Quantity:   strconv.FormatInt(req.Quantity, 10),
		})
	}
	if len(rows) == 0 {
		rows = append(rows, domain.MaterialDraftRow{})
	}
	quotedAmt := ""
	if c.QuotedAmount != nil {
		quotedAmt = strconv.FormatInt(*c.QuotedAmount, 10)
	}
	quotedCur := c.QuotedCurrency
	if quotedCur == "" {
		quotedCur = "silver_pieces"
	}
	smithID := ""
	if c.AssignedSmithID != nil && domain.IsAssignedSmithActive(c) {
		smithID = *c.AssignedSmithID
	}
	s.ShowSubmit = false
	s.ShowApprove = true
	s.Approve = ApproveDraft{
		CommissionID:    c.ID,
		Materials:       rows,
		QuotedAmount:    quotedAmt,
		QuotedCurrency:  quotedCur,
		TTLSeconds:      "0",
		AssignedSmithID: smithID,
	}
}

// OpenDrawer selects a commission and seeds drawer drafts.
func (s *State) OpenDrawer(id string) {
	s.SelectedID = id
	s.Drawer = DrawerDraft{}
	if c := s.SelectedCommission(); c != nil && c.AssignedSmithID != nil && domain.IsAssignedSmithActive(*c) {
		s.Drawer.AssignSmithID = *c.AssignedSmithID
	}
}

// CloseDrawer closes the detail drawer.
func (s *State) CloseDrawer() {
	s.SelectedID = ""
	s.Drawer = DrawerDraft{}
}

// CloseModals closes any open modal dialogs.
func (s *State) CloseModals() {
	s.ShowSubmit = false
	s.ShowApprove = false
}
