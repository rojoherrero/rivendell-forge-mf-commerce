package domain

// Role constants aligned with rivendell-forge-identity RBAC.
const (
	RoleSteward     = "steward"
	RoleMasterSmith = "master_smith"
	RoleSmith       = "smith"
	RolePatron      = "patron"
)

// CommissionStatus values aligned with openapi/commissions-v1.yaml.
const (
	StatusSubmitted        = "submitted"
	StatusApproved         = "approved"
	StatusMaterialsExpired = "materials_expired"
	StatusInProgress       = "in_progress"
	StatusCompleted        = "completed"
	StatusCancelled        = "cancelled"
)

// Priority values aligned with openapi/commissions-v1.yaml.
const (
	PriorityStandard = "standard"
	PriorityUrgent   = "urgent"
	PriorityRoyal    = "royal"
)

// ReservationStatus values aligned with openapi/commissions-v1.yaml.
const (
	ReservationNone     = "none"
	ReservationReserved = "reserved"
	ReservationConsumed = "consumed"
	ReservationReleased = "released"
	ReservationExpired  = "expired"
)

// ItemCategory values aligned with openapi/commissions-v1.yaml.
var AllItemCategories = []string{
	"blades",
	"armor",
	"mithril_work",
	"runesmithing",
	"jewelry",
	"archery_fletching",
	"restoration",
}

// AllStatuses defines the canonical display order for commission statuses.
var AllStatuses = []string{
	StatusSubmitted,
	StatusApproved,
	StatusMaterialsExpired,
	StatusInProgress,
	StatusCompleted,
	StatusCancelled,
}

// AllPriorities defines the canonical display order for commission priorities.
var AllPriorities = []string{
	PriorityStandard,
	PriorityUrgent,
	PriorityRoyal,
}

// AuthUser mirrors ForgeAuthSnapshot.user from forge-shell-v1.d.ts.
type AuthUser struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	DisplayName string   `json:"display_name"`
	Roles       []string `json:"roles"`
	Status      string   `json:"status"`
}

// AuthSnapshot mirrors ForgeAuthSnapshot from forge-shell-v1.d.ts.
type AuthSnapshot struct {
	User              *AuthUser
	IsLoading         bool
	IsSteward         bool
	IsWorker          bool
	CanManageProfiles bool
}

