package services

import (
	"errors"
	"math"
)

// DeliveryQuoteRequest is the input from the dash_ride "Send a Package"
// flow when the sender wants a price quote before committing.
type DeliveryQuoteRequest struct {
	PickupLatitude    float64 `json:"pickupLatitude"`
	PickupLongitude   float64 `json:"pickupLongitude"`
	DropoffLatitude   float64 `json:"dropoffLatitude"`
	DropoffLongitude  float64 `json:"dropoffLongitude"`
	WeightKg          float64 `json:"weightKg"`
	Size              string  `json:"size"`               // SMALL | MEDIUM | LARGE | EXTRA_LARGE
	Category          string  `json:"category"`           // DOCUMENT | FOOD | ELECTRONICS | CLOTHING | FRAGILE | OTHER
	RequiresSignature bool    `json:"requiresSignature"`
	IsFragile         bool    `json:"isFragile"`
	DeclaredValue     float64 `json:"declaredValue"`
	Currency          string  `json:"currency"`
}

// DeliveryQuote is what the dash_ride client receives.
type DeliveryQuote struct {
	BaseFee               float64 `json:"baseFee"`
	DistanceFee           float64 `json:"distanceFee"`
	WeightFee             float64 `json:"weightFee"`
	FragileFee            float64 `json:"fragileFee"`
	SignatureFee          float64 `json:"signatureFee"`
	Surge                 float64 `json:"surge"`
	TotalDeliveryCost     float64 `json:"totalDeliveryCost"`
	Currency              string  `json:"currency"`
	EstimatedDistanceKm   float64 `json:"estimatedDistanceKm"`
	EstimatedDurationMin  int     `json:"estimatedDurationMinutes"`
}

// DeliveryCostCalculator computes the package-delivery cost for a sender.
//
// Pricing model (kept simple & deterministic — replace with a tariff table
// or ML-based surge later):
//
//   base_fee              = 5.00 (currency-neutral; convert at quote time)
//   distance_fee          = 1.50/km
//   weight_fee            = max(0, weightKg - 1) * 0.75  (first 1 kg free)
//   fragile_fee           = 4.00 if IsFragile
//   signature_fee         = 2.00 if RequiresSignature
//   size_multiplier       = 1.0 / 1.0 / 1.25 / 1.5  (SMALL/MEDIUM/LARGE/EXTRA_LARGE)
//   surge                 = 1.0 (placeholder for future demand pricing)
//
// total = (base + distance + weight + fragile + signature) * size_multiplier * surge
type DeliveryCostCalculator struct{}

func NewDeliveryCostCalculator() *DeliveryCostCalculator { return &DeliveryCostCalculator{} }

// Quote produces a price quote for the sender. Errors only when inputs
// are obviously invalid (negative weight, zero distance).
func (DeliveryCostCalculator) Quote(req DeliveryQuoteRequest) (*DeliveryQuote, error) {
	if req.WeightKg <= 0 {
		return nil, errors.New("weightKg must be > 0")
	}
	distanceKm := haversineKm(req.PickupLatitude, req.PickupLongitude,
		req.DropoffLatitude, req.DropoffLongitude)
	if distanceKm <= 0 {
		return nil, errors.New("pickup and dropoff must be different points")
	}

	const (
		baseFee        = 5.00
		perKm          = 1.50
		perExtraKg     = 0.75
		fragileFee     = 4.00
		signatureFee   = 2.00
	)
	const avgSpeedKmh = 30.0 // urban average for ETA estimation

	base := baseFee
	distanceFee := round2(distanceKm * perKm)
	weightFee := round2(math.Max(0, req.WeightKg-1.0) * perExtraKg)
	var fragile, signature float64
	if req.IsFragile {
		fragile = fragileFee
	}
	if req.RequiresSignature {
		signature = signatureFee
	}

	sizeMul := sizeMultiplier(req.Size)

	subtotal := (base + distanceFee + weightFee + fragile + signature) * sizeMul
	surge := 1.0
	total := round2(subtotal * surge)

	currency := req.Currency
	if currency == "" {
		currency = "TZS"
	}

	durationMin := int(math.Round((distanceKm / avgSpeedKmh) * 60.0))

	return &DeliveryQuote{
		BaseFee:              round2(base * sizeMul),
		DistanceFee:          round2(distanceFee * sizeMul),
		WeightFee:            round2(weightFee * sizeMul),
		FragileFee:           round2(fragile * sizeMul),
		SignatureFee:         round2(signature * sizeMul),
		Surge:                surge,
		TotalDeliveryCost:    total,
		Currency:             currency,
		EstimatedDistanceKm:  round2(distanceKm),
		EstimatedDurationMin: durationMin,
	}, nil
}

func sizeMultiplier(size string) float64 {
	switch size {
	case "SMALL":
		return 1.0
	case "MEDIUM", "":
		return 1.0
	case "LARGE":
		return 1.25
	case "EXTRA_LARGE":
		return 1.5
	default:
		return 1.0
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// haversineKm returns the great-circle distance between two lat/lng points
// in kilometres.
func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0 // Earth radius in km
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := rad(lat2 - lat1)
	dLon := rad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(lat1))*math.Cos(rad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return r * c
}