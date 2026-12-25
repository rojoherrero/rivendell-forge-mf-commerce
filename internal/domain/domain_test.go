package domain

import (
	"strings"
	"testing"
)

func strPtr(v string) *string { return &v }
func boolPtr(v bool) *bool    { return &v }
func int64Ptr(v int64) *int64 { return &v }

func TestPermissionsAndDeactivatedSmithGuard(t *testing.T) {
	steward := AuthSnapshot{
		User:      &AuthUser{ID: "steward-1", Roles: []string{RoleSteward}},
		IsSteward: true,
	}
	master := AuthSnapshot{
		User:              &AuthUser{ID: "master-1", Roles: []string{RoleMasterSmith}},
		IsWorker:          true,
		CanManageProfiles: true,
	}
	smith := AuthSnapshot{
		User:     &AuthUser{ID: "smith-1", Roles: []string{RoleSmith}},
		IsWorker: true,
	}
	otherSmith := AuthSnapshot{
		User:     &AuthUser{ID: "smith-2", Roles: []string{RoleSmith}},
		IsWorker: true,
	}
	patron := AuthSnapshot{
		User: &AuthUser{ID: "patron-1", Roles: []string{RolePatron}},
	}
	anon := AuthSnapshot{}

	if !IsStaff(steward) || !IsStaff(smith) || IsStaff(patron) || IsStaff(anon) {
		t.Fatalf("unexpected IsStaff results")
	}
	if !CanSubmit(patron) || !CanSubmit(steward) || CanSubmit(smith) {
		t.Fatalf("unexpected CanSubmit results")
	}
	if !CanCheckMaterials(smith) || CanCheckMaterials(patron) {
		t.Fatalf("unexpected CanCheckMaterials results")
	}

	submitted := Commission{ID: "c-1", PatronID: "patron-1", Status: StatusSubmitted}
	if !CanApprove(master, submitted) || CanApprove(smith, submitted) {
		t.Fatalf("unexpected CanApprove for submitted")
	}
	if !CanAssign(steward, submitted) || CanAssign(patron, submitted) {
		t.Fatalf("unexpected CanAssign for submitted")
	}
	if !CanCancel(patron, submitted) || !CanCancel(steward, submitted) || CanCancel(smith, submitted) {
		t.Fatalf("unexpected CanCancel for submitted")
	}

	approvedUnassigned := Commission{ID: "c-2", PatronID: "patron-1", Status: StatusApproved}
	if CanStart(steward, approvedUnassigned) {
		t.Fatalf("unassigned approved commission must not be startable")
	}
	if !strings.Contains(StartBlockedReason(steward, approvedUnassigned), "Assign an active smith") {
		t.Fatalf("expected unassigned start blocked reason, got %q", StartBlockedReason(steward, approvedUnassigned))
	}
	if CanCancel(patron, approvedUnassigned) || !CanCancel(master, approvedUnassigned) {
		t.Fatalf("patron should not cancel approved commission, master_smith should")
	}

	approvedInactive := Commission{
		ID:                  "c-3",
		Status:              StatusApproved,
		AssignedSmithID:     strPtr("smith-1"),
		AssignedSmithActive: boolPtr(false),
	}
	if !HasDeactivatedSmithWarning(approvedInactive) || IsAssignedSmithActive(approvedInactive) {
		t.Fatalf("expected deactivated smith warning")
	}
	if CanStart(smith, approvedInactive) || CanStart(steward, approvedInactive) {
		t.Fatalf("deactivated smith must block start")
	}
	if !strings.Contains(StartBlockedReason(steward, approvedInactive), "deactivated") {
		t.Fatalf("expected deactivated start blocked reason")
	}

	approvedActive := Commission{
		ID:                  "c-4",
		Status:              StatusApproved,
		AssignedSmithID:     strPtr("smith-1"),
		AssignedSmithActive: boolPtr(true),
	}
	if !CanStart(smith, approvedActive) || CanStart(otherSmith, approvedActive) || !CanStart(steward, approvedActive) {
		t.Fatalf("unexpected CanStart for active assigned smith")
	}
	if StartBlockedReason(smith, approvedActive) != "" || StartBlockedReason(patron, approvedActive) != "" {
		t.Fatalf("expected empty blocked reason")
	}

	inProgress := Commission{
		ID:              "c-5",
		Status:          StatusInProgress,
		AssignedSmithID: strPtr("smith-1"),
	}
	if !CanComplete(smith, inProgress) || CanComplete(otherSmith, inProgress) || !CanComplete(master, inProgress) {
		t.Fatalf("unexpected CanComplete results")
	}
	if CanComplete(smith, approvedActive) {
		t.Fatalf("approved commission must not be completable")
	}
	if StartBlockedReason(steward, inProgress) != "" {
		t.Fatalf("in_progress should not report start blocked reason")
	}

	completed := Commission{ID: "c-6", Status: StatusCompleted}
	if CanCancel(steward, completed) || CanAssign(steward, completed) {
		t.Fatalf("terminal completed commission must not be cancellable or assignable")
	}
	if IsAssignedToUser(anon, approvedActive) {
		t.Fatalf("anon user must not match assignment")
	}
}

