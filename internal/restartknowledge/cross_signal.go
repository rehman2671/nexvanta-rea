package restartknowledge

// SignalInput is a validated retained rule observation, not a raw event.
type SignalInput struct {
	Issue, State, Observation string
}

type SignalRow struct {
	Issue string `json:"issue"`
	State string `json:"state"`
}

type SignalOverview struct {
	Status string `json:"status"`
	Present int `json:"present"`
	Quiet int `json:"quiet_unverified"`
	Unavailable int `json:"unavailable"`
	Rows []SignalRow `json:"rows"`
	Checks []string `json:"checks"`
	Limitation string `json:"limitation"`
}

// ReviewSignals summarizes one source in one database snapshot. A snapshot
// does not establish common event timing, causal direction, or failure onset.
func ReviewSignals(enabled bool, inputs []SignalInput) SignalOverview {
	out := SignalOverview{Status:"invalid_input",Rows:[]SignalRow{},Checks:[]string{},Limitation:"Retained rule observations in one source and database snapshot only. Joint presence does not establish simultaneous events, causality, severity, or a verified repair."}
	if !enabled {out.Status="disabled";return out}
	if len(inputs)>4{return out}
	byIssue:=map[string]SignalInput{}
	for _,v:=range inputs{
		switch v.Issue{case "EW-RESTART","EW-APP","EW-CPU","EW-RAM":default:return out}
		if _,ok:=byIssue[v.Issue];ok{return out}
		byIssue[v.Issue]=v
	}
	present:=map[string]bool{}
	for _,issue:=range []string{"EW-RESTART","EW-APP","EW-CPU","EW-RAM"}{
		v,ok:=byIssue[issue]
		state:="unavailable"
		if !ok{state="not_retained"}else if v.State=="evaluated_recently"{
			switch v.Observation{case "present_at_evaluation":state="present";case "no_signal_at_evaluation_unverified":state="quiet_unverified"}
		}
		switch state{case "present":out.Present++;present[issue]=true;case "quiet_unverified":out.Quiet++;default:out.Unavailable++}
		out.Rows=append(out.Rows,SignalRow{issue,state})
	}
	out.Status="no_present_signal_unverified"
	if out.Present>=2{out.Status="multiple_signals_observed"}else if out.Present==1{out.Status="single_signal_observed"}else if out.Unavailable>0{out.Status="evidence_incomplete"}
	if out.Unavailable>0{out.Checks=append(out.Checks,"Obtain missing or fresh authorized evaluations before interpreting the combined picture.")}
	if present["EW-RESTART"]&&(present["EW-CPU"]||present["EW-RAM"]){out.Checks=append(out.Checks,"Compare resource sample times with authorized boot and crash evidence; verify whether pressure preceded the observed restart.")}
	if present["EW-APP"]&&(present["EW-CPU"]||present["EW-RAM"]){out.Checks=append(out.Checks,"Compare application crash times with resource samples and process evidence; no shared cause is established.")}
	if present["EW-RESTART"]&&present["EW-APP"]{out.Checks=append(out.Checks,"Compare application crash and boot event timelines using authorized records; do not infer event order from warning presence.")}
	if present["EW-CPU"]&&present["EW-RAM"]{out.Checks=append(out.Checks,"Review process-level CPU and memory pressure and aligned sample coverage.")}
	if out.Present==1{out.Checks=append(out.Checks,"Open the issue-specific assistant for the observed warning.")}
	return out
}
