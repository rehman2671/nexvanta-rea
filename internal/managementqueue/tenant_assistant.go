package managementqueue

import (
 "net/url"

 "eop.local/s1lab/internal/restartknowledge"
)

func tenantAssistantLink(device,source,question string)string{
 return dashboardLink("restart-assistant","reliability",device,source,"EW-RESTART")+"&question="+url.QueryEscape(question)
}

// Only validated rule-level guidance kinds cross this boundary, not raw
// evidence, action IDs, arbitrary text, or provider prompts.
func makeTenantRestartAnswer(r RestartReview,q string) restartknowledge.TenantAnswer {
 history:=""
 kinds:=[]string{}
 if h:=r.History.RestartGuidance;h!=nil{
  history=h.Status
  for _,c:=range h.Checks{kinds=append(kinds,c.Kind)}
 }
 return restartknowledge.AnswerTenantRestart(q,r.Enabled,r.CurrentCheck.Kind,history,kinds)
}
