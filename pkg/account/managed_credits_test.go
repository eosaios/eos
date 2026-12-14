package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func creditInt(value int64) *int64 { return &value }

func TestManagedCreditsResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
		want ManagedCredits
		fail bool
	}{
		{"positive exact integer", `{"data":{"enabled":true,"summary":{"available_micro":9007199254740993,"micro_per_credit":1000000}}}`, ManagedCredits{Enabled: true, AvailableMicro: creditInt(9007199254740993), MicroPerCredit: creditInt(1000000)}, false},
		{"zero", `{"data":{"enabled":true,"summary":{"available_micro":0,"micro_per_credit":1000000}}}`, ManagedCredits{Enabled: true, AvailableMicro: creditInt(0), MicroPerCredit: creditInt(1000000)}, false},
		{"disabled without summary", `{"data":{"enabled":false}}`, ManagedCredits{Enabled: false}, false},
		{"disabled with summary", `{"data":{"enabled":false,"summary":{"available_micro":100,"micro_per_credit":1000000}}}`, ManagedCredits{Enabled: false}, false},
		{"missing data", `{}`, ManagedCredits{}, true},
		{"null data", `{"data":null}`, ManagedCredits{}, true},
		{"missing enabled", `{"data":{"summary":{"available_micro":0,"micro_per_credit":1}}}`, ManagedCredits{}, true},
		{"null enabled", `{"data":{"enabled":null}}`, ManagedCredits{}, true},
		{"invalid enabled", `{"data":{"enabled":"false"}}`, ManagedCredits{}, true},
		{"missing summary", `{"data":{"enabled":true}}`, ManagedCredits{}, true},
		{"null summary", `{"data":{"enabled":true,"summary":null}}`, ManagedCredits{}, true},
		{"missing available", `{"data":{"enabled":true,"summary":{"micro_per_credit":1}}}`, ManagedCredits{}, true},
		{"null available", `{"data":{"enabled":true,"summary":{"available_micro":null,"micro_per_credit":1}}}`, ManagedCredits{}, true},
		{"missing divisor", `{"data":{"enabled":true,"summary":{"available_micro":0}}}`, ManagedCredits{}, true},
		{"null divisor", `{"data":{"enabled":true,"summary":{"available_micro":0,"micro_per_credit":null}}}`, ManagedCredits{}, true},
		{"zero divisor", `{"data":{"enabled":true,"summary":{"available_micro":0,"micro_per_credit":0}}}`, ManagedCredits{}, true},
		{"negative divisor", `{"data":{"enabled":true,"summary":{"available_micro":0,"micro_per_credit":-1}}}`, ManagedCredits{}, true},
		{"negative available", `{"data":{"enabled":true,"summary":{"available_micro":-1,"micro_per_credit":1}}}`, ManagedCredits{}, true},
		{"fraction", `{"data":{"enabled":true,"summary":{"available_micro":0.5,"micro_per_credit":1}}}`, ManagedCredits{}, true},
		{"overflow", `{"data":{"enabled":true,"summary":{"available_micro":9223372036854775808,"micro_per_credit":1}}}`, ManagedCredits{}, true},
		{"string number", `{"data":{"enabled":true,"summary":{"available_micro":"0","micro_per_credit":1}}}`, ManagedCredits{}, true},
		{"invalid json", `{`, ManagedCredits{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/auth/me" && r.Method == http.MethodGet && r.Header.Get("Authorization") == "Bearer fixture" {
					reply(w, map[string]string{"user_id": "user1"})
					return
				}
				if r.Method != http.MethodGet || r.URL.Path != "/api/v1/products/managed/credits" || r.Header.Get("Authorization") != "Bearer fixture" {
					t.Error("incorrect managed credits request")
				}
				if _, err := w.Write([]byte(tt.body)); err != nil {
					t.Error(err)
				}
			})
			if err := m.persist(session{Access: "fixture", Refresh: "refresh-fixture", ExpiresIn: 3600}); err != nil {
				t.Fatal(err)
			}
			before := store.value
			got, err := m.ManagedCredits(context.Background(), "user1")
			if (err != nil) != tt.fail || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("credits=%+v error=%v, want=%+v failure=%v", got, err, tt.want, tt.fail)
			}
			if store.value != before {
				t.Fatal("credit lookup changed the session")
			}
		})
	}
}