func TestLabelsAndFormatting(t *testing.T) {
	for _, st := range append(append([]string{}, AllStatuses...), "custom_state", "") {
		if StatusLabel(st) == "" || StatusTone(st) == "" {
			t.Fatalf("empty label/tone for status %q", st)
		}
	}
	for _, pri := range append(append([]string{}, AllPriorities...), "other") {
		if PriorityLabel(pri) == "" || PriorityTone(pri) == "" {
			t.Fatalf("empty label/tone for priority %q", pri)
		}
	}
	for _, cat := range append(append([]string{}, AllItemCategories...), "unknown_craft") {
		if CategoryLabel(cat) == "" {
			t.Fatalf("empty label for category %q", cat)
		}
	}
	for _, rs := range []string{ReservationNone, ReservationReserved, ReservationConsumed, ReservationReleased, ReservationExpired, "weird"} {
		if ReservationLabel(rs) == "" || ReservationTone(rs) == "" {
			t.Fatalf("empty reservation label/tone for %q", rs)
		}
	}

	if got := FormatQuote(nil, ""); got != "Unquoted" {
		t.Fatalf("expected Unquoted, got %q", got)
	}
	if got := FormatQuote(int64Ptr(1500), ""); got != "1500 Silver Pieces" {
		t.Fatalf("unexpected quote %q", got)
	}
	if got := FormatTimestamp(nil); got != "—" {
		t.Fatalf("expected dash, got %q", got)
	}
	if got := FormatTimestamp(strPtr("2026-12-25T10:30:00Z")); got != "2026-12-25 10:30 UTC" {
		t.Fatalf("unexpected timestamp %q", got)
	}
	if got := FormatTimestampValue("raw-date"); got != "raw-date" {
		t.Fatalf("expected passthrough timestamp, got %q", got)
	}
	if got := FormatTimestampValue(""); got != "—" {
		t.Fatalf("expected dash for blank timestamp, got %q", got)
	}
	if got := ShortID("12345678-aaaa-bbbb"); got != "12345678" {
		t.Fatalf("unexpected short id %q", got)
	}
	if got := ShortID("abc"); got != "abc" {
		t.Fatalf("unexpected short id %q", got)
	}

	sm := ProjectedSmith{Specialties: []string{"blades", "mithril_work"}}
	if !sm.HasSpecialty("blades") || sm.HasSpecialty("jewelry") {
		t.Fatalf("unexpected HasSpecialty result")
	}
}

