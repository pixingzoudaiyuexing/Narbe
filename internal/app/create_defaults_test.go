package app

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

func TestCreateBatchAndSavedPassword(t *testing.T) {
	h := setup(t)
	response := h.request("POST", "accounts", map[string]any{"name": "批量测试", "provider": "linode", "credentials": map[string]string{"token": "fixture-cloud-token"}}, true)
	var acc account
	if response.Code != 201 || json.Unmarshal(response.Body.Bytes(), &acc) != nil {
		t.Fatal(response.Code, response.Body.String())
	}
	account := acc.ID
	other := h.add(t)
	password := "8Fvz!mQ3u5#rKh"
	batch := intent(account)
	batch.Spec.Key = ""
	batch.Spec.Password = password
	batch.Quantity = 3
	batch.RememberCreate = true
	batch = h.confirm(t, batch)
	changed := batch
	changed.Quantity = 4
	if res := h.request("POST", "jobs", changed, true); res.Code != 409 {
		t.Fatalf("changed quantity accepted: %d", res.Code)
	}
	var replies [2]int
	var wg sync.WaitGroup
	for i := range replies {
		wg.Add(1)
		go func() { defer wg.Done(); replies[i] = h.request("POST", "jobs", batch, true).Code }()
	}
	wg.Wait()
	if replies != [2]int{200, 202} && replies != [2]int{202, 200} {
		t.Fatal(replies)
	}
	for index, name := range []string{"dev-01", "dev-01-02", "dev-01-03"} {
		id := createMember(batch, index).ID
		var payload []byte
		var storedName string
		if err := h.a.S.DB.QueryRow("SELECT name,payload FROM jobs WHERE id=?", id).Scan(&storedName, &payload); err != nil || storedName != name || strings.Contains(string(payload), password) {
			t.Fatalf("unexpected encrypted job %d: %s %v", index, storedName, err)
		}
	}
	var count int
	if err := h.a.S.DB.QueryRow("SELECT count(*) FROM jobs").Scan(&count); err != nil || count != 3 {
		t.Fatalf("wanted three jobs, got %d: %v", count, err)
	}
	path := "create-defaults?accountId=" + account
	response = h.request("GET", path, nil, true)
	var defaults createDefaults
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &defaults) != nil || defaults.Spec.Image != batch.Spec.Image || defaults.PasswordRef != batch.ID || strings.Contains(response.Body.String(), password) || defaults.Spec.Name != "" {
		t.Fatalf("unexpected create defaults status %d", response.Code)
	}
	if res := h.request("GET", "create-defaults?accountId="+other, nil, true); strings.TrimSpace(res.Body.String()) != "null" {
		t.Fatal("defaults crossed accounts")
	}
	reused := intent(account)
	reused.Spec.Key = ""
	reused.ReusePasswordFrom = defaults.PasswordRef
	reused.RememberCreate = true
	reused = h.confirm(t, reused)
	if res := h.request("POST", "jobs", reused, true); res.Code != 202 {
		t.Fatal(res.Code, res.Body.String())
	}
	if res := h.request("DELETE", path, nil, true); res.Code != 200 {
		t.Fatal(res.Code)
	}
	if res := h.request("POST", "jobs", reused, true); res.Code != 200 {
		t.Fatal("saved-password job could not be retried after clearing defaults", res.Code)
	}
	stored := intent(account)
	stored.Spec.Key = ""
	stored.ReusePasswordFrom = defaults.PasswordRef
	if res := h.request("POST", "confirm", stored, true); res.Code != 409 {
		t.Fatal("cleared password could still authorize a new job", res.Code)
	}
	for range 4 {
		if !h.a.runOne(t.Context()) {
			t.Fatal("expected waiting job")
		}
	}
	if h.fake.calls != 4 {
		t.Fatalf("provider dispatch count = %d", h.fake.calls)
	}
}
