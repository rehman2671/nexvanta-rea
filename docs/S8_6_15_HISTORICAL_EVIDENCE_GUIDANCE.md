# S8.6.15 — Historical evidence-guided recommendations (candidate)

Base: 3ddf6ea1d473f278283f3fcb6847815d2f1cec0e on open PR #79. Prior Actions 49379495603 failed; main remains S8.6.2 and acceptance is blocked.

Adds per-code historical_evidence_checks to matched-case JSON and HTML. Uses all eligible retained outcome counts before the ten-detail cap. Generates fixed human-review evidence requests for selected post-action failure, unverified quiet observation, stale recovery observation, or missing outcome evidence. Validates nonnegative counts against the total with overflow-safe subtraction; zero matches or inconsistent counts yield no guidance. No success-rate estimation, treatment/repair ranking, automatic actions, new data access or schema changes.

Actual local Go 1.23.2 Linux isolated harness: GO111MODULE=off go test -race -count=1 -v . passed TestMatchRestartCases and TestRestartHistoricalChecks (1.035s package duration). Uses exact prior match source/test (base blobs verified) and minimal matching types. Covers 13 eligible matches/10 details, per-category counts, no matches, one-category and six invalid/empty partition inputs. Tested blobs: match 25fc59e188bc9d3772de96896d0552e0cd73812b, match test 9dcf499d170b052961df3bdb9a792c363d06f410, checks c6179ed9b1ca9324cc3b490bb0fb16b99bff315c, checks test fa74b2b68ff65735622dc6af5215a8cc087bcadc. Full application and HTML integration not executed locally; full CI remains required. Schema 18 unchanged; production NO-GO.

Exact CI run 49383642405 failed. S8.6.16 candidate adds investigation evidence checklist; acceptance blocked.