func TestValidationAndQueries(t *testing.T) {
	q := BuildListQuery(CommissionFilter{
		Status:          StatusApproved,
		ItemCategory:    "blades",
		Priority:        PriorityRoyal,
		AssignedSmithID: "smith-1",
	}, 50, 10)
	for _, want := range []string{"status=approved", "item_category=blades", "priority=royal", "assigned_smith_id=smith-1", "limit=50", "offset=10"} {
		if !strings.Contains(q, want) {
			t.Fatalf("query %q missing %q", q, want)
		}
	}

	items := []Commission{
		{ID: "id-1", Title: "Anduril Blade", Description: "Flame of the West", AssignedSmith: &ProjectedSmith{DisplayName: "Celebrimbor"}},
		{ID: "id-2", Title: "Mithril Coat", Description: "Light chainmail"},
	}
	if len(FilterBySearch(items, "")) != 2 {
		t.Fatalf("empty search should return all items")
	}
	if got := FilterBySearch(items, "celebrimbor"); len(got) != 1 || got[0].ID != "id-1" {
		t.Fatalf("expected smith match, got %+v", got)
	}

	req, err := ValidateSubmitInput("  Reforge Narsil ", "Ancient shards", "blades", "", []MaterialDraftRow{
		{MaterialID: "", Quantity: ""},
		{MaterialID: "mat-1", Quantity: "4"},
	})
	if err != nil {
		t.Fatalf("unexpected submit error: %v", err)
	}
	if req.Priority != PriorityStandard || len(req.RequiredMaterials) != 1 || req.RequiredMaterials[0].Quantity != 4 {
		t.Fatalf("unexpected submit request: %+v", req)
	}

	if _, err := ValidateSubmitInput("", "", "blades", "standard", nil); err == nil {
		t.Fatalf("expected blank title error")
	}
	if _, err := ValidateSubmitInput(strings.Repeat("a", 201), "", "blades", "standard", nil); err == nil {
		t.Fatalf("expected long title error")
	}
	if _, err := ValidateSubmitInput("ok", strings.Repeat("b", 2001), "blades", "standard", nil); err == nil {
		t.Fatalf("expected long desc error")
	}
	if _, err := ValidateSubmitInput("ok", "", "invalid", "standard", nil); err == nil {
		t.Fatalf("expected invalid category error")
	}
	if _, err := ValidateSubmitInput("ok", "", "blades", "invalid", nil); err == nil {
		t.Fatalf("expected invalid priority error")
	}
	if _, err := ParseMaterialRows([]MaterialDraftRow{{MaterialID: "", Quantity: "2"}}); err == nil {
		t.Fatalf("expected missing material error")
	}
	if _, err := ParseMaterialRows([]MaterialDraftRow{{MaterialID: "m1", Quantity: "2"}, {MaterialID: "m1", Quantity: "3"}}); err == nil {
		t.Fatalf("expected duplicate material error")
	}
	if _, err := ParseMaterialRows([]MaterialDraftRow{{MaterialID: "m1", Quantity: "0"}}); err == nil {
		t.Fatalf("expected non-positive quantity error")
	}

	appReq, err := ValidateApproveInput([]MaterialDraftRow{{MaterialID: "m1", Quantity: "3"}}, "2500", "", "3600", "smith-1")
	if err != nil {
		t.Fatalf("unexpected approve error: %v", err)
	}
	if appReq.QuotedAmount == nil || *appReq.QuotedAmount != 2500 || appReq.QuotedCurrency != "silver_pieces" || *appReq.ReservationTTLSeconds != 3600 || *appReq.AssignedSmithID != "smith-1" {
		t.Fatalf("unexpected approve req: %+v", appReq)
	}
	if _, err := ValidateApproveInput(nil, "-5", "", "", ""); err == nil {
		t.Fatalf("expected negative quote error")
	}
	if _, err := ValidateApproveInput(nil, "100", strings.Repeat("x", 33), "", ""); err == nil {
		t.Fatalf("expected long currency error")
	}
	if _, err := ValidateApproveInput(nil, "", "", "-1", ""); err == nil {
		t.Fatalf("expected negative ttl error")
	}
}
