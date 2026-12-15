package account

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestMembershipRequiresHistoryAndPreservesEvidence(t *testing.T) {
	entitlements := `{"membership_mode":"enabled","subscriptions":[],"products":[{"product_key":"agent","effective":{"authoritative":false,"tier":{"key":"pro","rank":2},"sources":[{"subscription_id":"sub-1","starts_at":"2026-01-01T00:00:00Z","expires_at":"2027-01-01T00:00:00Z","grant":{"tier":{"key":"pro","rank":2}}},{"subscription_id":"sub-2","starts_at":"start","expires_at":"end","grant":{"tier":null}}]}}]}`
	for _, tc := range []struct {
		name   string
		body   string
		status int
		ok     bool
	}{
		{"valid history", `{"data":` + membershipHistoryFixture + `}`, 200, true},
		{"empty array", `{"data":[]}`, 200, true},
		{"missing data", `{}`, 200, false},
		{"null history", `{"data":null}`, 200, false},
		{"object history", `{"data":{}}`, 200, false},
		{"string history", `{"data":"[]"}`, 200, false},
		{"null history item", `{"data":[null]}`, 200, false},
		{"incomplete history item", `{"data":[{"plan_key":"pro"}]}`, 200, false},
		{"missing source", `{"data":` + strings.Replace(membershipHistoryFixture, `,"source":"apple_app_store"`, "", 1) + `}`, 200, false},
		{"empty source", `{"data":` + strings.Replace(membershipHistoryFixture, `"source":"apple_app_store"`, `"source":""`, 1) + `}`, 200, false},
		{"unavailable", `{"error":{"code":"INTERNAL"}}`, 503, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v1/auth/me":
					reply(w, map[string]string{"user_id": "user1"})
				case "/api/v1/me/entitlements":
					if _, err := fmt.Fprint(w, `{"data":`+entitlements+`}`); err != nil {
						t.Error(err)
					}
				case "/api/v1/me/memberships":
					w.WriteHeader(tc.status)
					if _, err := fmt.Fprint(w, tc.body); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(404)
				}
			})
			if err := m.persist(session{Access: "fixture", Refresh: "refresh", ExpiresIn: 3600}); err != nil {
				t.Fatal(err)
			}
			got, err := m.Membership(context.Background(), "user1")
			if !tc.ok {
				if err == nil || !reflect.DeepEqual(got, Membership{}) {
					t.Fatalf("failed history returned usable result: %+v %v", got, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.History == nil || got.Subscriptions == nil || len(got.Subscriptions) != 0 || len(got.Products) != 1 {
				t.Fatalf("missing evidence: %+v", got)
			}
			eff := got.Products[0].Effective
			if eff.Authoritative || eff.Tier == nil || eff.Tier.Key != "pro" || len(eff.Sources) != 2 || eff.Sources[0].SubscriptionID != "sub-1" || eff.Sources[0].StartsAt != "2026-01-01T00:00:00Z" || eff.Sources[0].ExpiresAt != "2027-01-01T00:00:00Z" || eff.Sources[0].Grant.Tier == nil || eff.Sources[0].Grant.Tier.Key != "pro" || eff.Sources[1].Grant.Tier != nil {
				t.Fatalf("evidence was changed: %+v", eff)
			}
			if tc.name == "valid history" && (len(got.History) != 1 || got.History[0] != expectedMembership().History[0]) {
				t.Fatalf("history was changed: %+v", got.History)
			}
			encoded, err := json.Marshal(got)
			if err != nil || !strings.Contains(string(encoded), `"subscriptions":[]`) || !strings.Contains(string(encoded), `"authoritative":false`) || !strings.Contains(string(encoded), `"tier":null`) {
				t.Fatalf("serialized evidence %s: %v", encoded, err)
			}
		})
	}
}

