package account

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestMembershipSerializesConcurrentLogin(t *testing.T) {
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
		case "/api/v1/auth/desktop/ticket-exchange":
			reply(w, map[string]any{"access_token": "user2-token", "refresh_token": "refresh2", "access_token_expires_in": 3600})
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	if err := m.persist(session{Access: "user1-token", Refresh: "refresh1", ExpiresIn: 3600}); err != nil {
		t.Fatal(err)
	}
	m.flow = &flow{ID: "flow", ticket: "ticket", Deadline: time.Now().Add(time.Minute)}
	membershipDone := make(chan error, 1)
	go func() {
		_, err := m.Membership(context.Background(), "user1")
		membershipDone <- err
	}()
	<-entered
	if m.mu.TryLock() {
		m.mu.Unlock()
		close(release)
		t.Fatal("manager lock not held during membership request")
	}
	loginDone := make(chan error, 1)
	go func() {
		loggedIn, err := m.Poll(context.Background())
		if err == nil && !loggedIn {
			err = errors.New("login did not complete")
		}
		loginDone <- err
	}()
	close(release)
	if err := <-membershipDone; err != nil {
		t.Fatal(err)
	}
	if err := <-loginDone; err != nil {
		t.Fatal(err)
	}
	got, err := m.Membership(context.Background(), "user1")
	if err == nil || err.Error() != "ACCOUNT_USER_MISMATCH" || !reflect.DeepEqual(got, Membership{}) {
		t.Fatalf("after login: membership=%+v err=%v", got, err)
	}
}

func TestMembershipCancellationDuringEntitlements(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	m, _ := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/me":
			reply(w, map[string]string{"user_id": "user1"})
		case "/api/v1/me/entitlements":
			close(entered)
			<-release
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	defer close(release)
	if err := m.persist(session{Access: "access", Refresh: "refresh", ExpiresIn: 3600}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		got, err := m.Membership(ctx, "user1")
		if !reflect.DeepEqual(got, Membership{}) {
			done <- errors.New("canceled request returned membership")
			return
		}
		done <- err
	}()
	<-entered
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, errNetwork) {
			t.Fatalf("canceled request: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("canceled membership request did not return")
	}
}
