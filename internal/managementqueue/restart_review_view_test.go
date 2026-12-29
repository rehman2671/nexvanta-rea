package managementqueue

import (
 "bytes"
 "html/template"
 "strings"
 "testing"
)

func TestRestartReviewViewTemplate(t *testing.T) {
 tmpl, err := template.New("test").Parse(restartReviewHTML)
 if err != nil { t.Fatal(err) }
 current := map[string]any{"State":"evaluated_recently", "Observation":"present_at_evaluation", "Reassessment":"signal_persists", "Stage":"awaiting_reassessment", "Revision":4}
 guidance := map[string]any{"Status":"review_available", "Total":9, "Truncated":true, "Checks":[]map[string]any{{"Revision":3,"Check":"<script>alert(1)</script>"}}}
 model := map[string]any{"Device":"fixture", "Source":"native", "Enabled":true, "RootCause":"unknown", "Current":current, "CurrentCheck":map[string]any{"Check":"Review current evidence"}, "History":map[string]any{"RestartSummary":map[string]any{"Actions":2,"Persistent":1,"NoSignal":1,"LaterPersistent":1},"RestartGuidance":guidance}, "Limitation":"Not a verified diagnosis"}
 render := func() string { t.Helper(); var b bytes.Buffer; if err := tmpl.ExecuteTemplate(&b,"restart-review",model); err != nil {t.Fatal(err)}; return b.String() }
 html := render()
 for _, want := range []string{"Restart investigation","evaluated_recently","Root cause: unknown","Audited actions: 2","Action revision 3","Additional checks omitted","&lt;script&gt;","Not a verified diagnosis"} { if !strings.Contains(html,want) {t.Fatal("missing",want,html)} }
 if strings.Contains(html,"<script>") {t.Fatal("unescaped content")}
 model["Enabled"] = false
 html = render()
 if strings.Contains(html,"evaluated_recently") || strings.Contains(html,"Action revision 3") || !strings.Contains(html,"Current assessment suppressed") || !strings.Contains(html,"Audited actions: 2") {t.Fatal("disabled view",html)}
 model["Enabled"] = true; model["Current"] = nil
 if html = render(); !strings.Contains(html,"No retained incident for this source") {t.Fatal(html)}
}
