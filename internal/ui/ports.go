package ui

import (
	"context"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

// CommissionsAPI is the narrow outbound port required by the UI controller.
type CommissionsAPI interface {
	ListCommissions(ctx context.Context, filter domain.CommissionFilter) (domain.CommissionListResponse, error)
	GetCommission(ctx context.Context, id string) (domain.Commission, error)
	ListProjectedSmiths(ctx context.Context) (domain.ProjectedSmithListResponse, error)
	ListMaterials(ctx context.Context) (domain.MaterialListResponse, error)
	SubmitCommission(ctx context.Context, req domain.SubmitCommissionRequest) (domain.Commission, error)
	CheckMaterials(ctx context.Context, id string, req domain.CheckMaterialsRequest) (domain.CheckMaterialsResponse, error)
	ApproveCommission(ctx context.Context, id string, req domain.ApproveCommissionRequest) (domain.Commission, error)
	AssignSmith(ctx context.Context, id, smithID string) (domain.Commission, error)
	StartCommission(ctx context.Context, id string) (domain.Commission, error)
	CompleteCommission(ctx context.Context, id, notes string) (domain.Commission, error)
	CancelCommission(ctx context.Context, id, reason string) (domain.Commission, error)
}

// ShellNotifier abstracts ForgeShellBridge UI side-effects (toasts, query invalidation, navigation).
type ShellNotifier interface {
	PushToast(tone, title, description string)
	InvalidateQueries(queryKey ...string)
	Navigate(to string)
}
