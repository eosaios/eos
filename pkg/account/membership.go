package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type Membership struct {
	MembershipMode string                   `json:"membership_mode"`
	Subscriptions  []MembershipSubscription `json:"subscriptions"`
	History        []MembershipHistory      `json:"history"`
	Products       []MembershipProduct      `json:"products"`
}

type MembershipHistory struct {
	ID                string `json:"id"`
	PlanKey           string `json:"plan_key"`
	Status            string `json:"status"`
	CurrentPeriodEnd  string `json:"current_period_end"`
	CancelAtPeriodEnd bool   `json:"cancel_at_period_end"`
	Source            string `json:"source"`
}

type MembershipProduct struct {
	ProductKey string              `json:"product_key"`
	Effective  MembershipEffective `json:"effective"`
}

type MembershipEffective struct {
	Authoritative bool               `json:"authoritative"`
	Sources       []MembershipSource `json:"sources"`
	RefreshAt     *string            `json:"refresh_at"`
	Tier          *MembershipTier    `json:"tier"`
}

type MembershipSource struct {
	SubscriptionID string          `json:"subscription_id"`
	StartsAt       string          `json:"starts_at"`
	ExpiresAt      string          `json:"expires_at"`
	Grant          MembershipGrant `json:"grant"`
}

type MembershipGrant struct {
	Tier *MembershipTier `json:"tier"`
}

type MembershipTier struct {
	Key string `json:"key"`
}

type MembershipSubscription struct {
	ID                string `json:"id"`
	ProductKey        string `json:"product_key"`
	PlanKey           string `json:"plan_key"`
	Status            string `json:"status"`
	CurrentPeriodEnd  string `json:"current_period_end"`
	CancelAtPeriodEnd bool   `json:"cancel_at_period_end"`
}

type membershipResponse struct {
	MembershipMode *string              `json:"membership_mode"`
	Subscriptions  *[]membershipItem    `json:"subscriptions"`
	Products       *[]membershipProduct `json:"products"`
}

type membershipProduct struct {
	ProductKey *string              `json:"product_key"`
	Effective  *membershipEffective `json:"effective"`
}

type membershipEffective struct {
	Authoritative *bool               `json:"authoritative"`
	Sources       *[]membershipSource `json:"sources"`
	RefreshAt     *string             `json:"refresh_at"`
	Tier          json.RawMessage     `json:"tier"`
}

type membershipSource struct {
	SubscriptionID *string          `json:"subscription_id"`
	StartsAt       *string          `json:"starts_at"`
	ExpiresAt      *string          `json:"expires_at"`
	Grant          *membershipGrant `json:"grant"`
}

type membershipGrant struct {
	Tier json.RawMessage `json:"tier"`
}

type membershipTier struct {
	Key *string `json:"key"`
}

type membershipHistoryItem struct {
	ID                *string `json:"id"`
	PlanKey           *string `json:"plan_key"`
	Status            *string `json:"status"`
	CurrentPeriodEnd  *string `json:"current_period_end"`
	CancelAtPeriodEnd *bool   `json:"cancel_at_period_end"`
	Source            *string `json:"source"`
}

type membershipItem struct {
	ID                *string `json:"id"`
	ProductKey        *string `json:"product_key"`
	PlanKey           *string `json:"plan_key"`
	Status            *string `json:"status"`
	CurrentPeriodEnd  *string `json:"current_period_end"`
	CancelAtPeriodEnd *bool   `json:"cancel_at_period_end"`
}

