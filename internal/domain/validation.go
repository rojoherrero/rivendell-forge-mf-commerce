package domain

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// MaterialDraftRow represents a single editable material requirement row in Submit/Approve forms.
type MaterialDraftRow struct {
	MaterialID string
	Quantity   string
}

// BuildListQuery builds the URL query string for GET /v1/commissions.
func BuildListQuery(f CommissionFilter, limit, offset int) string {
	q := url.Values{}
	if s := strings.TrimSpace(f.Status); s != "" {
		q.Set("status", s)
	}
	if cat := strings.TrimSpace(f.ItemCategory); cat != "" {
		q.Set("item_category", cat)
	}
	if pri := strings.TrimSpace(f.Priority); pri != "" {
		q.Set("priority", pri)
	}
	if smith := strings.TrimSpace(f.AssignedSmithID); smith != "" {
		q.Set("assigned_smith_id", smith)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	return q.Encode()
}

// FilterBySearch applies client-side case-insensitive search over commissions.
func FilterBySearch(items []Commission, search string) []Commission {
	term := strings.ToLower(strings.TrimSpace(search))
	if term == "" {
		return items
	}
	out := make([]Commission, 0, len(items))
	for _, c := range items {
		smithName := ""
		if c.AssignedSmith != nil {
			smithName = c.AssignedSmith.DisplayName
		}
		if strings.Contains(strings.ToLower(c.Title), term) ||
			strings.Contains(strings.ToLower(c.Description), term) ||
			strings.Contains(strings.ToLower(smithName), term) ||
			strings.Contains(strings.ToLower(c.ID), term) {
			out = append(out, c)
		}
	}
	return out
}

// ParseMaterialRows validates and converts form draft rows into API MaterialRequirement entries.
// Blank rows (empty material_id and empty/zero quantity) are ignored; duplicate material IDs are rejected.
func ParseMaterialRows(rows []MaterialDraftRow) ([]MaterialRequirement, error) {
	seen := make(map[string]struct{}, len(rows))
	reqs := make([]MaterialRequirement, 0, len(rows))
	for idx, row := range rows {
		matID := strings.TrimSpace(row.MaterialID)
		qtyStr := strings.TrimSpace(row.Quantity)
		if matID == "" && qtyStr == "" {
			continue
		}
		if matID == "" {
			return nil, fmt.Errorf("row %d: select a material", idx+1)
		}
		if _, dup := seen[matID]; dup {
			return nil, fmt.Errorf("row %d: duplicate material selected", idx+1)
		}
		qty, err := strconv.ParseInt(qtyStr, 10, 64)
		if err != nil || qty <= 0 {
			return nil, fmt.Errorf("row %d: quantity must be a positive integer", idx+1)
		}
		seen[matID] = struct{}{}
		reqs = append(reqs, MaterialRequirement{
			MaterialID: matID,
			Quantity:   qty,
		})
	}
	return reqs, nil
}

// ValidateSubmitInput validates and builds a SubmitCommissionRequest.
func ValidateSubmitInput(title, description, category, priority string, rows []MaterialDraftRow) (SubmitCommissionRequest, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return SubmitCommissionRequest{}, fmt.Errorf("title is required")
	}
	if len(title) > 200 {
		return SubmitCommissionRequest{}, fmt.Errorf("title must be at most 200 characters")
	}
	description = strings.TrimSpace(description)
	if len(description) > 2000 {
		return SubmitCommissionRequest{}, fmt.Errorf("description must be at most 2000 characters")
	}
	category = strings.TrimSpace(category)
	if !containsString(AllItemCategories, category) {
		return SubmitCommissionRequest{}, fmt.Errorf("select a valid item category")
	}
	priority = strings.TrimSpace(priority)
	if priority == "" {
		priority = PriorityStandard
	}
	if !containsString(AllPriorities, priority) {
		return SubmitCommissionRequest{}, fmt.Errorf("select a valid priority")
	}
	reqs, err := ParseMaterialRows(rows)
	if err != nil {
		return SubmitCommissionRequest{}, err
	}
	return SubmitCommissionRequest{
		Title:             title,
		Description:       description,
		ItemCategory:      category,
		Priority:          priority,
		RequiredMaterials: reqs,
	}, nil
}

// ValidateApproveInput validates and builds an ApproveCommissionRequest.
func ValidateApproveInput(rows []MaterialDraftRow, quotedAmountStr, quotedCurrency, ttlStr, assignedSmithID string) (ApproveCommissionRequest, error) {
	reqs, err := ParseMaterialRows(rows)
	if err != nil {
		return ApproveCommissionRequest{}, err
	}
	req := ApproveCommissionRequest{
		RequiredMaterials: reqs,
	}
	if raw := strings.TrimSpace(quotedAmountStr); raw != "" {
		amt, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || amt < 0 {
			return ApproveCommissionRequest{}, fmt.Errorf("quoted amount must be a non-negative integer")
		}
		req.QuotedAmount = &amt
		cur := strings.TrimSpace(quotedCurrency)
		if cur == "" {
			cur = "silver_pieces"
		}
		if len(cur) > 32 {
			return ApproveCommissionRequest{}, fmt.Errorf("quoted currency must be at most 32 characters")
		}
		req.QuotedCurrency = cur
	}
	if rawTTL := strings.TrimSpace(ttlStr); rawTTL != "" {
		ttl, parseErr := strconv.ParseInt(rawTTL, 10, 64)
		if parseErr != nil || ttl < 0 {
			return ApproveCommissionRequest{}, fmt.Errorf("reservation TTL must be 0 or a positive integer")
		}
		req.ReservationTTLSeconds = &ttl
	}
	if sid := strings.TrimSpace(assignedSmithID); sid != "" {
		req.AssignedSmithID = &sid
	}
	return req, nil
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