// HasRole returns true if the authenticated user holds the specified role.
func (a AuthSnapshot) HasRole(role string) bool {
	if a.User == nil {
		return false
	}
	for _, r := range a.User.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// MaterialRequirement represents one required raw material line item.
type MaterialRequirement struct {
	MaterialID string `json:"material_id"`
	Quantity   int64  `json:"quantity"`
}

// ProjectedSmith mirrors ProjectedSmith from openapi/commissions-v1.yaml.
type ProjectedSmith struct {
	IdentityID   string   `json:"identity_id"`
	DisplayName  string   `json:"display_name"`
	Rank         string   `json:"rank"`
	Availability string   `json:"availability"`
	Specialties  []string `json:"specialties"`
	Bio          string   `json:"bio"`
	Active       bool     `json:"active"`
	UpdatedAt    string   `json:"updated_at"`
}

// HasSpecialty reports whether the smith lists the given item category.
func (s ProjectedSmith) HasSpecialty(category string) bool {
	for _, sp := range s.Specialties {
		if sp == category {
			return true
		}
	}
	return false
}

// ProjectedSmithListResponse mirrors ProjectedSmithListResponse.
type ProjectedSmithListResponse struct {
	Items []ProjectedSmith `json:"items"`
	Total int              `json:"total"`
}

// Material mirrors Material from openapi/materials-v1.yaml.
type Material struct {
	ID                string `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Category          string `json:"category"`
	Unit              string `json:"unit"`
	Rarity            string `json:"rarity"`
	AvailableQty      int64  `json:"available_qty"`
	ReservedQty       int64  `json:"reserved_qty"`
	LowStockThreshold int64  `json:"low_stock_threshold"`
	LowStock          bool   `json:"low_stock"`
	Notes             string `json:"notes"`
}

// MaterialListResponse mirrors MaterialListResponse.
type MaterialListResponse struct {
	Items  []Material `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

// Commission mirrors Commission from openapi/commissions-v1.yaml.
type Commission struct {
	ID                   string                `json:"id"`
	PatronID             string                `json:"patron_id"`
	Title                string                `json:"title"`
	Description          string                `json:"description"`
	ItemCategory         string                `json:"item_category"`
	Priority             string                `json:"priority"`
	Status               string                `json:"status"`
	RequiredMaterials    []MaterialRequirement `json:"required_materials"`
	AssignedSmithID      *string               `json:"assigned_smith_id,omitempty"`
	AssignedSmithActive  *bool                 `json:"assigned_smith_active,omitempty"`
	AssignedSmith        *ProjectedSmith       `json:"assigned_smith,omitempty"`
	ReservationID        *string               `json:"reservation_id,omitempty"`
	ReservationKey       string                `json:"reservation_key"`
	ReservationAttempt   int                   `json:"reservation_attempt"`
	ReservationStatus    string                `json:"reservation_status"`
	ReservationExpiresAt *string               `json:"reservation_expires_at,omitempty"`
	QuotedAmount         *int64                `json:"quoted_amount,omitempty"`
	QuotedCurrency       string                `json:"quoted_currency"`
	QuotedAt             *string               `json:"quoted_at,omitempty"`
	ApprovedBy           *string               `json:"approved_by,omitempty"`
	ApprovedAt           *string               `json:"approved_at,omitempty"`
	StartedAt            *string               `json:"started_at,omitempty"`
	CompletedAt          *string               `json:"completed_at,omitempty"`
	CancelledAt          *string               `json:"cancelled_at,omitempty"`
	CancellationReason   string                `json:"cancellation_reason"`
	CompletionNotes      string                `json:"completion_notes"`
	CreatedBy            string                `json:"created_by"`
	CreatedAt            string                `json:"created_at"`
	UpdatedAt            string                `json:"updated_at"`
}

// CommissionListResponse mirrors CommissionListResponse.
type CommissionListResponse struct {
	Items  []Commission `json:"items"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

// CommissionFilter carries server-side and client-side listing filters.
type CommissionFilter struct {
	Search          string
	Status          string
	ItemCategory    string
	Priority        string
	AssignedSmithID string
}

// SubmitCommissionRequest mirrors SubmitCommissionRequest.
type SubmitCommissionRequest struct {
	PatronID          string                `json:"patron_id,omitempty"`
	Title             string                `json:"title"`
	Description       string                `json:"description,omitempty"`
	ItemCategory      string                `json:"item_category"`
	Priority          string                `json:"priority,omitempty"`
	RequiredMaterials []MaterialRequirement `json:"required_materials,omitempty"`
}

// CheckMaterialsRequest mirrors CheckMaterialsRequest.
type CheckMaterialsRequest struct {
	RequiredMaterials []MaterialRequirement `json:"required_materials,omitempty"`
}

// MaterialAvailabilityItem mirrors MaterialAvailabilityItem.
type MaterialAvailabilityItem struct {
	MaterialID        string `json:"material_id"`
	RequestedQuantity int64  `json:"requested_quantity"`
	AvailableQuantity int64  `json:"available_quantity"`
	Sufficient        bool   `json:"sufficient"`
	Found             bool   `json:"found"`
}

// CheckMaterialsResponse mirrors CheckMaterialsResponse.
type CheckMaterialsResponse struct {
	AllSufficient bool                       `json:"all_sufficient"`
	Items         []MaterialAvailabilityItem `json:"items"`
}

// ApproveCommissionRequest mirrors ApproveCommissionRequest.
type ApproveCommissionRequest struct {
	RequiredMaterials     []MaterialRequirement `json:"required_materials,omitempty"`
	QuotedAmount          *int64                `json:"quoted_amount,omitempty"`
	QuotedCurrency        string                `json:"quoted_currency,omitempty"`
	ReservationTTLSeconds *int64                `json:"reservation_ttl_seconds,omitempty"`
	AssignedSmithID       *string               `json:"assigned_smith_id,omitempty"`
}

// AssignSmithRequest mirrors AssignSmithRequest.
type AssignSmithRequest struct {
	AssignedSmithID string `json:"assigned_smith_id"`
}

// CompleteCommissionRequest mirrors CompleteCommissionRequest.
type CompleteCommissionRequest struct {
	CompletionNotes string `json:"completion_notes,omitempty"`
}

// CancelCommissionRequest mirrors CancelCommissionRequest.
type CancelCommissionRequest struct {
	Reason string `json:"reason,omitempty"`
}
