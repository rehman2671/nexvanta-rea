package restartknowledge

import "testing"

func TestReviewSignals(t *testing.T){
 p:=func(issue string)SignalInput{return SignalInput{issue,"evaluated_recently","present_at_evaluation"}}
 q:=func(issue string)SignalInput{return SignalInput{issue,"evaluated_recently","no_signal_at_evaluation_unverified"}}
 all:=[]SignalInput{p("EW-CPU"),p("EW-RESTART"),p("EW-APP"),p("EW-RAM")}
 for _,tc:=range []struct{name string;enabled bool;in []SignalInput;status string;present,quiet,missing,checks int}{
  {"all",true,all,"multiple_signals_observed",4,0,0,4},
  {"resource and restart",true,all[:2],"multiple_signals_observed",2,0,2,2},
  {"single",true,all[:1],"single_signal_observed",1,0,3,2},
  {"quiet",true,[]SignalInput{q("EW-CPU"),q("EW-RAM"),q("EW-APP"),q("EW-RESTART")},"no_present_signal_unverified",0,4,0,0},
  {"empty",true,nil,"evidence_incomplete",0,0,4,1},
  {"stale",true,[]SignalInput{{"EW-CPU","report_stale","present_at_evaluation"}},"evidence_incomplete",0,0,4,1},
  {"unknown observation",true,[]SignalInput{{"EW-APP","evaluated_recently","unknown"}},"evidence_incomplete",0,0,4,1},
  {"duplicate",true,[]SignalInput{all[0],all[0]},"invalid_input",0,0,0,0},
  {"foreign",true,[]SignalInput{p("unknown")},"invalid_input",0,0,0,0},
  {"overflow",true,append(append([]SignalInput{},all...),all[0]),"invalid_input",0,0,0,0},
  {"disabled",false,all,"disabled",0,0,0,0},
 }{t.Run(tc.name,func(t *testing.T){r:=ReviewSignals(tc.enabled,tc.in);if r.Status!=tc.status||r.Present!=tc.present||r.Quiet!=tc.quiet||r.Unavailable!=tc.missing||len(r.Checks)!=tc.checks||r.Rows==nil||r.Checks==nil{t.Fatal(r)};if r.Status!="invalid_input"&&r.Status!="disabled"&&(len(r.Rows)!=4||r.Rows[0].Issue!="EW-RESTART"||r.Rows[3].Issue!="EW-RAM"){t.Fatal(r.Rows)}})}
}
