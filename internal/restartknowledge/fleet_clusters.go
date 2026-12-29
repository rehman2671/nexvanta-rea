package restartknowledge

import "sort"

const FleetClusterLimit = 16
const FleetProfileLimit = 5

type FleetResourcePattern struct {
	CPUs    int    `json:"visible_logical_cpus"`
	RAM     uint64 `json:"os_visible_ram_bytes"`
	Volume  uint64 `json:"caller_visible_volume_bytes"`
	Devices int    `json:"distinct_devices"`
}

type FleetDiagnosticCluster struct {
	Code                   uint32                 `json:"code"`
	Devices                int                    `json:"distinct_devices"`
	InventoryEligible      int                    `json:"inventory_eligible_devices"`
	SoftwareEligible       int                    `json:"software_eligible_devices"`
	DriverEligible         int                    `json:"driver_eligible_devices"`
	HistoryUnavailable     int                    `json:"history_unavailable_devices"`
	ReviewedFinding        int                    `json:"devices_with_reviewed_findings"`
	PersistentFinding      int                    `json:"devices_with_persistent_reviewed_findings"`
	GapFinding             int                    `json:"devices_with_reported_evidence_gaps"`
	ProfileTotal           int                    `json:"repeated_resource_profile_total"`
	Profiles               []FleetResourcePattern `json:"repeated_resource_profiles"`
	SharedRegistrations    int                    `json:"registrations_observed_on_multiple_devices"`
	MaxRegistrationDevices int                    `json:"largest_shared_registration_device_count"`
}

type FleetClusterSource struct {
	Source        string                   `json:"source_class"`
	Eligible      int                      `json:"eligible_devices"`
	WithCodes     int                      `json:"devices_with_reported_codes"`
	Total         int                      `json:"cluster_total"`
	Clusters      []FleetDiagnosticCluster `json:"clusters"`
	Investigation FleetInvestigationQueue  `json:"investigation_queue"`
}

type FleetClusterReview struct {
	Status     string               `json:"status"`
	Registered int                  `json:"registered_devices"`
	Excluded   int                  `json:"excluded_devices"`
	Sources    []FleetClusterSource `json:"sources"`
	Limitation string               `json:"limitation"`
}

func EmptyFleetClusterReview(status string, registered int) FleetClusterReview {
	return FleetClusterReview{Status: status, Registered: registered, Sources: []FleetClusterSource{}, Limitation: "Lab-only bounded review of eligible 24-hour boot dossiers, separate by asserted source. Clusters require at least two distinct devices with the same numeric code. Groups overlap; history is not linked to the code. Current configuration is not configuration at failure onset. Resource profiles are not hardware models. Software counts use exact registration tuples; labels and device IDs are omitted. Driver coverage only. Not a confirmed common cause, risk score or verified repair. At most 16 clusters per source and five repeated profiles per cluster are displayed."}
}

// SummarizeFleetClusters consumes one validated row per eligible device.
// Excluded covers every other registered device, not a negative observation.
func SummarizeFleetClusters(rows []PeerSignatureInput, excluded int) FleetClusterReview {
	out := EmptyFleetClusterReview("invalid_input", 0)
	if excluded < 0 || excluded > PeerSignatureLimit || len(rows) > PeerSignatureLimit-excluded {
		return out
	}
	out.Registered = len(rows) + excluded
	seen := map[string]bool{}
	for _, r := range rows {
		if !validPeerSignatureInput(r) || seen[r.Device] {
			return out
		}
		seen[r.Device] = true
	}
	out.Excluded = excluded
	out.Status = "no_repeated_code_cluster_observed_unverified"
	if len(rows) == 0 {
		out.Status = "evidence_unavailable"
	}
	for _, source := range []string{"native", "synthetic"} {
		s := FleetClusterSource{Source: source, Clusters: []FleetDiagnosticCluster{}}
		groups := map[uint32][]PeerSignatureInput{}
		for _, r := range rows {
			if r.Source != source {
				continue
			}
			s.Eligible++
			if len(r.Codes) > 0 {
				s.WithCodes++
			}
			codes := map[uint32]bool{}
			for _, code := range r.Codes {
				if !codes[code] {
					codes[code] = true
					groups[code] = append(groups[code], r)
				}
			}
		}
		codes := []uint32{}
		for code, g := range groups {
			if len(g) >= 2 {
				codes = append(codes, code)
			}
		}
		sort.Slice(codes, func(i, j int) bool {
			a, b := codes[i], codes[j]
			if len(groups[a]) != len(groups[b]) {
				return len(groups[a]) > len(groups[b])
			}
			return a < b
		})
		s.Total = len(codes)
		if s.Total > 0 {
			out.Status = "clusters_observed"
		}
		if len(codes) > FleetClusterLimit {
			codes = codes[:FleetClusterLimit]
		}
		for _, code := range codes {
			s.Clusters = append(s.Clusters, summarizeFleetCluster(code, groups[code]))
		}
		s.Investigation = ReviewFleetPriority(s)
		out.Sources = append(out.Sources, s)
	}
	return out
}

func summarizeFleetCluster(code uint32, rows []PeerSignatureInput) FleetDiagnosticCluster {
	out := FleetDiagnosticCluster{Code: code, Devices: len(rows), Profiles: []FleetResourcePattern{}}
	profiles := map[ResourceProfile]int{}
	registrations := map[SoftwareRegistration]int{}
	for _, r := range rows {
		if !r.HistoryAvailable {
			out.HistoryUnavailable++
		}
		if r.ReviewedFinding {
			out.ReviewedFinding++
		}
		if r.PersistentFinding {
			out.PersistentFinding++
		}
		if r.GapFinding {
			out.GapFinding++
		}
		p := r.Configuration
		if p == nil {
			continue
		}
		if validProfile(p.Inventory) {
			out.InventoryEligible++
			profiles[*p.Inventory]++
		}
		if p.DriverAvailable {
			out.DriverEligible++
		}
		if set := registrationSet(p.Software); set != nil {
			out.SoftwareEligible++
			for v := range set {
				registrations[v]++
			}
		}
	}
	for p, n := range profiles {
		if n >= 2 {
			out.Profiles = append(out.Profiles, FleetResourcePattern{p.CPUs, p.RAM, p.Volume, n})
		}
	}
	sort.Slice(out.Profiles, func(i, j int) bool {
		a, b := out.Profiles[i], out.Profiles[j]
		if a.Devices != b.Devices {
			return a.Devices > b.Devices
		}
		if a.CPUs != b.CPUs {
			return a.CPUs < b.CPUs
		}
		if a.RAM != b.RAM {
			return a.RAM < b.RAM
		}
		return a.Volume < b.Volume
	})
	out.ProfileTotal = len(out.Profiles)
	if len(out.Profiles) > FleetProfileLimit {
		out.Profiles = out.Profiles[:FleetProfileLimit]
	}
	for _, n := range registrations {
		if n >= 2 {
			out.SharedRegistrations++
			if n > out.MaxRegistrationDevices {
				out.MaxRegistrationDevices = n
			}
		}
	}
	return out
}
