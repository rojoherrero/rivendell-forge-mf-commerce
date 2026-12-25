package api

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

type fakeTransport struct {
	lastReq Request
	resp    Response
	err     error
}

func (f *fakeTransport) Do(_ context.Context, req Request) (Response, error) {
	f.lastReq = req
	return f.resp, f.err
}

func TestClientEndpoints(t *testing.T) {
	ctx := context.Background()

	t.Run("list commissions and filters", func(t *testing.T) {
		tr := &fakeTransport{resp: Response{Status: 200, Body: []byte(`{"items":[{"id":"c1","title":"Sting"}],"total":1,"limit":100,"offset":0}`)}}
		client := NewClient(tr)
		res, err := client.ListCommissions(ctx, domain.CommissionFilter{Status: domain.StatusSubmitted})
		if err != nil || len(res.Items) != 1 || res.Items[0].ID != "c1" {
			t.Fatalf("unexpected list result: %+v err=%v", res, err)
		}
		if tr.lastReq.Method != "GET" || !strings.Contains(tr.lastReq.Path, "/v1/commissions?") || !strings.Contains(tr.lastReq.Path, "status=submitted") {
			t.Fatalf("unexpected request: %+v", tr.lastReq)
		}
	})

	t.Run("get commission, smiths, materials", func(t *testing.T) {
		tr := &fakeTransport{resp: Response{Status: 200, Body: []byte(`{"id":"c1","title":"Sting"}`)}}
		client := NewClient(tr)
		if c, err := client.GetCommission(ctx, "c1"); err != nil || c.ID != "c1" || tr.lastReq.Path != "/v1/commissions/c1" {
			t.Fatalf("GetCommission failed: %+v err=%v", c, err)
		}

		tr.resp = Response{Status: 200, Body: []byte(`{"items":[{"identity_id":"s1","display_name":"Eol","active":true}],"total":1}`)}
		if sm, err := client.ListProjectedSmiths(ctx); err != nil || len(sm.Items) != 1 || tr.lastReq.Path != "/v1/commissions/smiths" {
			t.Fatalf("ListProjectedSmiths failed: %+v err=%v", sm, err)
		}

		tr.resp = Response{Status: 200, Body: []byte(`{"items":[{"id":"m1","name":"Mithril","unit":"ingot","available_qty":10}],"total":1}`)}
		if mats, err := client.ListMaterials(ctx); err != nil || len(mats.Items) != 1 || tr.lastReq.Path != "/v1/materials?limit=100&offset=0" {
			t.Fatalf("ListMaterials failed: %+v err=%v", mats, err)
		}
	})

	t.Run("mutations", func(t *testing.T) {
		tr := &fakeTransport{resp: Response{Status: 201, Body: []byte(`{"id":"c1","status":"submitted"}`)}}
		client := NewClient(tr)
		if _, err := client.SubmitCommission(ctx, domain.SubmitCommissionRequest{Title: "Glamdring", ItemCategory: "blades"}); err != nil || tr.lastReq.Method != "POST" || tr.lastReq.Path != "/v1/commissions" {
			t.Fatalf("SubmitCommission failed: %v req=%+v", err, tr.lastReq)
		}

		tr.resp = Response{Status: 200, Body: []byte(`{"all_sufficient":true,"items":[{"material_id":"m1","requested_quantity":2,"available_quantity":5,"sufficient":true,"found":true}]}`)}
		if chk, err := client.CheckMaterials(ctx, "c1", domain.CheckMaterialsRequest{}); err != nil || !chk.AllSufficient || tr.lastReq.Path != "/v1/commissions/c1/check-materials" {
			t.Fatalf("CheckMaterials failed: %+v err=%v", chk, err)
		}

		tr.resp = Response{Status: 200, Body: []byte(`{"id":"c1","status":"approved"}`)}
		if _, err := client.ApproveCommission(ctx, "c1", domain.ApproveCommissionRequest{}); err != nil || tr.lastReq.Path != "/v1/commissions/c1/approve" {
			t.Fatalf("ApproveCommission failed: %v", err)
		}
		if _, err := client.AssignSmith(ctx, "c1", "s1"); err != nil || tr.lastReq.Path != "/v1/commissions/c1/assign" {
			t.Fatalf("AssignSmith failed: %v", err)
		}
		if _, err := client.StartCommission(ctx, "c1"); err != nil || tr.lastReq.Path != "/v1/commissions/c1/start" {
			t.Fatalf("StartCommission failed: %v", err)
		}
		if _, err := client.CompleteCommission(ctx, "c1", "Done"); err != nil || tr.lastReq.Path != "/v1/commissions/c1/complete" {
			t.Fatalf("CompleteCommission failed: %v", err)
		}
		if _, err := client.CancelCommission(ctx, "c1", "Withdrawn"); err != nil || tr.lastReq.Path != "/v1/commissions/c1/cancel" {
			t.Fatalf("CancelCommission failed: %v", err)
		}
	})

	t.Run("error parsing and transport failures", func(t *testing.T) {
		tr := &fakeTransport{resp: Response{Status: 409, Body: []byte(`{"code":"insufficient_stock","message":"Not enough mithril","request_id":"req-99"}`)}}
		client := NewClient(tr)
		_, err := client.ApproveCommission(ctx, "c1", domain.ApproveCommissionRequest{})
		if err == nil || !strings.Contains(err.Error(), "Not enough mithril") || !strings.Contains(err.Error(), "req-99") {
			t.Fatalf("unexpected error: %v", err)
		}

		plainErr := ParseAPIError(502, []byte("<html>502</html>"), "Gateway error")
		if plainErr.Message != "Gateway error" || plainErr.Code != "http_502" {
			t.Fatalf("unexpected HTML fallback error: %+v", plainErr)
		}
		textErr := ParseAPIError(400, []byte("bad payload"), "fallback")
		if textErr.Message != "bad payload" {
			t.Fatalf("unexpected plain text error: %+v", textErr)
		}
		emptyErr := ParseAPIError(500, nil, "")
		if emptyErr.Error() != "HTTP 500" {
			t.Fatalf("unexpected empty error: %q", emptyErr.Error())
		}
		blankMsg := &APIError{Status: 403}
		if !strings.Contains(blankMsg.Error(), "HTTP 403") {
			t.Fatalf("unexpected blank APIError.Error(): %q", blankMsg.Error())
		}

		tr.err = errors.New("network down")
		if _, err := client.StartCommission(ctx, "c1"); err == nil || err.Error() != "network down" {
			t.Fatalf("expected transport error, got %v", err)
		}

		tr.err = nil
		tr.resp = Response{Status: 200, Body: []byte(`{invalid json`)}
		if _, err := client.GetCommission(ctx, "c1"); err == nil || !strings.Contains(err.Error(), "decode response") {
			t.Fatalf("expected decode error, got %v", err)
		}
	})
}
