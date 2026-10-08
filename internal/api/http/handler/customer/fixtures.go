package customer

import (
	"fmt"
	"time"
)

// Seeded Constants
const (
	ShopName       = "Roleplay.Ari"
	ShopLogoURL    = "https://roleplay-ari.example.com/logo.png"
	ShopLocale     = "th"
	DepositRequired = false
	RateSatang     = 35000 // 350 THB/hour

	CustomerOneName  = "สมชาย ใจดี"
	CustomerOnePhone = "000-000-0000" // Visibly not live

	CustomerTwoName  = "สมหญิง รักเรียน"
	CustomerTwoPhone = "000-000-0001" // Visibly not live

	SeededDate = "2026-11-01"
)

// CustomerProfile represents invented customer data
type CustomerProfile struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// SeededCustomers holds the fake customers
var SeededCustomers = []CustomerProfile{
	{Name: CustomerOneName, Phone: CustomerOnePhone},
	{Name: CustomerTwoName, Phone: CustomerTwoPhone},
}

// ShopResponse represents GET /api/v1/shop exact contract
type ShopResponse struct {
	Name            string `json:"name"`
	LogoURL         string `json:"logo_url"`
	Locale          string `json:"locale"`
	DepositRequired bool   `json:"deposit_required"`
	RateSatang      int    `json:"rate_satang"`
}

// OperatingDay represents operating day boundaries
type OperatingDay struct {
	Date     string `json:"date"`
	OpensAt  string `json:"opens_at"`
	ClosesAt string `json:"closes_at"`
}

// HourSlot represents one hourly slot
type HourSlot struct {
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
}

// AvailabilityResponse represents GET /api/v1/availability exact contract
type AvailabilityResponse struct {
	OperatingDay OperatingDay `json:"operating_day"`
	Hours        []HourSlot   `json:"hours"`
}

// CreateReservationRequest represents POST /api/v1/reservations payload
type CreateReservationRequest struct {
	StartsAt      string `json:"starts_at"`
	EndsAt        string `json:"ends_at"`
	TermsAgreed   bool   `json:"terms_agreed"`
	PrivacyAgreed bool   `json:"privacy_agreed"`
}

// CreateReservationResponse represents POST /api/v1/reservations exact contract
type CreateReservationResponse struct {
	ID          string `json:"id"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	RateSatang  int    `json:"rate_satang"`
	TotalSatang int    `json:"total_satang"`
}

// BookingItem represents one customer booking fixture
type BookingItem struct {
	ID          string `json:"id"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	RateSatang  int    `json:"rate_satang"`
	TotalSatang int    `json:"total_satang"`
	Status      string `json:"status"` // Exactly one of: upcoming, finished, cancelled
}

// ListReservationsResponse represents GET /api/v1/reservations exact contract
type ListReservationsResponse struct {
	Bookings []BookingItem `json:"bookings"`
}

// BookingResponse represents GET/POST /api/v1/reservations/{id}
type BookingResponse = BookingItem

// GetSeededBookings returns fixture bookings with all 3 customer statuses
func GetSeededBookings() []BookingItem {
	return []BookingItem{
		{
			ID:          "res_pilot_01",
			StartsAt:    "2026-11-01T18:00:00+07:00",
			EndsAt:      "2026-11-01T19:00:00+07:00",
			RateSatang:  RateSatang,
			TotalSatang: RateSatang * 1, // 35000
			Status:      "upcoming",
		},
		{
			ID:          "res_pilot_02",
			StartsAt:    "2026-10-31T18:00:00+07:00",
			EndsAt:      "2026-10-31T20:00:00+07:00",
			RateSatang:  RateSatang,
			TotalSatang: RateSatang * 2, // 70000
			Status:      "finished",
		},
		{
			ID:          "res_pilot_03",
			StartsAt:    "2026-10-30T19:00:00+07:00",
			EndsAt:      "2026-10-30T20:00:00+07:00",
			RateSatang:  RateSatang,
			TotalSatang: RateSatang * 1, // 35000
			Status:      "cancelled",
		},
	}
}

// ComputeOperatingDay builds operating day boundaries (18:00 to 00:00 next day)
func ComputeOperatingDay(dateStr string) (OperatingDay, []HourSlot, error) {
	bkkLocation, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		bkkLocation = time.FixedZone("Asia/Bangkok", 7*3600)
	}

	date, err := time.ParseInLocation("2006-01-02", dateStr, bkkLocation)
	if err != nil {
		return OperatingDay{}, nil, fmt.Errorf("invalid date format: %w", err)
	}

	opensAt := time.Date(date.Year(), date.Month(), date.Day(), 18, 0, 0, 0, bkkLocation)
	nextDay := date.AddDate(0, 0, 1)
	closesAt := time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), 0, 0, 0, 0, bkkLocation)

	opDay := OperatingDay{
		Date:     dateStr,
		OpensAt:  opensAt.Format(time.RFC3339),
		ClosesAt: closesAt.Format(time.RFC3339),
	}

	// 6 one-hour entries if seeded date
	var hours []HourSlot
	if dateStr == SeededDate {
		for i := 0; i < 6; i++ {
			slotStart := opensAt.Add(time.Duration(i) * time.Hour)
			slotEnd := opensAt.Add(time.Duration(i+1) * time.Hour)
			hours = append(hours, HourSlot{
				StartsAt: slotStart.Format(time.RFC3339),
				EndsAt:   slotEnd.Format(time.RFC3339),
			})
		}
	} else {
		// Non-seeded date returns empty hours slice (never 404)
		hours = []HourSlot{}
	}

	return opDay, hours, nil
}