func TestManagedCreditsIdentityAndErrors(t *testing.T) {
	m, store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		if _, err := w.Write([]byte(`{"error":{"code":"UNAVAILABLE"}}`)); err != nil {
			t.Error(err)
		}
	})
	if _, err := m.ManagedCredits(context.Background(), "user1"); err == nil || err.Error() != "ACCOUNT_SIGN_IN_REQUIRED" {
		t.Fatalf("signed out: %v", err)
	}
	store.value = `{"access_token":"fixture"}`
	if _, err := m.ManagedCredits(context.Background(), "user1"); err == nil || err.Error() != "ACCOUNT_SESSION_INVALID" {
		t.Fatalf("invalid session: %v", err)
	}
	store.fail = errors.New("store unavailable")
	if _, err := m.ManagedCredits(context.Background(), "user1"); !errors.Is(err, store.fail) {
		t.Fatalf("storage error: %v", err)
	}
	store.fail = nil
	if err := m.persist(session{Access: "fixture", Refresh: "refresh-fixture", ExpiresIn: 3600}); err != nil {
		t.Fatal(err)
	}
	before := store.value
	_, err := m.ManagedCredits(context.Background(), "user1")
	var apiErr *apiError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusServiceUnavailable || apiErr.Code != "UNAVAILABLE" || store.value != before {
		t.Fatalf("service error: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.ManagedCredits(ctx, "user1"); !errors.Is(err, errNetwork) || store.value != before {
		t.Fatalf("network error: %v", err)
	}
}

func TestManagedCreditsRefresh(t *testing.T) {
	for _, mode := range []string{"unauthorized", "expiring", "refresh rejected", "retry rejected"} {
		t.Run(mode, func(t *testing.T) {
			var calls []string
			m, store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				calls = append(calls, r.Method+" "+r.URL.Path)
				switch r.URL.Path {
				case "/api/v1/auth/refresh":
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !reflect.DeepEqual(body, map[string]string{"refresh_token": "old-refresh"}) {
						t.Errorf("unexpected refresh body: %v %v", body, err)
					}
					if mode == "refresh rejected" {
						w.WriteHeader(http.StatusUnauthorized)
						if _, err := w.Write([]byte(`{"error":{"code":"AUTH_INVALID_TOKEN"}}`)); err != nil {
							t.Error(err)
						}
						return
					}
					reply(w, map[string]any{"access_token": "new-access", "refresh_token": "new-refresh", "access_token_expires_in": 3600})
				case "/api/v1/auth/me":
					auth := r.Header.Get("Authorization")
					if auth != "Bearer old-access" && auth != "Bearer new-access" {
						t.Error("incorrect profile authorization")
					}
					reply(w, map[string]string{"user_id": "user1"})
				case "/api/v1/products/managed/credits":
					auth := r.Header.Get("Authorization")
					if auth == "Bearer old-access" || mode == "retry rejected" {
						w.WriteHeader(http.StatusUnauthorized)
						if _, err := w.Write([]byte(`{"error":{"code":"AUTH_INVALID_TOKEN"}}`)); err != nil {
							t.Error(err)
						}
						return
					}
					if auth != "Bearer new-access" {
						t.Error("incorrect refreshed authorization")
					}
					reply(w, map[string]any{"enabled": true, "summary": map[string]int64{"available_micro": 12, "micro_per_credit": 1000000}})
				default:
					t.Error("unexpected request")
					w.WriteHeader(http.StatusNotFound)
				}
			})
			expiresIn := int64(3600)
			if mode == "expiring" {
				expiresIn = 10
			}
			if err := m.persist(session{Access: "old-access", Refresh: "old-refresh", ExpiresIn: expiresIn}); err != nil {
				t.Fatal(err)
			}
			got, err := m.ManagedCredits(context.Background(), "user1")
			creditCall := "GET /api/v1/products/managed/credits"
			profileCall := "GET /api/v1/auth/me"
			refreshCall := "POST /api/v1/auth/refresh"
			wantCalls := []string{profileCall, creditCall, refreshCall, profileCall, creditCall}
			if mode == "expiring" {
				wantCalls = []string{refreshCall, profileCall, creditCall}
			}
			if mode == "refresh rejected" {
				wantCalls = []string{profileCall, creditCall, refreshCall}
			}
			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls=%v want=%v", calls, wantCalls)
			}
			if mode == "refresh rejected" || mode == "retry rejected" {
				var apiErr *apiError
				if !errors.As(err, &apiErr) || apiErr.Status != http.StatusUnauthorized || got != (ManagedCredits{}) {
					t.Fatalf("failure: %+v %v", got, err)
				}
				if mode == "refresh rejected" && store.value != "" {
					t.Fatal("rejected refresh retained session")
				}
			} else {
				want := ManagedCredits{Enabled: true, AvailableMicro: creditInt(12), MicroPerCredit: creditInt(1000000)}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("credits=%+v error=%v", got, err)
				}
			}
			if mode != "refresh rejected" {
				var stored session
				if err := json.Unmarshal([]byte(store.value), &stored); err != nil || stored.Access != "new-access" || stored.Refresh != "new-refresh" {
					t.Fatalf("session rotation: %v", err)
				}
			}
			encoded, marshalErr := json.Marshal(got)
			if marshalErr != nil || strings.Contains(string(encoded), "access") || strings.Contains(string(encoded), "refresh") {
				t.Fatalf("unexpected serialized credits: %s %v", encoded, marshalErr)
			}
		})
	}
}
