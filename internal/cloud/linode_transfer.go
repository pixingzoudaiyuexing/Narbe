package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
)

const transferPageSize = 25

type linodeTransferAmounts struct {
	Used     *float64 `json:"used"`
	Quota    *float64 `json:"quota"`
	Billable *float64 `json:"billable"`
}

type linodeRegionTransfer struct {
	ID string `json:"id"`
	linodeTransferAmounts
}

type linodeTransferPool struct {
	linodeTransferAmounts
	Regions []linodeRegionTransfer `json:"regions"`
}

func transferAmounts(raw map[string]json.RawMessage) linodeTransferAmounts {
	return linodeTransferAmounts{Used: number(raw, "used"), Quota: number(raw, "quota"), Billable: number(raw, "billable")}
}

func (l *Linode) accountTransferPool(ctx context.Context) (linodeTransferPool, error) {
	var raw map[string]json.RawMessage
	if err := l.call(ctx, "GET", "/account/transfer", nil, &raw); err != nil {
		return linodeTransferPool{}, err
	}
	pool := linodeTransferPool{linodeTransferAmounts: transferAmounts(raw), Regions: []linodeRegionTransfer{}}
	var regions []map[string]json.RawMessage
	if field, ok := raw["region_transfers"]; ok && json.Unmarshal(field, &regions) != nil {
		return linodeTransferPool{}, errors.New("地区流量响应格式无效")
	}
	for _, region := range regions {
		var id string
		if json.Unmarshal(region["id"], &id) != nil || id == "" {
			return linodeTransferPool{}, errors.New("地区流量响应缺少地区")
		}
		pool.Regions = append(pool.Regions, linodeRegionTransfer{ID: id, linodeTransferAmounts: transferAmounts(region)})
	}
	return pool, nil
}

type linodeTransferRow struct {
	ID     int           `json:"id"`
	Name   string        `json:"name"`
	Region string        `json:"region"`
	Usage  *TransferView `json:"usage,omitempty"`
	Error  string        `json:"error,omitempty"`
}

type linodeAccountTransferView struct {
	Period    string              `json:"period"`
	QueriedAt int64               `json:"queriedAt"`
	Pool      *linodeTransferPool `json:"pool,omitempty"`
	PoolError string              `json:"poolError,omitempty"`
	Items     []linodeTransferRow `json:"items"`
	ListError string              `json:"listError,omitempty"`
	Page      int                 `json:"page"`
	Pages     int                 `json:"pages"`
	Results   int                 `json:"results"`
}

func transferReadError(err error, fallback, permission string) string {
	var providerErr *Error
	if errors.As(err, &providerErr) {
		switch providerErr.Status {
		case 401, 403:
			return permission
		case 429:
			return "Linode 查询限速，请稍后刷新"
		}
	}
	return fallback
}

func (l *Linode) accountTransfer(ctx context.Context, page int) linodeAccountTransferView {
	now := time.Now().UTC()
	view := linodeAccountTransferView{Period: now.Format("2006-01"), QueriedAt: now.Unix(), Page: page, Pages: 1, Items: []linodeTransferRow{}}
	var poolWG sync.WaitGroup
	poolWG.Go(func() {
		poolCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		pool, err := l.accountTransferPool(poolCtx)
		if err != nil {
			view.PoolError = transferReadError(err, "账号流量暂时无法读取", "当前凭据无法读取共享池，请检查账号读取权限")
			return
		}
		view.Pool = &pool
	})
	l.loadAccountTransferPage(ctx, &view)
	poolWG.Wait()
	return view
}

func (l *Linode) loadAccountTransferPage(ctx context.Context, view *linodeAccountTransferView) {
	var list struct {
		Data []struct {
			ID            int
			Label, Region string
		}
		Page, Pages, Results int
	}
	path := fmt.Sprintf("/linode/instances?page_size=%d&page=%d", transferPageSize, view.Page)
	if err := l.call(ctx, "GET", path, nil, &list); err != nil {
		view.ListError = transferReadError(err, "服务器列表暂时无法读取", "当前凭据无法读取服务器列表，请检查实例读取权限")
		return
	}
	if list.Data == nil || list.Page != view.Page || list.Pages < view.Page || len(list.Data) > transferPageSize || list.Results < len(list.Data) {
		view.ListError = "服务器分页响应不完整，请刷新后重试"
		return
	}
	seen := make(map[int]bool, len(list.Data))
	for _, item := range list.Data {
		if item.ID < 1 || item.Label == "" || item.Region == "" || seen[item.ID] {
			view.ListError = "服务器分页响应缺少有效身份，请刷新后重试"
			view.Items = []linodeTransferRow{}
			return
		}
		seen[item.ID] = true
		view.Items = append(view.Items, linodeTransferRow{ID: item.ID, Name: item.Label, Region: item.Region})
	}
	view.Pages, view.Results = min(list.Pages, 100), list.Results
	// Query only the visible page, with at most four concurrent instance reads.
	var workers sync.WaitGroup
	const concurrency = 4
	for worker := 0; worker < min(concurrency, len(view.Items)); worker++ {
		workers.Go(func() {
			for i := worker; i < len(view.Items); i += concurrency {
				row := &view.Items[i]
				if ctx.Err() != nil {
					row.Error = "查询超时，请刷新本页"
					continue
				}
				rowCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
				usage, err := l.instanceTransfer(rowCtx, strconv.Itoa(row.ID), "")
				cancel()
				if err != nil {
					row.Error = transferReadError(err, "暂时无法读取，点击明细重试", "缺少该实例的流量读取权限")
					continue
				}
				if usage.Period != view.Period {
					row.Error = "账期已变化，请刷新本页"
					continue
				}
				row.Usage = &usage
			}
		})
	}
	workers.Wait()
}
