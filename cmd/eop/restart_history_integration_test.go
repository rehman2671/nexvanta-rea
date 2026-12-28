package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestRestartHistoryReportIntegration(t *testing.T) {
	n := time.Now().UTC()
	id := uuid()
	a, b, c, d := n.Add(-20*time.Hour), n.Add(-15*time.Hour), n.Add(-8*time.Hour), n.Add(-time.Hour)
	code := uint32(0x9f)
	first, second, third, fourth := unclean(2,a), unclean(4,b), unclean(6,c), unclean(8,d)
	first.Bugcheck, second.Bugcheck, third.Bugcheck, fourth.Bugcheck = &code, &code, &code, &code
	s := &StoredReliability{ReliabilitySnapshot{id,sourceFixture,n,[]ReliabilityEvent{boot(1,a),first,boot(3,b),second,boot(5,c),third,boot(7,d),fourth},false},n}
	u := makeUnifiedDiagnostics(Device{ID:id,Reliability:s},n)
	r := u.RestartInvestigation
	if r==nil || r.History.Status!="bounded_interval_comparison" || len(r.History.Items)!=1 { t.Fatal(r) }
	item:=r.History.Items[0]
	if len(item.Earlier)!=1 || len(item.Recent)!=1 || len(item.Crossing)!=1 || item.Code!=code ||
		item.Crossing[0].EarlierRecord!=3 || item.Crossing[0].LaterRecord!=5 { t.Fatal(item) }
	raw,err:=json.Marshal(r)
	if err!=nil || !bytes.Contains(raw,[]byte("boundary_crossing_intervals")) || !bytes.Contains(raw,[]byte("spacing_review")) { t.Fatal(err,string(raw)) }
	var html bytes.Buffer
	if err:=unifiedDiagnosticTemplate.Execute(&html,u);err!=nil ||
		!strings.Contains(html.String(),"Bounded historical interval comparison") ||
		!strings.Contains(html.String(),"Descriptive spacing review") { t.Fatal(err,html.String()) }
	s.Snapshot.Truncated=true
	r=makeUnifiedDiagnostics(Device{ID:id,Reliability:s},n).RestartInvestigation
	if r==nil || r.History.Status!="evidence_unavailable" || len(r.History.Items)!=0 { t.Fatal(r) }
}
