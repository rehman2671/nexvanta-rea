package restartknowledge

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestFleetClusters(t *testing.T) {
	p := ResourceProfile{8, 16, 256}
	q := ResourceProfile{4, 16, 256}
	a := SoftwareRegistration{"private registration", "Vendor", "1"}
	b := SoftwareRegistration{"Other", "Vendor", "2"}
	rows := []PeerSignatureInput{
		{Device: "secret-one", Source: "native", Codes: []uint32{159, 159, 292}, HistoryAvailable: true, ReviewedFinding: true, PersistentFinding: true, Configuration: &PeerConfiguration{&p, []SoftwareRegistration{a, a, b}, true}},
		{Device: "secret-two", Source: "native", Codes: []uint32{159, 292}, HistoryAvailable: true, ReviewedFinding: true, GapFinding: true, Configuration: &PeerConfiguration{&p, []SoftwareRegistration{a}, false}},
		{Device: "secret-three", Source: "native", Codes: []uint32{159}, Configuration: &PeerConfiguration{&q, []SoftwareRegistration{a, b}, true}},
		{Device: "quiet", Source: "native"},
		{Device: "fixture", Source: "synthetic", Codes: []uint32{159}},
	}
	r := SummarizeFleetClusters(rows, 2)
	if r.Status != "clusters_observed" || r.Registered != 7 || r.Excluded != 2 || len(r.Sources) != 2 || r.Sources[0].Eligible != 4 || r.Sources[0].WithCodes != 3 || r.Sources[0].Total != 2 || r.Sources[1].Total != 0 {
		t.Fatal(r)
	}
	g := r.Sources[0].Clusters[0]
	if g.Code != 159 || g.Devices != 3 || g.InventoryEligible != 3 || g.SoftwareEligible != 3 || g.DriverEligible != 2 || g.HistoryUnavailable != 1 || g.ReviewedFinding != 2 || g.PersistentFinding != 1 || g.GapFinding != 1 || g.ProfileTotal != 1 || g.Profiles[0].Devices != 2 || g.SharedRegistrations != 2 || g.MaxRegistrationDevices != 3 {
		t.Fatal(g)
	}
	raw, e := json.Marshal(r)
	if e != nil || strings.Contains(string(raw), "private registration") || strings.Contains(string(raw), "secret-one") {
		t.Fatal(string(raw), e)
	}
	for _, tc := range []struct {
		name     string
		rows     []PeerSignatureInput
		excluded int
		want     string
	}{
		{"empty", nil, 0, "evidence_unavailable"},
		{"excluded", nil, 5, "evidence_unavailable"},
		{"singleton", rows[:1], 0, "no_repeated_code_cluster_observed_unverified"},
		{"separate sources", []PeerSignatureInput{rows[0], rows[4]}, 0, "no_repeated_code_cluster_observed_unverified"},
		{"duplicate device", []PeerSignatureInput{rows[0], rows[0]}, 0, "invalid_input"},
		{"zero code", []PeerSignatureInput{{Device: "x", Source: "native", Codes: []uint32{0}}}, 0, "invalid_input"},
		{"bad flags", []PeerSignatureInput{{Device: "x", Source: "native", PersistentFinding: true}}, 0, "invalid_input"},
		{"bad source", []PeerSignatureInput{{Device: "x", Source: "mixed"}}, 0, "invalid_input"},
		{"over limit", rows, PeerSignatureLimit, "invalid_input"},
		{"negative excluded", rows, -1, "invalid_input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := SummarizeFleetClusters(tc.rows, tc.excluded)
			if v.Status != tc.want || v.Sources == nil {
				t.Fatal(v)
			}
			if tc.want == "invalid_input" && len(v.Sources) != 0 {
				t.Fatal(v)
			}
		})
	}
	reversed := append([]PeerSignatureInput{}, rows...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	other, _ := json.Marshal(SummarizeFleetClusters(reversed, 2))
	if string(raw) != string(other) {
		t.Fatal("nondeterministic")
	}
}

func TestFleetClusterLimits(t *testing.T) {
	rows := []PeerSignatureInput{}
	for i := 1; i <= 6; i++ {
		for j := 0; j < 2; j++ {
			p := ResourceProfile{i, 16, 256}
			codes := []uint32{}
			for k := 1; k <= 17; k++ {
				codes = append(codes, uint32(k))
			}
			rows = append(rows, PeerSignatureInput{Device: fmt.Sprintf("%d-%d", i, j), Source: "native", Codes: codes, Configuration: &PeerConfiguration{Inventory: &p}})
		}
	}
	r := SummarizeFleetClusters(rows, 0)
	s := r.Sources[0]
	g := s.Clusters[0]
	if s.Total != 17 || len(s.Clusters) != 16 || g.Code != 1 || s.Clusters[15].Code != 16 || g.ProfileTotal != 6 || len(g.Profiles) != 5 || g.Profiles[4].CPUs != 5 || g.SharedRegistrations != 0 {
		t.Fatal(s)
	}
}
