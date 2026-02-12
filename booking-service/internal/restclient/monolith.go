package restclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Monolith — REST-клиент к монолиту (данные по user, hotel, promo, review).
type Monolith struct {
	baseURL    string
	httpClient *http.Client
}

// NewMonolith создаёт клиент к монолиту.
func NewMonolith(baseURL string) *Monolith {
	return &Monolith{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		httpClient: &http.Client{},
	}
}

// IsUserActive GET /api/users/{id}/active
func (m *Monolith) IsUserActive(ctx context.Context, userID string) (bool, error) {
	resp, err := m.get(ctx, "/api/users/"+url.PathEscape(userID)+"/active")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	var b bool
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		return false, err
	}
	return b, nil
}

// IsUserBlacklisted GET /api/users/{id}/blacklisted
func (m *Monolith) IsUserBlacklisted(ctx context.Context, userID string) (bool, error) {
	resp, err := m.get(ctx, "/api/users/"+url.PathEscape(userID)+"/blacklisted")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	var b bool
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		return false, err
	}
	return b, nil
}

// GetUserStatus GET /api/users/{id}/status -> string или пусто
func (m *Monolith) GetUserStatus(ctx context.Context, userID string) (string, error) {
	resp, err := m.get(ctx, "/api/users/"+url.PathEscape(userID)+"/status")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", nil
	}
	body, _ := io.ReadAll(resp.Body)
	return strings.Trim(string(body), `"`), nil
}

// IsHotelOperational GET /api/hotels/{id}/operational
func (m *Monolith) IsHotelOperational(ctx context.Context, hotelID string) (bool, error) {
	resp, err := m.get(ctx, "/api/hotels/"+url.PathEscape(hotelID)+"/operational")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	var b bool
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		return false, err
	}
	return b, nil
}

// IsHotelFullyBooked GET /api/hotels/{id}/fully-booked
func (m *Monolith) IsHotelFullyBooked(ctx context.Context, hotelID string) (bool, error) {
	resp, err := m.get(ctx, "/api/hotels/"+url.PathEscape(hotelID)+"/fully-booked")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	var b bool
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		return false, err
	}
	return b, nil
}

// IsHotelTrusted GET /api/reviews/hotel/{id}/trusted
func (m *Monolith) IsHotelTrusted(ctx context.Context, hotelID string) (bool, error) {
	resp, err := m.get(ctx, "/api/reviews/hotel/"+url.PathEscape(hotelID)+"/trusted")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	var b bool
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		return false, err
	}
	return b, nil
}

// PromoValidate ответ монолита POST /api/promos/validate?code=...&userId=...
type PromoValidate struct {
	Code     string  `json:"code"`
	Discount float64 `json:"discount"`
}

// ValidatePromo POST /api/promos/validate?code=&userId= -> discount (0 если не валиден)
func (m *Monolith) ValidatePromo(ctx context.Context, code, userID string) (float64, error) {
	p, err := m.ValidatePromoFull(ctx, code, userID)
	if err != nil || p == nil {
		return 0, err
	}
	return p.Discount, nil
}

// ValidatePromoFull возвращает полный ответ промо.
func (m *Monolith) ValidatePromoFull(ctx context.Context, code, userID string) (*PromoValidate, error) {
	u := m.baseURL + "/api/promos/validate?code=" + url.QueryEscape(code) + "&userId=" + url.QueryEscape(userID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}
	var p PromoValidate
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (m *Monolith) get(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("monolith request: %w", err)
	}
	return resp, nil
}