func (r membershipResponse) membership() (Membership, error) {
	if r.MembershipMode == nil || *r.MembershipMode == "" || r.Subscriptions == nil || r.Products == nil {
		return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
	}
	result := Membership{MembershipMode: *r.MembershipMode, Subscriptions: make([]MembershipSubscription, 0, len(*r.Subscriptions))}
	for _, item := range *r.Subscriptions {
		if item.ID == nil || item.ProductKey == nil || item.PlanKey == nil || item.Status == nil || item.CurrentPeriodEnd == nil || item.CancelAtPeriodEnd == nil {
			return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
		}
		result.Subscriptions = append(result.Subscriptions, MembershipSubscription{
			ID: *item.ID, ProductKey: *item.ProductKey, PlanKey: *item.PlanKey,
			Status: *item.Status, CurrentPeriodEnd: *item.CurrentPeriodEnd, CancelAtPeriodEnd: *item.CancelAtPeriodEnd,
		})
	}
	result.Products = make([]MembershipProduct, 0)
	for _, product := range *r.Products {
		if product.ProductKey == nil || *product.ProductKey == "" {
			return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
		}
		if *product.ProductKey != "agent" {
			continue
		}
		if product.Effective == nil || product.Effective.Authoritative == nil || product.Effective.Sources == nil {
			return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
		}
		effective := MembershipEffective{Authoritative: *product.Effective.Authoritative, Sources: make([]MembershipSource, 0, len(*product.Effective.Sources)), RefreshAt: product.Effective.RefreshAt}
		if len(product.Effective.Tier) > 0 && string(product.Effective.Tier) != "null" {
			var tier membershipTier
			if err := json.Unmarshal(product.Effective.Tier, &tier); err != nil || tier.Key == nil || *tier.Key == "" {
				return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
			}
			effective.Tier = &MembershipTier{Key: *tier.Key}
		}
		for _, source := range *product.Effective.Sources {
			if source.SubscriptionID == nil || source.StartsAt == nil || source.ExpiresAt == nil || source.Grant == nil {
				return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
			}
			grant := MembershipGrant{}
			if len(source.Grant.Tier) == 0 {
				return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
			}
			if string(source.Grant.Tier) != "null" {
				var tier membershipTier
				if err := json.Unmarshal(source.Grant.Tier, &tier); err != nil || tier.Key == nil {
					return Membership{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
				}
				grant.Tier = &MembershipTier{Key: *tier.Key}
			}
			effective.Sources = append(effective.Sources, MembershipSource{SubscriptionID: *source.SubscriptionID, StartsAt: *source.StartsAt, ExpiresAt: *source.ExpiresAt, Grant: grant})
		}
		result.Products = append(result.Products, MembershipProduct{ProductKey: *product.ProductKey, Effective: effective})
	}
	return result, nil
}

func membershipHistory(items *[]membershipHistoryItem) ([]MembershipHistory, error) {
	if items == nil {
		return nil, errors.New("ACCOUNT_PROTOCOL_ERROR")
	}
	history := make([]MembershipHistory, 0, len(*items))
	for _, item := range *items {
		if item.ID == nil || item.PlanKey == nil || item.Status == nil || item.CurrentPeriodEnd == nil || item.CancelAtPeriodEnd == nil || item.Source == nil || *item.Source == "" {
			return nil, errors.New("ACCOUNT_PROTOCOL_ERROR")
		}
		history = append(history, MembershipHistory{ID: *item.ID, PlanKey: *item.PlanKey, Status: *item.Status, CurrentPeriodEnd: *item.CurrentPeriodEnd, CancelAtPeriodEnd: *item.CancelAtPeriodEnd, Source: *item.Source})
	}
	return history, nil
}

func (m *Manager) Membership(ctx context.Context, expectedUserID string) (Membership, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if expectedUserID == "" {
		return Membership{}, errors.New("ACCOUNT_USER_ID_REQUIRED")
	}
	current, err := m.agentSession()
	if err != nil {
		return Membership{}, err
	}
	if current == nil {
		return Membership{}, errors.New("ACCOUNT_SIGN_IN_REQUIRED")
	}
	if time.Now().Add(30 * time.Second).After(current.ExpiresAt) {
		if err := m.refresh(ctx, current); err != nil {
			return Membership{}, err
		}
	}
	if err := m.verifyMembershipUser(ctx, current, expectedUserID); err != nil {
		return Membership{}, err
	}

	var response membershipResponse
	if err := m.callMembership(ctx, current, expectedUserID, "/api/v1/me/entitlements", &response); err != nil {
		return Membership{}, err
	}
	result, err := response.membership()
	if err != nil {
		return Membership{}, err
	}
	var history *[]membershipHistoryItem
	if err := m.callMembership(ctx, current, expectedUserID, "/api/v1/me/memberships", &history); err != nil {
		return Membership{}, err
	}
	result.History, err = membershipHistory(history)
	if err != nil {
		return Membership{}, err
	}
	return result, nil
}

func (m *Manager) callMembership(ctx context.Context, current *session, expectedUserID, endpoint string, out any) error {
	err := m.client.call(ctx, http.MethodGet, endpoint, nil, current.Access, out)
	var rejected *apiError
	if errors.As(err, &rejected) && rejected.Status == http.StatusUnauthorized {
		if err := m.refresh(ctx, current); err != nil {
			return err
		}
		if err := m.verifyMembershipUser(ctx, current, expectedUserID); err != nil {
			return err
		}
		return m.client.call(ctx, http.MethodGet, endpoint, nil, current.Access, out)
	}
	return err
}

func (m *Manager) verifyMembershipUser(ctx context.Context, current *session, expectedUserID string) error {
	profile, err := m.profile(ctx, current.Access)
	var rejected *apiError
	if errors.As(err, &rejected) && rejected.Status == http.StatusUnauthorized {
		if err := m.refresh(ctx, current); err != nil {
			return err
		}
		profile, err = m.profile(ctx, current.Access)
	}
	if err != nil {
		return err
	}
	if profile.UserID != expectedUserID {
		return errors.New("ACCOUNT_USER_MISMATCH")
	}
	return nil
}
