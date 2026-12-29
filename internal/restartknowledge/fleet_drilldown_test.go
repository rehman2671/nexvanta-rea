package restartknowledge

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func clusterTestID(i int) string { return fmt.Sprintf("00000000-0000-0000-0000-%012d", i) }

func TestParseClusterSelector(t *testing.T) {
	for _, tc := range []struct {
		source, code, after string
		ok                  bool
	}{
		{"native", "159", "", true}, {"synthetic", "4294967295", clusterTestID(1), true}, {"native", "0", "", false}, {"native", "0159", "", false}, {"native", "+159", "", false}, {"native", "0x9f", "", false}, {"native", "4294967296", "", false}, {"mixed", "159", "", false}, {"native", "159", "bad", false},
	} {
		t.Run(tc.source+"/"+tc.code+"/"+tc.after, func(t *testing.T) {
			_, ok := ParseClusterSelector(tc.source, tc.code, tc.after)
			if ok != tc.ok {
				t.Fatal(tc)
			}
		})
	}
}

func TestClusterDetail(t *testing.T) {
	s, _ := ParseClusterSelector("native", "159", "")
	a := PeerSignatureInput{Device: clusterTestID(1), Source: "native", Codes: []uint32{159, 159}, HistoryAvailable: true, ReviewedFinding: true, GapFinding: true, Configuration: &PeerConfiguration{Inventory: &ResourceProfile{8, 16, 256}, Software: []SoftwareRegistration{{"Private label", "Vendor", "1"}}, DriverAvailable: true}}
	b := PeerSignatureInput{Device: clusterTestID(2), Source: "native", Codes: []uint32{159}}
	c := PeerSignatureInput{Device: clusterTestID(3), Source: "native", Codes: []uint32{292}}
	d := PeerSignatureInput{Device: clusterTestID(4), Source: "synthetic", Codes: []uint32{159}}
	rows := []PeerSignatureInput{d, b, c, a}
	r := SelectClusterDetail(s, rows)
	if r.Status != "review_available" || r.Total != 2 || r.Eligible != 3 || len(r.Members) != 2 || r.Members[0].Device != a.Device || r.Members[0].Observations != 2 || !r.Members[0].Inventory || !r.Members[0].Software || !r.Members[0].Drivers || !r.Members[0].GapFinding || r.Members[1].History || r.Next != "" {
		t.Fatal(r)
	}
	raw, e := json.Marshal(r)
	if e != nil || strings.Contains(string(raw), "Private label") || strings.Contains(string(raw), c.Device) || strings.Contains(string(raw), d.Device) {
		t.Fatal(string(raw), e)
	}
	for _, tc := range []struct {
		name   string
		rows   []PeerSignatureInput
		status string
	}{
		{"none", nil, "evidence_unavailable"}, {"foreign", []PeerSignatureInput{d}, "evidence_unavailable"}, {"singleton", []PeerSignatureInput{a, c}, "cluster_not_observed_unverified"}, {"duplicate", []PeerSignatureInput{a, a}, "invalid_input"}, {"invalid code", []PeerSignatureInput{a, {Device: clusterTestID(5), Source: "native", Codes: []uint32{0}}}, "invalid_input"}, {"invalid identity", []PeerSignatureInput{a, {Device: "bad", Source: "native"}}, "invalid_input"}, {"over limit", make([]PeerSignatureInput, PeerSignatureLimit+1), "invalid_input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := SelectClusterDetail(s, tc.rows)
			if v.Status != tc.status || len(v.Members) != 0 || v.Total != 0 || v.Next != "" {
				t.Fatal(v)
			}
		})
	}
}

func TestClusterDetailPagination(t *testing.T) {
	s, _ := ParseClusterSelector("native", "159", "")
	rows := []PeerSignatureInput{}
	for i := 101; i >= 1; i-- {
		rows = append(rows, PeerSignatureInput{Device: clusterTestID(i), Source: "native", Codes: []uint32{159}})
	}
	for page, want := range []int{50, 50, 1, 0} {
		r := SelectClusterDetail(s, rows)
		if len(r.Members) != want || r.Total != 101 {
			t.Fatal(page, r)
		}
		if page < 2 {
			if r.Next != clusterTestID((page+1)*50) {
				t.Fatal(r.Next)
			}
			s.After = r.Next
		} else if page == 2 {
			if r.Next != "" || r.Members[0].Device != clusterTestID(101) {
				t.Fatal(r)
			}
			s.After = r.Members[0].Device
		} else if r.Status != "page_empty" {
			t.Fatal(r)
		}
	}
	if rows[0].Device != clusterTestID(101) {
		t.Fatal("input mutated")
	}
}
