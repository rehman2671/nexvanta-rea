package restartknowledge

import "sort"

const FleetInvestigationLimit = 8

type FleetInvestigationItem struct {
	Code             uint32   `json:"code"`
	Devices          int      `json:"distinct_devices"`
	Persistent       int      `json:"persistent_reviewed_finding_devices"`
	ReportedGaps     int      `json:"reported_gap_devices"`
	MissingInventory int      `json:"inventory_unavailable_devices"`
	MissingSoftware  int      `json:"software_unavailable_devices"`
	MissingDrivers   int      `json:"driver_unavailable_devices"`
	MissingHistory   int      `json:"history_unavailable_devices"`
	Checks           []string `json:"checks"`
}

type FleetInvestigationQueue struct {
	Status         string                   `json:"status"`
	Candidates     int                      `json:"displayed_cluster_candidates"`
	ClusterOmitted int                      `json:"clusters_outside_candidate_set"`
	QueueOmitted   int                      `json:"candidate_rows_omitted"`
	Items          []FleetInvestigationItem `json:"items"`
	Limitation     string                   `json:"limitation"`
}

// ReviewFleetPriority ranks the already bounded cluster display, not the
// entire fleet. Source separation is inherited from the source report.
func ReviewFleetPriority(s FleetClusterSource) FleetInvestigationQueue {
	out := FleetInvestigationQueue{Status: "invalid_cluster_summary", Items: []FleetInvestigationItem{}, Limitation: "Review order for displayed clusters only: distinct device count, persistent reviewed findings, reported evidence gaps, then missing stream/history counts and numeric code. Missing counts overlap. This is not severity, a risk score, a verified cause or an execution queue. Historical findings are not linked to the current code."}
	if (s.Source != "native" && s.Source != "synthetic") || s.Eligible < 0 || s.Eligible > PeerSignatureLimit || s.WithCodes < 0 || s.WithCodes > s.Eligible || s.Total < len(s.Clusters) || s.Total > s.WithCodes*32/2 || len(s.Clusters) > FleetClusterLimit {
		return out
	}
	seen := map[uint32]bool{}
	for _, g := range s.Clusters {
		if g.Code == 0 || seen[g.Code] || g.Devices < 2 || g.Devices > s.WithCodes {
			return out
		}
		seen[g.Code] = true
		for _, n := range []int{g.InventoryEligible, g.SoftwareEligible, g.DriverEligible, g.HistoryUnavailable, g.ReviewedFinding, g.PersistentFinding, g.GapFinding} {
			if n < 0 || n > g.Devices {
				return out
			}
		}
		if g.ReviewedFinding > g.Devices-g.HistoryUnavailable || g.PersistentFinding > g.ReviewedFinding || g.GapFinding > g.ReviewedFinding || g.ProfileTotal < 0 || g.ProfileTotal > g.InventoryEligible/2 || g.SharedRegistrations < 0 || g.SharedRegistrations > g.SoftwareEligible*100/2 {
			return out
		}
	}
	out.Candidates = len(s.Clusters)
	out.ClusterOmitted = s.Total - out.Candidates
	out.Status = "no_displayed_cluster"
	for _, g := range s.Clusters {
		r := FleetInvestigationItem{Code: g.Code, Devices: g.Devices, Persistent: g.PersistentFinding, ReportedGaps: g.GapFinding, MissingInventory: g.Devices - g.InventoryEligible, MissingSoftware: g.Devices - g.SoftwareEligible, MissingDrivers: g.Devices - g.DriverEligible, MissingHistory: g.HistoryUnavailable, Checks: []string{"Compare authorized original stop-code and crash evidence across distinct endpoints; numeric equality is not a shared cause."}}
		if r.Persistent > 0 {
			r.Checks = append(r.Checks, "Review historical persistent findings before repeating reported maintenance; establish their relationship to current evidence.")
		}
		if r.ReportedGaps > 0 || r.MissingInventory+r.MissingSoftware+r.MissingDrivers+r.MissingHistory > 0 {
			r.Checks = append(r.Checks, "Review reported gaps and unavailable inventory, software, driver or history streams; obtain eligible evidence where needed.")
		}
		if g.ProfileTotal > 0 || g.SharedRegistrations > 0 {
			r.Checks = append(r.Checks, "Compare shared current resource profiles and software registrations with independent failure timelines and eligible comparison endpoints.")
		}
		out.Items = append(out.Items, r)
	}
	missing := func(r FleetInvestigationItem) int {
		return r.MissingInventory + r.MissingSoftware + r.MissingDrivers + r.MissingHistory
	}
	sort.Slice(out.Items, func(i, j int) bool {
		a, b := out.Items[i], out.Items[j]
		if a.Devices != b.Devices {
			return a.Devices > b.Devices
		}
		if a.Persistent != b.Persistent {
			return a.Persistent > b.Persistent
		}
		if a.ReportedGaps != b.ReportedGaps {
			return a.ReportedGaps > b.ReportedGaps
		}
		if missing(a) != missing(b) {
			return missing(a) > missing(b)
		}
		return a.Code < b.Code
	})
	if len(out.Items) > 0 {
		out.Status = "review_available"
	}
	if len(out.Items) > FleetInvestigationLimit {
		out.QueueOmitted = len(out.Items) - FleetInvestigationLimit
		out.Items = out.Items[:FleetInvestigationLimit]
	}
	return out
}
