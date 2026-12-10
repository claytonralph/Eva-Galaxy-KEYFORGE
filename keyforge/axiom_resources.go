package keyforge

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// AxiomResourceSchema is a strict, additive research envelope around v2.
// Resource declarations are hypothetical, never evidence of a security proof.
const AxiomResourceSchema = "keyforge-axiom-resource-model-v3"
const maxBudget = 1_000_000_000_000
const maxAdviceQubits = 1_000_000

type ResourceHypotheses struct {
	ExtractionReference   string `json:"extraction_reference"`
	IntegrityReference    string `json:"integrity_reference"`
	SideInformationQubits int    `json:"side_information_qubits"`
	OrdinaryAdviceQubits  int    `json:"ordinary_advice_qubits"`
	DoubleRunAdviceQubits int    `json:"double_run_advice_qubits"`
	OrdinaryQueries       int64  `json:"ordinary_nonchallenge_queries"`
	DoubleRunQueries      int64  `json:"double_run_query_budget"`
	OrdinaryGateBudget    int64  `json:"ordinary_gate_budget"`
	DoubleRunGateBudget   int64  `json:"double_run_gate_budget"`
	IntegrityQueryBudget  int64  `json:"integrity_query_budget"`
	IntegrityGateBudget   int64  `json:"integrity_gate_budget"`
	IntegrityAdviceQubits int    `json:"integrity_advice_qubits"`
	AdviceClass           string `json:"advice_class"`
	Conjugation           string `json:"conjugation"`
	OracleCoins           string `json:"oracle_coins"`
	IdealBoundKind        string `json:"ideal_bound_kind"`
	ResourceStatus        string `json:"resource_status"`
}

type ResourceInput struct {
	Schema    string             `json:"schema"`
	Model     ExactInput         `json:"model"`
	Resources ResourceHypotheses `json:"resources"`
}
type ResourceReport struct {
	Schema                    string             `json:"schema"`
	Assessment                ExactReport        `json:"assessment"`
	Resources                 ResourceHypotheses `json:"resources"`
	MinimumPurificationQubits int                `json:"minimum_purification_qubits"`
	MinimumDoubleRunQueries   int64              `json:"minimum_double_run_queries"`
	ResourceChecks            string             `json:"resource_checks"`
	SecretEntropyCredit       int                `json:"secret_entropy_credit_bits"`
	GenerationAuthorised      bool               `json:"generation_authorised"`
}

func CalculateResourceModel(i ResourceInput) (ResourceReport, error) {
	var out ResourceReport
	r := i.Resources
	bad := errors.New("invalid or insufficient hypothetical resource model")
	if i.Schema != AxiomResourceSchema || r.ExtractionReference != i.Model.ExtractionReference || r.IntegrityReference != i.Model.IntegrityReference || r.AdviceClass != "key-independent-nonuniform-quantum" || r.Conjugation != "available-hypothetical" || r.OracleCoins != "stateless-fresh-independent-hypothetical" || r.IdealBoundKind != "upper-bounds" || r.ResourceStatus != "hypothetical-unverified" {
		return out, bad
	}
	for _, q := range []int{r.SideInformationQubits, r.OrdinaryAdviceQubits, r.DoubleRunAdviceQubits, r.IntegrityAdviceQubits} {
		if q < 0 || q > maxAdviceQubits {
			return out, bad
		}
	}
	for _, q := range []int64{r.OrdinaryQueries, r.DoubleRunQueries, r.OrdinaryGateBudget, r.DoubleRunGateBudget, r.IntegrityQueryBudget, r.IntegrityGateBudget} {
		if q < 0 || q > maxBudget {
			return out, bad
		}
	}
	// Necessary resource minima only. The 2q+1 count is the manuscript's
	// nonchallenge-query accounting; gate overhead and advice preparation are not proved.
	qmin := 2*r.OrdinaryQueries + 1
	amin := 2 * r.SideInformationQubits
	if r.OrdinaryAdviceQubits < r.SideInformationQubits || r.DoubleRunAdviceQubits < amin || r.DoubleRunQueries < qmin || r.OrdinaryGateBudget == 0 || r.DoubleRunGateBudget < 2*r.OrdinaryGateBudget || r.IntegrityGateBudget == 0 {
		return out, bad
	}
	a, e := CalculateExact(i.Model)
	if e != nil {
		return out, e
	}
	return ResourceReport{Schema: AxiomResourceSchema, Assessment: a, Resources: r, MinimumPurificationQubits: amin, MinimumDoubleRunQueries: qmin, ResourceChecks: "necessary budget minima only; no sufficient gate overhead, advice preparation, ideal-game proof or entropy qualification established"}, nil
}

// exactObject checks case-sensitive keys, duplicates, omissions and trailing data.
// Child objects are independently validated by their dedicated parsers.
func exactObject(raw []byte, keys []string) (map[string]json.RawMessage, error) {
	bad := errors.New("invalid resource model JSON")
	d := json.NewDecoder(bytes.NewReader(raw))
	t, e := d.Token()
	if e != nil || t != json.Delim('{') {
		return nil, bad
	}
	allowed := map[string]bool{}
	for _, k := range keys {
		allowed[k] = true
	}
	out := map[string]json.RawMessage{}
	for d.More() {
		t, e = d.Token()
		k, ok := t.(string)
		if e != nil || !ok || !allowed[k] || out[k] != nil {
			return nil, bad
		}
		var value json.RawMessage
		if e = d.Decode(&value); e != nil || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return nil, bad
		}
		out[k] = value
	}
	t, e = d.Token()
	if e != nil || t != json.Delim('}') || len(out) != len(keys) {
		return nil, bad
	}
	if _, e = d.Token(); e != io.EOF {
		return nil, bad
	}
	return out, nil
}
func ParseResourceInput(raw []byte) (ResourceInput, error) {
	var i ResourceInput
	if len(raw) == 0 || len(raw) > 16384 {
		return i, errors.New("invalid resource model size")
	}
	m, e := exactObject(raw, []string{"schema", "model", "resources"})
	if e != nil {
		return i, e
	}
	if e = json.Unmarshal(m["schema"], &i.Schema); e != nil {
		return i, e
	}
	i.Model, e = ParseExactInput(m["model"])
	if e != nil {
		return i, e
	}
	_, e = exactObject(m["resources"], []string{"extraction_reference", "integrity_reference", "side_information_qubits", "ordinary_advice_qubits", "double_run_advice_qubits", "ordinary_nonchallenge_queries", "double_run_query_budget", "ordinary_gate_budget", "double_run_gate_budget", "integrity_query_budget", "integrity_gate_budget", "integrity_advice_qubits", "advice_class", "conjugation", "oracle_coins", "ideal_bound_kind", "resource_status"})
	if e != nil {
		return i, e
	}
	e = json.Unmarshal(m["resources"], &i.Resources)
	return i, e
}
