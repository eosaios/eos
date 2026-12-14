package account

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestManagedCreditsJSON(t *testing.T) {
	tests := []struct {
		credits ManagedCredits
		want    string
	}{
		{ManagedCredits{Enabled: true, AvailableMicro: creditInt(9007199254740993), MicroPerCredit: creditInt(1000000)}, `{"enabled":true,"availableMicro":"9007199254740993","microPerCredit":"1000000"}`},
		{ManagedCredits{Enabled: true, AvailableMicro: creditInt(0), MicroPerCredit: creditInt(1)}, `{"enabled":true,"availableMicro":"0","microPerCredit":"1"}`},
		{ManagedCredits{Enabled: false}, `{"enabled":false}`},
	}
	for _, tt := range tests {
		encoded, err := json.Marshal(tt.credits)
		if err != nil || string(encoded) != tt.want {
			t.Fatalf("encoded=%s err=%v want=%s", encoded, err, tt.want)
		}
	}
}

func TestManagedCreditsChecksIdentity(t *testing.T) {
	for _, tc := range []struct {
		name      string
		expected  string
		profileID string
		wantError string
		wantCalls []string
	}{
		{"empty expected user", "", "user1", "ACCOUNT_USER_ID_REQUIRED", nil},
		{"different user", "user1", "user2", "ACCOUNT_USER_MISMATCH", []string{"/api/v1/auth/me"}},
		{"missing profile identity", "user1", "", "ACCOUNT_PROFILE_INVALID", []string{"/api/v1/auth/me"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				calls = append(calls, r.URL.Path)
				if r.URL.Path != "/api/v1/auth/me" {
					t.Errorf("unexpected request: %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				reply(w, map[string]string{"user_id": tc.profileID})
			})
			if err := m.persist(session{Access: "access", Refresh: "refresh", ExpiresIn: 3600}); err != nil {
				t.Fatal(err)
			}
			got, err := m.ManagedCredits(context.Background(), tc.expected)
			if got != (ManagedCredits{}) || err == nil || err.Error() != tc.wantError || !reflect.DeepEqual(calls, tc.wantCalls) {
				t.Fatalf("credits=%+v err=%v calls=%v", got, err, calls)
			}
		})
	}
}

func TestManagedCreditsRechecksRefreshedToken(t *testing.T) {
	for _, mode := range []string{"profile unauthorized", "credit unauthorized changed user"} {
		t.Run(mode, func(t *testing.T) {
			var calls []string
			m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				auth := r.Header.Get("Authorization")
				calls = append(calls, r.URL.Path+" "+auth)
				switch r.URL.Path {
				case "/api/v1/auth/me":
					if mode == "profile unauthorized" && auth == "Bearer old" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					id := "user1"
					if mode == "credit unauthorized changed user" && auth == "Bearer new" {
						id = "user2"
					}
					reply(w, map[string]string{"user_id": id})
				case "/api/v1/auth/refresh":
					reply(w, map[string]any{"access_token": "new", "refresh_token": "new-refresh", "access_token_expires_in": 3600})
				case "/api/v1/products/managed/credits":
					if auth == "Bearer old" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					reply(w, map[string]any{"enabled": true, "summary": map[string]int64{"available_micro": 1, "micro_per_credit": 1000000}})
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			if err := m.persist(session{Access: "old", Refresh: "old-refresh", ExpiresIn: 3600}); err != nil {
				t.Fatal(err)
			}
			got, err := m.ManagedCredits(context.Background(), "user1")
			wantCalls := []string{"/api/v1/auth/me Bearer old", "/api/v1/auth/refresh ", "/api/v1/auth/me Bearer new"}
			if mode == "profile unauthorized" {
				wantCalls = append(wantCalls, "/api/v1/products/managed/credits Bearer new")
				want := ManagedCredits{Enabled: true, AvailableMicro: creditInt(1), MicroPerCredit: creditInt(1000000)}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("credits=%+v err=%v", got, err)
				}
			} else {
				wantCalls = []string{"/api/v1/auth/me Bearer old", "/api/v1/products/managed/credits Bearer old", "/api/v1/auth/refresh ", "/api/v1/auth/me Bearer new"}
				if err == nil || err.Error() != "ACCOUNT_USER_MISMATCH" || got != (ManagedCredits{}) {
					t.Fatalf("credits=%+v err=%v", got, err)
				}
			}
			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls=%v want=%v", calls, wantCalls)
			}
		})
	}
}

func TestManagedCreditsSerializesLogoutAndAccountSwitch(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/me":
			id := "user1"
			if r.Header.Get("Authorization") == "Bearer user2-token" {
				id = "user2"
			}
			reply(w, map[string]string{"user_id": id})
		case "/api/v1/products/managed/credits":
			close(entered)
			<-release
			reply(w, map[string]any{"enabled": true, "summary": map[string]int64{"available_micro": 1, "micro_per_credit": 1}})
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	if err := m.persist(session{Access: "user1-token", Refresh: "refresh1", ExpiresIn: 3600}); err != nil {
		t.Fatal(err)
	}
	creditsDone := make(chan error, 1)
	go func() {
		_, err := m.ManagedCredits(context.Background(), "user1")
		creditsDone <- err
	}()
	<-entered
	if m.mu.TryLock() {
		m.mu.Unlock()
		close(release)
		t.Fatal("manager lock was not held during credits request")
	}
	logoutDone := make(chan error, 1)
	go func() { logoutDone <- m.Logout() }()
	close(release)
	if err := <-creditsDone; err != nil {
		t.Fatal(err)
	}
	if err := <-logoutDone; err != nil {
		t.Fatal(err)
	}
	if _, err := m.ManagedCredits(context.Background(), "user1"); err == nil || err.Error() != "ACCOUNT_SIGN_IN_REQUIRED" {
		t.Fatalf("after logout: %v", err)
	}
	m.mu.Lock()
	err := m.persist(session{Access: "user2-token", Refresh: "refresh2", ExpiresIn: 3600})
	m.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := m.ManagedCredits(context.Background(), "user1"); got != (ManagedCredits{}) || err == nil || err.Error() != "ACCOUNT_USER_MISMATCH" {
		t.Fatalf("after account switch: credits=%+v err=%v", got, err)
	}
}
