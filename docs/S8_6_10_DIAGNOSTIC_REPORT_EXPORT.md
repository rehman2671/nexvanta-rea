# S8.6.10 — Authorized diagnostic report export (candidate)

Stacked on PR #79, parent 302554100049e86394b4b4621cb609df5edb6424. Prior Actions 49180064956 failed; full regression acceptance remains blocked. Main remains S8.6.2.

Adds read-only GET /lab/unified-diagnostics-export/{id}, using the existing admin-authenticated device reader, and a download link in the existing lab report. JSON attachment envelope nexvanta-diagnostics-export.1 contains the existing unified report, including consolidated restart summary and limitations; no extra raw telemetry or permissions. Fixed filename, no-store, nosniff. Response size capped at 4 MiB after serialization, including newline; serialization error/oversize returns 500 without attachment. This is a response-size limit, not a memory bound. Exported data is sensitive; download storage/sharing remains operator responsibility. Lab only; not tenant-facing production export, signed report, PDF, or new database schema.

Local Go 1.23.2 Linux isolated harness using a minimal matching UnifiedDiagnosticReport type: GO111MODULE=off go test -count=1 -v . passed TestDiagnosticExportWriter (0.023s package duration), including JSON round trip, response headers and oversized rejection. Tested source blob 68cf619bca3b408d437f859a17f71ffc0a708384, test blob 1319e5195fda0a8e0e267ec45346dec3a3df7ca7. Actual HTTP authorization/integration test added; not run locally. Full CI pending. Schema 18 unchanged; production NO-GO.

Exact CI run 49372997969 failed. S8.6.11 candidate stacked; acceptance remains blocked.
