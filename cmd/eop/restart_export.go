package main

import (
 "encoding/json"
 "net/http"
	"time"
)

const diagnosticExportLimit = 4 * 1024 * 1024

type DiagnosticExport struct {
 Version string `json:"version"`
 Report UnifiedDiagnosticReport `json:"report"`
}

// Render completely before writing headers: an oversized or invalid report
// must not look like a successful partial attachment.
func writeDiagnosticExport(w http.ResponseWriter, report UnifiedDiagnosticReport) {
 w.Header().Set("Cache-Control", "no-store")
 w.Header().Set("X-Content-Type-Options", "nosniff")
 data, err := json.Marshal(DiagnosticExport{Version:"nexvanta-diagnostics-export.1", Report:report})
 if err != nil || len(data)+1 > diagnosticExportLimit {
  http.Error(w, "diagnostic export unavailable", http.StatusInternalServerError)
  return
 }
 w.Header().Set("Content-Type", "application/json; charset=utf-8")
 w.Header().Set("Content-Disposition", `attachment; filename="nexvanta-diagnostics.json"`)
 w.WriteHeader(http.StatusOK)
 _, _ = w.Write(append(data, '\n'))
}

func (a *app) exportUnifiedDiagnostics(w http.ResponseWriter, r *http.Request) {
	if report, ok := a.readUnifiedDiagnostics(w, r); ok {
		writeDiagnosticExport(w, report)
	}
}
