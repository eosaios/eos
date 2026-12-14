package account

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// ManagedCredits exposes exact decimal strings in JSON. Disabled accounts omit
// both amounts because the service does not guarantee a summary for them.
type ManagedCredits struct {
	Enabled        bool   `json:"enabled"`
	AvailableMicro *int64 `json:"availableMicro,omitempty,string"`
	MicroPerCredit *int64 `json:"microPerCredit,omitempty,string"`
}

// ManagedCredits returns balances only for the expected authenticated user.
func (m *Manager) ManagedCredits(ctx context.Context, expectedUserID string) (ManagedCredits, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if expectedUserID == "" {
		return ManagedCredits{}, errors.New("ACCOUNT_USER_ID_REQUIRED")
	}
	current, err := m.agentSession()
	if err != nil {
		return ManagedCredits{}, err
	}
	if current == nil {
		return ManagedCredits{}, errors.New("ACCOUNT_SIGN_IN_REQUIRED")
	}
	if time.Now().Add(30 * time.Second).After(current.ExpiresAt) {
		if err := m.refresh(ctx, current); err != nil {
			return ManagedCredits{}, err
		}
	}

	if err := m.verifyCreditsUser(ctx, current, expectedUserID); err != nil {
		return ManagedCredits{}, err
	}

	var response struct {
		Enabled *bool `json:"enabled"`
		Summary *struct {
			AvailableMicro *int64 `json:"available_micro"`
			MicroPerCredit *int64 `json:"micro_per_credit"`
		} `json:"summary"`
	}
	const path = "/api/v1/products/managed/credits"
	err = m.client.call(ctx, http.MethodGet, path, nil, current.Access, &response)
	var rejected *apiError
	if errors.As(err, &rejected) && rejected.Status == http.StatusUnauthorized {
		if err := m.refresh(ctx, current); err != nil {
			return ManagedCredits{}, err
		}
		// The rotated token must also be verified before requesting its balance.
		if err := m.verifyCreditsUser(ctx, current, expectedUserID); err != nil {
			return ManagedCredits{}, err
		}
		err = m.client.call(ctx, http.MethodGet, path, nil, current.Access, &response)
	}
	if err != nil {
		return ManagedCredits{}, err
	}
	if response.Enabled == nil {
		return ManagedCredits{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
	}
	if !*response.Enabled {
		return ManagedCredits{Enabled: false}, nil
	}
	if response.Summary == nil || response.Summary.AvailableMicro == nil || response.Summary.MicroPerCredit == nil || *response.Summary.AvailableMicro < 0 || *response.Summary.MicroPerCredit <= 0 {
		return ManagedCredits{}, errors.New("ACCOUNT_PROTOCOL_ERROR")
	}
	return ManagedCredits{
		Enabled:        true,
		AvailableMicro: response.Summary.AvailableMicro,
		MicroPerCredit: response.Summary.MicroPerCredit,
	}, nil
}

// The caller holds m.mu across identity verification, refresh and credit reads.
func (m *Manager) verifyCreditsUser(ctx context.Context, current *session, expectedUserID string) error {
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
