package account

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const membershipFixture = `{"membership_mode":"enabled","subscriptions":[{"id":"sub-1","product_key":"agent","plan_key":"pro","status":"active","current_period_end":"2026-12-31T10:00:00+08:00","cancel_at_period_end":false,"source":"private"},{"id":"sub-2","product_key":"other","plan_key":"family","status":"canceled","current_period_end":"2027-01-01T00:00:00Z","cancel_at_period_end":true}],"products":[{"product_key":"agent","secret":"do-not-export","effective":{"authoritative":true,"sources":[{"subscription_id":"sub-1","starts_at":"start","expires_at":"end","grant":{"tier":{"key":"pro","rank":1}}}]}},{"product_key":"other","secret":"do-not-export"}]}`
const membershipHistoryFixture = `[{"id":"sub-1","plan_key":"pro","status":"active","current_period_end":"2026-12-31T10:00:00+08:00","cancel_at_period_end":false,"source":"apple_app_store","secret":"do-not-export"}]`

func expectedMembership() Membership {
	return Membership{
		MembershipMode: "enabled",
		Subscriptions:  []MembershipSubscription{{"sub-1", "agent", "pro", "active", "2026-12-31T10:00:00+08:00", false}, {"sub-2", "other", "family", "canceled", "2027-01-01T00:00:00Z", true}},
		History:        []MembershipHistory{{ID: "sub-1", PlanKey: "pro", Status: "active", CurrentPeriodEnd: "2026-12-31T10:00:00+08:00", CancelAtPeriodEnd: false, Source: "apple_app_store"}},
		Products:       []MembershipProduct{{"agent", MembershipEffective{Authoritative: true, Sources: []MembershipSource{{"sub-1", "start", "end", MembershipGrant{&MembershipTier{"pro"}}}}}}},
	}
}

func TestMembershipResponses(t *testing.T) {
	valid := `{"id":"id","product_key":"product","plan_key":"plan","status":"active","current_period_end":"time","cancel_at_period_end":false}`
	tests := []struct {
		name string
		body string
		want Membership
		fail bool
	}{
		{"all public fields", `{"data":` + membershipFixture + `}`, expectedMembership(), false},
		{"empty subscriptions", `{"data":{"membership_mode":"disabled","subscriptions":[],"products":[]}}`, Membership{MembershipMode: "disabled", Subscriptions: []MembershipSubscription{}, History: expectedMembership().History, Products: []MembershipProduct{}}, false},
		{"missing data", `{}`, Membership{}, true},
		{"null data", `{"data":null}`, Membership{}, true},
		{"wrong data type", `{"data":[]}`, Membership{}, true},
		{"missing mode", `{"data":{"subscriptions":[]}}`, Membership{}, true},
		{"null mode", `{"data":{"membership_mode":null,"subscriptions":[]}}`, Membership{}, true},
		{"empty mode", `{"data":{"membership_mode":"","subscriptions":[]}}`, Membership{}, true},
		{"wrong mode type", `{"data":{"membership_mode":false,"subscriptions":[]}}`, Membership{}, true},
		{"missing subscriptions", `{"data":{"membership_mode":"enabled"}}`, Membership{}, true},
		{"null subscriptions", `{"data":{"membership_mode":"enabled","subscriptions":null}}`, Membership{}, true},
		{"wrong subscriptions type", `{"data":{"membership_mode":"enabled","subscriptions":{}}}`, Membership{}, true},
		{"null item", `{"data":{"membership_mode":"enabled","subscriptions":[null],"products":[]}}`, Membership{}, true},
		{"wrong bool", `{"data":{"membership_mode":"enabled","subscriptions":[` + strings.Replace(valid, `false`, `"false"`, 1) + `],"products":[]}}`, Membership{}, true},
		{"invalid json", `{`, Membership{}, true},
	}
	for _, field := range []string{"id", "product_key", "plan_key", "status", "current_period_end", "cancel_at_period_end"} {
		var item map[string]any
		if err := json.Unmarshal([]byte(valid), &item); err != nil {
			t.Fatal(err)
		}
		delete(item, field)
		missing, err := json.Marshal(item)
		if err != nil {
			t.Fatal(err)
		}
		tests = append(tests, struct {
			name string
			body string
			want Membership
			fail bool
		}{"missing " + field, fmt.Sprintf(`{"data":{"membership_mode":"enabled","subscriptions":[%s],"products":[]}}`, missing), Membership{}, true})
		item[field] = nil
		nullItem, err := json.Marshal(item)
		if err != nil {
			t.Fatal(err)
		}
		tests = append(tests, struct {
			name string
			body string
			want Membership
			fail bool
		}{"null " + field, fmt.Sprintf(`{"data":{"membership_mode":"enabled","subscriptions":[%s],"products":[]}}`, nullItem), Membership{}, true})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer fixture" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				switch r.URL.Path {
				case "/api/v1/auth/me":
					reply(w, map[string]string{"user_id": "user1"})
				case "/api/v1/me/entitlements":
					if _, err := w.Write([]byte(tt.body)); err != nil {
						t.Error(err)
					}
				case "/api/v1/me/memberships":
					if _, err := fmt.Fprint(w, `{"data":`+membershipHistoryFixture+`}`); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected path: %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			if err := m.persist(session{Access: "fixture", Refresh: "secret-refresh", ExpiresIn: 3600}); err != nil {
				t.Fatal(err)
			}
			before := store.value
			got, err := m.Membership(context.Background(), "user1")
			if (err != nil) != tt.fail || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("membership=%+v error=%v want=%+v fail=%v", got, err, tt.want, tt.fail)
			}
			if store.value != before {
				t.Fatal("membership lookup changed the session")
			}
			if !tt.fail {
				encoded, err := json.Marshal(got)
				if err != nil || strings.Contains(string(encoded), "fixture") || strings.Contains(string(encoded), "secret") || strings.Contains(string(encoded), `"source":"private"`) {
					t.Fatalf("unexpected serialized membership: %s %v", encoded, err)
				}
			}
		})
	}
}

