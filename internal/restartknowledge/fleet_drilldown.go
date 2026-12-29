package restartknowledge

import (
	"regexp"
	"sort"
	"strconv"
)

const ClusterPageLimit = 50

var clusterDeviceID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type ClusterSelector struct {
	Source string `json:"source_class"`
	Code   uint32 `json:"code"`
	After  string `json:"after,omitempty"`
}

type ClusterMember struct {
	Device            string `json:"device_id"`
	Observations      int    `json:"matching_boot_observations"`
	Inventory         bool   `json:"inventory_eligible"`
	Software          bool   `json:"software_eligible"`
	Drivers           bool   `json:"driver_eligible"`
	History           bool   `json:"history_available"`
	ReviewedFinding   bool   `json:"reviewed_finding"`
	PersistentFinding bool   `json:"persistent_reviewed_finding"`
	GapFinding        bool   `json:"reported_evidence_gap"`
}

type ClusterDetail struct {
	ClusterSelector
	Status     string          `json:"status"`
	Eligible   int             `json:"same_source_eligible_devices"`
	Total      int             `json:"matching_devices"`
	Members    []ClusterMember `json:"members"`
	Next       string          `json:"next_after,omitempty"`
	Limitation string          `json:"limitation"`
}

func ParseClusterSelector(source, code, after string) (ClusterSelector, bool) {
	v, err := strconv.ParseUint(code, 10, 32)
	s := ClusterSelector{Source: source, Code: uint32(v), After: after}
	if err != nil || strconv.FormatUint(v, 10) != code || !validClusterSelector(s) {
		return ClusterSelector{}, false
	}
	return s, true
}

func validClusterSelector(s ClusterSelector) bool {
	return (s.Source == "native" || s.Source == "synthetic") && s.Code != 0 && (s.After == "" || clusterDeviceID.MatchString(s.After))
}

func EmptyClusterDetail(s ClusterSelector, status string) ClusterDetail {
	return ClusterDetail{ClusterSelector: s, Status: status, Members: []ClusterMember{}, Limitation: "Authorized lab review of eligible bounded 24-hour boot dossiers. Matching observations are not confirmed failures. History is not linked to this code; current configuration is not configuration at failure onset. No shared cause or verified repair. Pages are recomputed from current evidence, not a stable snapshot."}
}

// SelectClusterDetail exposes identities only to an authorized caller. A
// singleton or invalid input cannot expose any membership rows.
func SelectClusterDetail(s ClusterSelector, rows []PeerSignatureInput) ClusterDetail {
	out := EmptyClusterDetail(s, "invalid_input")
	if !validClusterSelector(s) || len(rows) > PeerSignatureLimit {
		return out
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if !validPeerSignatureInput(r) || !clusterDeviceID.MatchString(r.Device) || seen[r.Device] {
			return out
		}
		seen[r.Device] = true
	}
	matches := []ClusterMember{}
	for _, r := range rows {
		if r.Source != s.Source {
			continue
		}
		out.Eligible++
		count := 0
		for _, code := range r.Codes {
			if code == s.Code {
				count++
			}
		}
		if count == 0 {
			continue
		}
		m := ClusterMember{Device: r.Device, Observations: count, History: r.HistoryAvailable, ReviewedFinding: r.ReviewedFinding, PersistentFinding: r.PersistentFinding, GapFinding: r.GapFinding}
		if p := r.Configuration; p != nil {
			m.Inventory = validProfile(p.Inventory)
			m.Software = registrationSet(p.Software) != nil
			m.Drivers = p.DriverAvailable
		}
		matches = append(matches, m)
	}
	if out.Eligible == 0 {
		out.Status = "evidence_unavailable"
		return out
	}
	if len(matches) < 2 {
		out.Status = "cluster_not_observed_unverified"
		return out
	}
	out.Total = len(matches)
	sort.Slice(matches, func(i, j int) bool { return matches[i].Device < matches[j].Device })
	for _, m := range matches {
		if m.Device <= s.After {
			continue
		}
		if len(out.Members) == ClusterPageLimit {
			out.Next = out.Members[len(out.Members)-1].Device
			break
		}
		out.Members = append(out.Members, m)
	}
	out.Status = "review_available"
	if len(out.Members) == 0 {
		out.Status = "page_empty"
	}
	return out
}
