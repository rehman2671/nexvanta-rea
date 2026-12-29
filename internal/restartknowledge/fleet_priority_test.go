package restartknowledge

import "testing"

func TestFleetInvestigationPriority(t *testing.T) {
	g := func(code uint32, n int) FleetDiagnosticCluster {
		return FleetDiagnosticCluster{Code: code, Devices: n, InventoryEligible: n, SoftwareEligible: n, DriverEligible: n}
	}
	a, b, c, d, e, f := g(50, 4), g(20, 3), g(10, 3), g(40, 3), g(30, 3), g(5, 3)
	b.ReviewedFinding = 1
	b.PersistentFinding = 1
	b.GapFinding = 1
	b.ProfileTotal = 1
	c.ReviewedFinding = 1
	c.PersistentFinding = 1
	d.ReviewedFinding = 1
	d.GapFinding = 1
	e.InventoryEligible = 1
	e.HistoryUnavailable = 1
	s := FleetClusterSource{Source: "native", Eligible: 5, WithCodes: 5, Total: 6, Clusters: []FleetDiagnosticCluster{f, e, d, c, b, a}}
	r := ReviewFleetPriority(s)
	if r.Status != "review_available" || r.Candidates != 6 || r.ClusterOmitted != 0 || r.QueueOmitted != 0 || len(r.Items) != 6 {
		t.Fatal(r)
	}
	for i, code := range []uint32{50, 20, 10, 40, 30, 5} {
		if r.Items[i].Code != code {
			t.Fatal(r.Items)
		}
	}
	if len(r.Items[1].Checks) != 4 || len(r.Items[0].Checks) != 1 || r.Items[4].MissingInventory != 2 || r.Items[4].MissingHistory != 1 || len(r.Items[4].Checks) != 2 || s.Clusters[0].Code != 5 {
		t.Fatal(r)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*FleetClusterSource)
		want   string
	}{
		{"empty", func(s *FleetClusterSource) { s.Clusters = nil; s.Total = 0 }, "no_displayed_cluster"},
		{"bad source", func(s *FleetClusterSource) { s.Source = "mixed" }, "invalid_cluster_summary"},
		{"duplicate", func(s *FleetClusterSource) { s.Clusters[1] = s.Clusters[0] }, "invalid_cluster_summary"},
		{"bad denominator", func(s *FleetClusterSource) { s.Clusters[0].InventoryEligible = 4 }, "invalid_cluster_summary"},
		{"bad history", func(s *FleetClusterSource) { s.Clusters[0].PersistentFinding = 1 }, "invalid_cluster_summary"},
		{"bad total", func(s *FleetClusterSource) { s.Total = 1 }, "invalid_cluster_summary"},
		{"bad code", func(s *FleetClusterSource) { s.Clusters[0].Code = 0 }, "invalid_cluster_summary"},
		{"bad eligible", func(s *FleetClusterSource) { s.WithCodes = 6 }, "invalid_cluster_summary"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := s
			v.Clusters = append([]FleetDiagnosticCluster{}, s.Clusters...)
			tc.mutate(&v)
			q := ReviewFleetPriority(v)
			if q.Status != tc.want || len(q.Items) != 0 || q.Items == nil {
				t.Fatal(q)
			}
		})
	}
}

func TestFleetPriorityLimitsAndIntegration(t *testing.T) {
	codes := []uint32{}
	for i := 1; i <= 17; i++ {
		codes = append(codes, uint32(i))
	}
	rows := []PeerSignatureInput{{Device: "one", Source: "native", Codes: codes}, {Device: "two", Source: "native", Codes: codes}, {Device: "three", Source: "synthetic", Codes: codes}}
	r := SummarizeFleetClusters(rows, 0)
	q := r.Sources[0].Investigation
	if q.Status != "review_available" || q.Candidates != 16 || q.ClusterOmitted != 1 || q.QueueOmitted != 8 || len(q.Items) != 8 || q.Items[0].Code != 1 || q.Items[7].Code != 8 {
		t.Fatal(q)
	}
	if r.Sources[1].Investigation.Status != "no_displayed_cluster" {
		t.Fatal(r.Sources[1])
	}
}
