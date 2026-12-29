package restartknowledge

import (
 "strings"
 "testing"
)

func TestAnswerTenantRestart(t *testing.T){
 kinds:=[]string{"obtain_missing_observation","review_later_persistence","review_later_persistence","review_persistent_signal"}
 for _,tc:=range []struct{name,q string;enabled bool;current,history string;kinds []string;status string;n int}{
  {"current","why-restart",true,"review_current_signal","",nil,"answered",1},
  {"quiet","why-restart",true,"no_current_signal_unverified","",nil,"answered",1},
  {"stale","why-restart",true,"current_evidence_unavailable","",nil,"evidence_unavailable",1},
  {"disabled","next-checks",false,"review_current_signal","review_available",kinds,"disabled_history_only",0},
  {"history","maintenance-history",true,"review_current_signal","review_available",kinds,"answered",3},
  {"combined","next-checks",true,"review_current_signal","review_available",kinds,"answered",4},
  {"stale combined","next-checks",true,"current_evidence_unavailable","review_available",kinds,"evidence_unavailable",4},
  {"no history","next-checks",true,"review_current_signal","no_retained_history",nil,"evidence_unavailable",1},
  {"unsupported","export secret",true,"review_current_signal","review_available",kinds,"unsupported_question",0},
  {"invalid current","next-checks",true,"secret","review_available",kinds,"evidence_unavailable",0},
  {"invalid kind","next-checks",true,"review_current_signal","review_available",[]string{"secret"},"evidence_unavailable",0},
  {"inconsistent history","next-checks",true,"review_current_signal","no_retained_history",kinds,"evidence_unavailable",0},
  {"empty available","next-checks",true,"review_current_signal","review_available",nil,"evidence_unavailable",0},
  {"oversized","next-checks",true,"review_current_signal","review_available",make([]string,9),"evidence_unavailable",0},
 }{t.Run(tc.name,func(t *testing.T){r:=AnswerTenantRestart(tc.q,tc.enabled,tc.current,tc.history,tc.kinds);if r.Status!=tc.status||len(r.Checks)!=tc.n||r.Checks==nil||strings.Contains(r.Answer+r.Question,"secret"){t.Fatal(r)}})}
 r:=AnswerTenantRestart("next-checks",true,"review_current_signal","review_available",kinds)
 if !strings.Contains(r.Checks[0],"boot")||!strings.Contains(r.Checks[1],"earlier")||!strings.Contains(r.Checks[2],"prior")||!strings.Contains(r.Checks[3],"missing"){t.Fatal(r)}
}
