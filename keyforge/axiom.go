package keyforge

import "errors"

// All values are illustrative model inputs, not measurements. Log2 probabilities avoid underflow.
type Assumptions struct{ JointEntropy, IndependentUniformSeeds, IdealGame, BadEventJustified, MinEntropy, IntegrityModel bool }
type BoundInput struct {
	K                                                   int
	H2, LogEpsilon, LogBadEvent, Delta2, DeltaMin, HMin float64
	Assumptions                                         Assumptions
}
type Bounds struct {
	Label                string     `json:"label"`
	Input                BoundInput `json:"input"`
	Surplus              float64    `json:"surplus_bits"`
	CollisionLog2        float64    `json:"collision_defect_log2_upper"`
	ConfidentialityLog2  float64    `json:"confidentiality_log2_upper"`
	IntegrityLooseLog2   float64    `json:"integrity_loose_log2_upper"`
	IntegrityCentredLog2 float64    `json:"integrity_centred_log2_upper"`
	IntegrityMinLog2     float64    `json:"integrity_min_log2_upper"`
	LeftoverLog2         float64    `json:"leftover_distance_log2_upper"`
}

// Calculate is retired: a single epsilon cannot distinguish the three games.
// Deprecated: use CalculateExact with the v2 schema. No bounds are returned.
func Calculate(i BoundInput) (Bounds, error) {
	return Bounds{}, errors.New("legacy AXIOM v1 disabled; use assess with keyforge-axiom-model-v2")
}