func TestMembershipRejectsIncompleteAgentEvidence(t *testing.T) {
	valid := `{"membership_mode":"enabled","subscriptions":[],"products":[{"product_key":"agent","effective":{"authoritative":true,"sources":[{"subscription_id":"sub","starts_at":"start","expires_at":"end","grant":{"tier":{"key":"pro"}}}]}}]}`
	for _, tc := range []struct{ name, body string }{
		{"missing products", strings.Replace(valid, `,"products":[{"product_key":"agent","effective":{"authoritative":true,"sources":[{"subscription_id":"sub","starts_at":"start","expires_at":"end","grant":{"tier":{"key":"pro"}}}]}}]`, "", 1)},
		{"null products", strings.Replace(valid, `"products":[`, `"products":null,"ignored":[`, 1)},
		{"missing product key", strings.Replace(valid, `"product_key":"agent",`, "", 1)},
		{"missing effective", strings.Replace(valid, `"effective":{`, `"ignored":{`, 1)},
		{"missing authoritative", strings.Replace(valid, `"authoritative":true,`, "", 1)},
		{"missing sources", strings.Replace(valid, `"sources":`, `"ignored":`, 1)},
		{"null sources", strings.Replace(valid, `"sources":[`, `"sources":null,"ignored":[`, 1)},
		{"missing source subscription", strings.Replace(valid, `"subscription_id":"sub",`, "", 1)},
		{"missing start", strings.Replace(valid, `"starts_at":"start",`, "", 1)},
		{"missing expiry", strings.Replace(valid, `"expires_at":"end",`, "", 1)},
		{"missing grant", strings.Replace(valid, `"grant":`, `"ignored":`, 1)},
		{"missing tier", strings.Replace(valid, `"tier":{"key":"pro"}`, `"ignored":{}`, 1)},
		{"missing tier key", strings.Replace(valid, `"key":"pro"`, `"ignored":"pro"`, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response membershipResponse
			if err := json.Unmarshal([]byte(tc.body), &response); err != nil {
				return
			}
			if got, err := response.membership(); err == nil || !reflect.DeepEqual(got, Membership{}) {
				t.Fatalf("accepted incomplete evidence: %+v %v", got, err)
			}
		})
	}
}

func TestMembershipHistoryUnauthorizedRefreshRechecksUser(t *testing.T) {
	for _, changed := range []bool{false, true} {
		t.Run(fmt.Sprintf("identity_changed_%t", changed), func(t *testing.T) {
			var calls []string
			m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				auth := r.Header.Get("Authorization")
				calls = append(calls, r.URL.Path+" "+auth)
				switch r.URL.Path {
				case "/api/v1/auth/me":
					id := "user1"
					if changed && auth == "Bearer new" {
						id = "user2"
					}
					reply(w, map[string]string{"user_id": id})
				case "/api/v1/auth/refresh":
					reply(w, map[string]any{"access_token": "new", "refresh_token": "new-refresh", "access_token_expires_in": 3600})
				case "/api/v1/me/entitlements":
					if _, err := fmt.Fprint(w, `{"data":`+membershipFixture+`}`); err != nil {
						t.Error(err)
					}
				case "/api/v1/me/memberships":
					if auth == "Bearer old" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					if _, err := fmt.Fprint(w, `{"data":`+membershipHistoryFixture+`}`); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(404)
				}
			})
			if err := m.persist(session{Access: "old", Refresh: "refresh", ExpiresIn: 3600}); err != nil {
				t.Fatal(err)
			}
			got, err := m.Membership(context.Background(), "user1")
			wantCalls := []string{"/api/v1/auth/me Bearer old", "/api/v1/me/entitlements Bearer old", "/api/v1/me/memberships Bearer old", "/api/v1/auth/refresh ", "/api/v1/auth/me Bearer new"}
			if changed {
				if err == nil || err.Error() != "ACCOUNT_USER_MISMATCH" || !reflect.DeepEqual(got, Membership{}) {
					t.Fatalf("got %+v, %v", got, err)
				}
			} else {
				wantCalls = append(wantCalls, "/api/v1/me/memberships Bearer new")
				if err != nil || !reflect.DeepEqual(got, expectedMembership()) {
					t.Fatalf("got %+v, %v", got, err)
				}
			}
			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls=%v want=%v", calls, wantCalls)
			}
		})
	}
}
