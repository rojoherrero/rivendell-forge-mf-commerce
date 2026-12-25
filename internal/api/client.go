package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

// Client calls Commissions and Materials REST endpoints through the injected Transport port.
type Client struct {
	transport Transport
}

// NewClient creates a new API client backed by the given Transport.
func NewClient(transport Transport) *Client {
	return &Client{transport: transport}
}

// ListCommissions calls GET /v1/commissions with optional filters.
func (c *Client) ListCommissions(ctx context.Context, filter domain.CommissionFilter) (domain.CommissionListResponse, error) {
	path := "/v1/commissions"
	if q := domain.BuildListQuery(filter, 100, 0); q != "" {
		path += "?" + q
	}
	var out domain.CommissionListResponse
	err := c.doJSON(ctx, "GET", path, nil, &out, "Failed to load commissions")
	return out, err
}

// GetCommission calls GET /v1/commissions/{commission_id}.
func (c *Client) GetCommission(ctx context.Context, id string) (domain.Commission, error) {
	var out domain.Commission
	path := fmt.Sprintf("/v1/commissions/%s", url.PathEscape(id))
	err := c.doJSON(ctx, "GET", path, nil, &out, "Failed to load commission details")
	return out, err
}

// ListProjectedSmiths calls GET /v1/commissions/smiths.
func (c *Client) ListProjectedSmiths(ctx context.Context) (domain.ProjectedSmithListResponse, error) {
	var out domain.ProjectedSmithListResponse
	err := c.doJSON(ctx, "GET", "/v1/commissions/smiths", nil, &out, "Failed to load projected smiths")
	return out, err
}

// ListMaterials calls GET /v1/materials?limit=100&offset=0.
func (c *Client) ListMaterials(ctx context.Context) (domain.MaterialListResponse, error) {
	var out domain.MaterialListResponse
	err := c.doJSON(ctx, "GET", "/v1/materials?limit=100&offset=0", nil, &out, "Failed to load materials catalog")
	return out, err
}

// SubmitCommission calls POST /v1/commissions.
func (c *Client) SubmitCommission(ctx context.Context, req domain.SubmitCommissionRequest) (domain.Commission, error) {
	var out domain.Commission
	err := c.doJSON(ctx, "POST", "/v1/commissions", req, &out, "Failed to submit commission")
	return out, err
}

// CheckMaterials calls POST /v1/commissions/{commission_id}/check-materials.
func (c *Client) CheckMaterials(ctx context.Context, id string, req domain.CheckMaterialsRequest) (domain.CheckMaterialsResponse, error) {
	var out domain.CheckMaterialsResponse
	path := fmt.Sprintf("/v1/commissions/%s/check-materials", url.PathEscape(id))
	err := c.doJSON(ctx, "POST", path, req, &out, "Failed to check material availability")
	return out, err
}

// ApproveCommission calls POST /v1/commissions/{commission_id}/approve.
func (c *Client) ApproveCommission(ctx context.Context, id string, req domain.ApproveCommissionRequest) (domain.Commission, error) {
	var out domain.Commission
	path := fmt.Sprintf("/v1/commissions/%s/approve", url.PathEscape(id))
	err := c.doJSON(ctx, "POST", path, req, &out, "Failed to approve commission")
	return out, err
}

// AssignSmith calls POST /v1/commissions/{commission_id}/assign.
func (c *Client) AssignSmith(ctx context.Context, id, smithID string) (domain.Commission, error) {
	var out domain.Commission
	path := fmt.Sprintf("/v1/commissions/%s/assign", url.PathEscape(id))
	err := c.doJSON(ctx, "POST", path, domain.AssignSmithRequest{AssignedSmithID: smithID}, &out, "Failed to assign smith")
	return out, err
}

// StartCommission calls POST /v1/commissions/{commission_id}/start.
func (c *Client) StartCommission(ctx context.Context, id string) (domain.Commission, error) {
	var out domain.Commission
	path := fmt.Sprintf("/v1/commissions/%s/start", url.PathEscape(id))
	err := c.doJSON(ctx, "POST", path, nil, &out, "Failed to start forging")
	return out, err
}

// CompleteCommission calls POST /v1/commissions/{commission_id}/complete.
func (c *Client) CompleteCommission(ctx context.Context, id, notes string) (domain.Commission, error) {
	var out domain.Commission
	path := fmt.Sprintf("/v1/commissions/%s/complete", url.PathEscape(id))
	err := c.doJSON(ctx, "POST", path, domain.CompleteCommissionRequest{CompletionNotes: notes}, &out, "Failed to complete commission")
	return out, err
}

// CancelCommission calls POST /v1/commissions/{commission_id}/cancel.
func (c *Client) CancelCommission(ctx context.Context, id, reason string) (domain.Commission, error) {
	var out domain.Commission
	path := fmt.Sprintf("/v1/commissions/%s/cancel", url.PathEscape(id))
	err := c.doJSON(ctx, "POST", path, domain.CancelCommissionRequest{Reason: reason}, &out, "Failed to cancel commission")
	return out, err
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, dest any, fallbackErr string) error {
	req := Request{
		Method:  method,
		Path:    path,
		Headers: map[string]string{"Accept": "application/json"},
	}
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		req.Body = raw
		req.Headers["Content-Type"] = "application/json"
	}
	resp, err := c.transport.Do(ctx, req)
	if err != nil {
		return err
	}
	if resp.Status < 200 || resp.Status >= 300 {
		return ParseAPIError(resp.Status, resp.Body, fallbackErr)
	}
	if dest == nil || len(resp.Body) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Body, dest); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
