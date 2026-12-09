package uiparity

import "sort"

// CompetitorElement is one row of the competitor UI catalog (see
// docs/UI_PARITY_CATALOG.md): an element a competing product shows on a surface,
// with the meaning/purpose, appearance, and function we must match in parity
// mode. It is the ground truth the parity guarantee is audited against.
type CompetitorElement struct {
	// Competitor is the product name (e.g. "OpenAI Platform").
	Competitor string
	// Element is the element name (e.g. "usage dashboard").
	Element string
	// Surface is where it appears on that competitor's product.
	Surface Surface
	// Purpose is the element's meaning and why it exists.
	Purpose string
	// Appearance is how it looks by default.
	Appearance string
	// Function is what it does.
	Function string
	// Required marks elements that parity MUST cover (vs optional/nice-to-have).
	Required bool
}

// ParityGap is one audited shortfall: a competitor element with no equivalent
// capability registered. An empty gap list means we can do everything the
// competitor can, on that surface.
type ParityGap struct {
	CompetitorElement
	// Reason states why it is a gap (no matching capability registered).
	Reason string
}

// AuditParity checks, per surface, that every required competitor element maps to
// a registered capability whose Competitor+Element match. It returns the gaps.
// This is the mechanical proof behind "we can do the same": a clean audit means
// every competitor element has an implemented equivalent.
//
// Matching is by (Competitor, Element) pair as recorded on our parity-tier
// capabilities, so a capability documents exactly which competitor element it
// mirrors.
func (e *Engine) AuditParity(s Surface, required []CompetitorElement) []ParityGap {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Index our capabilities by their competitor-equivalent pair.
	matched := map[[2]string]bool{}
	for _, c := range e.capability[s] {
		if c.Competitor == "" || c.Element == "" {
			continue
		}
		matched[[2]string{c.Competitor, c.Element}] = true
	}

	var gaps []ParityGap
	for _, want := range required {
		if want.Surface != s {
			continue
		}
		if !want.Required {
			continue
		}
		if matched[[2]string{want.Competitor, want.Element}] {
			continue
		}
		gaps = append(gaps, ParityGap{
			CompetitorElement: want,
			Reason:            "no capability registered with this Competitor+Element equivalent",
		})
	}
	sort.SliceStable(gaps, func(i, j int) bool {
		if gaps[i].Competitor != gaps[j].Competitor {
			return gaps[i].Competitor < gaps[j].Competitor
		}
		return gaps[i].Element < gaps[j].Element
	})
	return gaps
}

// Coverage returns how many of the required competitor elements on a surface are
// covered, as a 0..1 fraction (1.0 = full parity). Useful as a progress metric
// toward "we can do the same."
func (e *Engine) Coverage(s Surface, required []CompetitorElement) float64 {
	total, covered := 0, 0
	e.mu.RLock()
	matched := map[[2]string]bool{}
	for _, c := range e.capability[s] {
		if c.Competitor == "" || c.Element == "" {
			continue
		}
		matched[[2]string{c.Competitor, c.Element}] = true
	}
	e.mu.RUnlock()

	for _, want := range required {
		if want.Surface != s || !want.Required {
			continue
		}
		total++
		if matched[[2]string{want.Competitor, want.Element}] {
			covered++
		}
	}
	if total == 0 {
		return 1.0
	}
	return float64(covered) / float64(total)
}
