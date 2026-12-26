package cloud

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestLinodeAccountTransferKeepsPoolAndPerServerReadsSeparate(t *testing.T) {
	var poolReads, instanceReads atomic.Int32
	l := linodeMetricsFixture(t, func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/v4/account/transfer":
			poolReads.Add(1)
			return response(200, `{"used":35,"quota":100,"billable":0,"region_transfers":[{"id":"id-cgk","used":5,"quota":20,"billable":0}]}`), nil
		case "/v4/linode/instances":
			if r.URL.Query().Get("page") != "2" || r.URL.Query().Get("page_size") != "25" {
				t.Errorf("unexpected pagination: %s", r.URL.RawQuery)
			}
			return response(200, `{"data":[{"id":42,"label":"node-a","region":"us-east"},{"id":99,"label":"node-b","region":"id-cgk"}],"page":2,"pages":2,"results":27}`), nil
		case "/v4/linode/instances/42/transfer":
			instanceReads.Add(1)
			return response(200, `{"used":1073741824,"quota":25,"billable":0}`), nil
		case "/v4/linode/instances/99/transfer":
			instanceReads.Add(1)
			return response(403, `{"errors":[{"reason":"fixture private provider detail"}]}`), nil
		default:
			t.Errorf("unexpected endpoint: %s", r.URL.Path)
			return response(500, `{}`), nil
		}
	})
	raw, err := l.LinodeRead(context.Background(), "account-transfer", "", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	view := raw.(linodeAccountTransferView)
	if poolReads.Load() != 1 || instanceReads.Load() != 2 || view.ListError != "" || len(view.Items) != 2 {
		t.Fatalf("unexpected result: %+v", view)
	}
	if view.Pool == nil || view.Pool.Used == nil || *view.Pool.Used != 35 || len(view.Pool.Regions) != 1 || view.Pool.Regions[0].ID != "id-cgk" {
		t.Fatalf("incorrect official account pool: %+v", view.Pool)
	}
	if view.Page != 2 || view.Pages != 2 || view.Results != 27 {
		t.Fatalf("lost pagination: %+v", view)
	}
	if view.Items[0].Usage == nil || view.Items[0].Usage.UsedBytes == nil || *view.Items[0].Usage.UsedBytes != 1<<30 || view.Items[0].Usage.AccountPool != nil {
		t.Fatalf("incorrect per-instance units: %+v", view.Items[0])
	}
	if view.Items[1].Usage != nil || view.Items[1].Error != "缺少该实例的流量读取权限" {
		t.Fatalf("per-instance failure escaped isolation: %+v", view.Items[1])
	}
}

func TestLinodeAccountTransferWorksWithEmptyAccount(t *testing.T) {
	l := linodeMetricsFixture(t, func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/v4/account/transfer":
			return response(200, `{"used":0,"quota":0,"billable":0}`), nil
		case "/v4/linode/instances":
			return response(200, `{"data":[],"page":1,"pages":1,"results":0}`), nil
		default:
			t.Errorf("unexpected endpoint: %s", r.URL.Path)
			return response(500, `{}`), nil
		}
	})
	view := l.accountTransfer(context.Background(), 1)
	if view.Pool == nil || view.Pool.Used == nil || *view.Pool.Used != 0 || view.ListError != "" || view.Items == nil || len(view.Items) != 0 {
		t.Fatalf("incorrect empty-account transfer results: %+v", view)
	}
}