func TestMembershipIdentityAndErrors(t *testing.T) {
	var calls []string
	m, store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		if r.URL.Path == "/api/v1/auth/me" {
			reply(w, map[string]string{"user_id": "user2"})
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	if _, err := m.Membership(context.Background(), ""); err == nil || err.Error() != "ACCOUNT_USER_ID_REQUIRED" {
		t.Fatalf("missing user: %v", err)
	}
	if _, err := m.Membership(context.Background(), "user1"); err == nil || err.Error() != "ACCOUNT_SIGN_IN_REQUIRED" {
		t.Fatalf("signed out: %v", err)
	}
	store.value = `{"access_token":"fixture"}`
	if _, err := m.Membership(context.Background(), "user1"); err == nil || err.Error() != "ACCOUNT_SESSION_INVALID" {
		t.Fatalf("invalid session: %v", err)
	}
	store.fail = errors.New("storage error")
	if _, err := m.Membership(context.Background(), "user1"); !errors.Is(err, store.fail) {
		t.Fatalf("storage error: %v", err)
	}
	store.fail = nil
	if err := m.persist(session{Access: "fixture", Refresh: "refresh", ExpiresIn: 3600}); err != nil {
		t.Fatal(err)
	}
	got, err := m.Membership(context.Background(), "user1")
	if err == nil || err.Error() != "ACCOUNT_USER_MISMATCH" || !reflect.DeepEqual(got, Membership{}) || !reflect.DeepEqual(calls, []string{"/api/v1/auth/me"}) {
		t.Fatalf("membership=%+v err=%v calls=%v", got, err, calls)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Membership(ctx, "user1"); !errors.Is(err, errNetwork) {
		t.Fatalf("canceled request: %v", err)
	}
}

func TestMembershipRefresh(t *testing.T) {
	for _, mode := range []string{"expiring", "profile unauthorized", "entitlements unauthorized", "changed user", "refresh rejected", "retry rejected", "service error"} {
		t.Run(mode, func(t *testing.T) {
			var calls []string
			m, store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				auth := r.Header.Get("Authorization")
				calls = append(calls, r.URL.Path+" "+auth)
				switch r.URL.Path {
				case "/api/v1/auth/refresh":
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !reflect.DeepEqual(body, map[string]string{"refresh_token": "old-refresh"}) {
						t.Errorf("refresh request: %v %v", body, err)
					}
					if mode == "refresh rejected" {
						w.WriteHeader(http.StatusUnauthorized)
						if _, err := w.Write([]byte(`{"error":{"code":"AUTH_INVALID_TOKEN"}}`)); err != nil {
							t.Error(err)
						}
						return
					}
					reply(w, map[string]any{"access_token": "new", "refresh_token": "new-refresh", "access_token_expires_in": 3600})
				case "/api/v1/auth/me":
					if mode == "profile unauthorized" && auth == "Bearer old" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					id := "user1"
					if mode == "changed user" && auth == "Bearer new" {
						id = "user2"
					}
					reply(w, map[string]string{"user_id": id})
				case "/api/v1/me/entitlements":
					if mode == "service error" {
						w.WriteHeader(http.StatusServiceUnavailable)
						return
					}
					if auth == "Bearer old" || mode == "retry rejected" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					if _, err := fmt.Fprint(w, `{"data":`+membershipFixture+`}`); err != nil {
						t.Error(err)
					}
				case "/api/v1/me/memberships":
					if _, err := fmt.Fprint(w, `{"data":`+membershipHistoryFixture+`}`); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected path: %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			expires := int64(3600)
			if mode == "expiring" {
				expires = 10
			}
			if err := m.persist(session{Access: "old", Refresh: "old-refresh", ExpiresIn: expires}); err != nil {
				t.Fatal(err)
			}
			got, err := m.Membership(context.Background(), "user1")
			profileOld, profileNew := "/api/v1/auth/me Bearer old", "/api/v1/auth/me Bearer new"
			entOld, entNew := "/api/v1/me/entitlements Bearer old", "/api/v1/me/entitlements Bearer new"
			refresh := "/api/v1/auth/refresh "
			wantCalls := []string{profileOld, entOld, refresh, profileNew, entNew}
			switch mode {
			case "expiring":
				wantCalls = []string{refresh, profileNew, entNew}
			case "profile unauthorized":
				wantCalls = []string{profileOld, refresh, profileNew, entNew}
			case "changed user":
				wantCalls = []string{profileOld, entOld, refresh, profileNew}
			case "refresh rejected":
				wantCalls = []string{profileOld, entOld, refresh}
			case "service error":
				wantCalls = []string{profileOld, entOld}
			}
			if mode == "expiring" || mode == "profile unauthorized" || mode == "entitlements unauthorized" {
				wantCalls = append(wantCalls, "/api/v1/me/memberships Bearer new")
			}
			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls=%v want=%v", calls, wantCalls)
			}
			if mode == "expiring" || mode == "profile unauthorized" || mode == "entitlements unauthorized" {
				want := expectedMembership()
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("membership=%+v err=%v", got, err)
				}
			} else if err == nil || !reflect.DeepEqual(got, Membership{}) {
				t.Fatalf("expected failure: membership=%+v err=%v", got, err)
			}
			if mode == "changed user" && err.Error() != "ACCOUNT_USER_MISMATCH" {
				t.Fatalf("changed user: %v", err)
			}
			if mode == "refresh rejected" && store.value != "" {
				t.Fatal("rejected session retained")
			}
		})
	}
}

func TestMembershipSerializesLogoutAndAccountSwitch(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/me":
			id := "user1"
			if r.Header.Get("Authorization") == "Bearer user2-token" {
				id = "user2"
			}
			reply(w, map[string]string{"user_id": id})
		case "/api/v1/me/entitlements":
			close(entered)
			<-release
			if _, err := fmt.Fprint(w, `{"data":`+membershipFixture+`}`); err != nil {
				t.Error(err)
			}
		case "/api/v1/me/memberships":
			if _, err := fmt.Fprint(w, `{"data":`+membershipHistoryFixture+`}`); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	if err := m.persist(session{Access: "user1-token", Refresh: "refresh1", ExpiresIn: 3600}); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := m.Membership(context.Background(), "user1")
		done <- err
	}()
	<-entered
	if m.mu.TryLock() {
		m.mu.Unlock()
		close(release)
		t.Fatal("manager lock not held during membership request")
	}
	logout := make(chan error, 1)
	go func() { logout <- m.Logout() }()
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := <-logout; err != nil {
		t.Fatal(err)
	}
	if _, err := m.Membership(context.Background(), "user1"); err == nil || err.Error() != "ACCOUNT_SIGN_IN_REQUIRED" {
		t.Fatalf("after logout: %v", err)
	}
	m.mu.Lock()
	err := m.persist(session{Access: "user2-token", Refresh: "refresh2", ExpiresIn: 3600})
	m.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := m.Membership(context.Background(), "user1"); err == nil || err.Error() != "ACCOUNT_USER_MISMATCH" || !reflect.DeepEqual(got, Membership{}) {
		t.Fatalf("after account switch: membership=%+v err=%v", got, err)
	}
}
