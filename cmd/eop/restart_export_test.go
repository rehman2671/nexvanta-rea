package main

import (
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestDiagnosticExportWriter(t *testing.T) {
 report := UnifiedDiagnosticReport{DeviceID:"test-device", RootCause:"unknown", Status:"evidence_unavailable"}
 w := httptest.NewRecorder()
 writeDiagnosticExport(w,report)
 if w.Code!=200 || w.Header().Get("Cache-Control")!="no-store" || w.Header().Get("X-Content-Type-Options")!="nosniff" || w.Header().Get("Content-Type")!="application/json; charset=utf-8" || w.Header().Get("Content-Disposition")!=`attachment; filename="nexvanta-diagnostics.json"` {t.Fatal(w.Code,w.Header())}
 var out DiagnosticExport
 if err:=json.Unmarshal(w.Body.Bytes(),&out);err!=nil||out.Version!="nexvanta-diagnostics-export.1"||out.Report.DeviceID!=report.DeviceID||out.Report.RootCause!="unknown"||out.Report.Status!=report.Status{t.Fatal(err,out)}
 w=httptest.NewRecorder()
 report.Limitation=strings.Repeat("x",diagnosticExportLimit)
 writeDiagnosticExport(w,report)
 if w.Code!=500||w.Header().Get("Content-Disposition")!=""||w.Header().Get("Cache-Control")!="no-store"||w.Body.Len()>100 {t.Fatal(w.Code,w.Header(),w.Body.Len())}
}
