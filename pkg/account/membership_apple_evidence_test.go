package account

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestMembershipPreservesAppleHistoryWhenPlanAndPeriodChange(t *testing.T) {
	history := strings.Replace(membershipHistoryFixture, `"plan_key":"pro"`, `"plan_key":"plus"`, 1)
	history = strings.Replace(history, `"current_period_end":"2026-12-31T10:00:00+08:00"`, `"current_period_end":"2027-02-01T00:00:00Z"`, 1)
	m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/me":
			reply(w, map[string]string{"user_id": "user1"})
		case "/api/v1/me/entitlements":
			if _, err := fmt.Fprint(w, `{"data":`+membershipFixture+`}`); err != nil {
				t.Error(err)
			}
		case "/api/v1/me/memberships":
			if _, err := fmt.Fprint(w, `{"data":`+history+`}`); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	if err := m.persist(session{Access: "fixture", Refresh: "refresh", ExpiresIn: 3600}); err != nil {
		t.Fatal(err)
	}
	got, err := m.Membership(context.Background(), "user1")
	if err != nil {
		t.Fatal(err)
	}
	want := MembershipHistory{ID: "sub-1", PlanKey: "plus", Status: "active", CurrentPeriodEnd: "2027-02-01T00:00:00Z", Source: "apple_app_store"}
	if len(got.History) != 1 || got.History[0] != want || got.Subscriptions[0].PlanKey != "pro" || got.Subscriptions[0].CurrentPeriodEnd != "2026-12-31T10:00:00+08:00" {
		t.Fatalf("history=%+v subscriptions=%+v", got.History, got.Subscriptions)
	}
}
