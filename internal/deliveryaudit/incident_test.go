package deliveryaudit
import("testing";"time")
func TestIncidentTimeline(t *testing.T){
 n:=time.Now().UTC()
 v:=Record{ID:"n",IncidentID:"i",Domain:"hardware",Severity:"high",Status:"failed",Attempts:1,CreatedAt:n}
 var err error
 v.Audit,err=RecordAttempt(Audit{},0,"failed","http_503",n);if err!=nil{t.Fatal(err)}
 w:=v;w.ID="other";w.IncidentID="other"
 r:=BuildIncident(Archive{},[]Record{v,w,v},"i",n)
 if r.Totals.Records!=1||r.Invalid!=1||r.UnavailableAttempts!=1||len(r.Events)!=2||r.Events[0].Action!="created"{t.Fatal(r)}
 if r=BuildIncident(Archive{},[]Record{v},"missing",n);r.Status!="no_retained_evidence"{t.Fatal(r)}
 if r=BuildIncident(Archive{},nil,"",n);r.Status!="invalid_filter"{t.Fatal(r)}
}
