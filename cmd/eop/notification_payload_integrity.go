package main

import (
	"strconv"
	"strings"
	"time"

	"eop.local/s1lab/internal/diagnosticsession"
)

// notificationPayloadValid verifies the retained V1 producer contract. It
// prevents malformed state from being sent; it does not prove the underlying
// incident or diagnostic observation is true.
func notificationPayloadValid(n Notification) bool {
	if n.ID == "" || n.IncidentID == "" || n.CreatedAt.IsZero() || n.EvidenceAt.IsZero() ||
		n.EvidenceAt.After(n.CreatedAt) || (n.Severity != "warning" && n.Severity != "high") {
		return false
	}
	transition := n.Kind == "opened" || (n.Kind == "severity_increased" && n.Severity == "high")
	noOtherDue := func(allowed string) bool {
		return (allowed == "case") == (n.CaseSLADueAt != nil) &&
			(allowed == "hardware") == (n.HardwareSLADueAt != nil) &&
			(allowed == "platform") == (n.PlatformPreventiveDueAt != nil) &&
			(allowed == "security") == (n.SecuritySLADueAt != nil)
	}
	validDue := func(p *time.Time) bool { return p != nil && !p.IsZero() && !p.After(n.CreatedAt) }
	validID := n.ID == n.IncidentID+":"+n.Kind
	switch n.Rule {
	case "":
		if !validID || !noOtherDue("") || !uuidRE.MatchString(n.DeviceID) ||
			(n.Source != performanceWindows && n.Source != sourceFixture) || n.UsageBP < 0 || n.UsageBP > 10000 {
			return false
		}
		switch n.Kind {
		case "opened", "severity_increased":
			return (n.ForecastStatus == "threshold_reached" && n.UsageBP >= capacityThreshold && n.Severity == "high") ||
				(n.Kind == "opened" && n.ForecastStatus == "projected_threshold" && n.UsageBP < capacityThreshold && n.Severity == "warning")
		case "warning_cleared":
			return n.UsageBP <= recoveryThreshold && (n.ForecastStatus == "outside_warning_horizon" || n.ForecastStatus == "no_rising_trend")
		}
	case "REL-002":
		return validID && noOtherDue("") && uuidRE.MatchString(n.DeviceID) && n.Kind == "opened" &&
			n.Severity == "high" && (n.Source == sourceWindows || n.Source == sourceFixture)
	case "REL-003":
		return validID && noOtherDue("") && uuidRE.MatchString(n.DeviceID) && n.Kind == "opened" &&
			n.Severity == "warning" && (n.Source == sourceApplication || n.Source == sourceFixture)
	case fleetIncidentRule:
		return validID && noOtherDue("") && transition && n.DeviceID == "" &&
			(n.Source == sourceApplication || n.Source == sourceFixture) && n.FleetAffected >= fleetMinDevices &&
			((n.Severity == "high" && n.FleetAffected >= fleetHighDevices) ||
				(n.Severity == "warning" && n.FleetAffected < fleetHighDevices))
	case securityIncidentRule:
		return validID && noOtherDue("") && transition && n.DeviceID == "" &&
			validAdvisorySource(n.Source) && advisoryID.MatchString(n.SecurityCVE) && n.SecurityMatched > 0
	case securitySLARule:
		if !validID || !noOtherDue("security") || n.DeviceID != "" || !validAdvisorySource(n.Source) ||
			!advisoryID.MatchString(n.SecurityCVE) || !validDue(n.SecuritySLADueAt) {
			return false
		}
		switch n.Kind {
		case "sla_ack_overdue", "sla_assignment_overdue", "sla_unresolved_overdue":
			return true
		}
	case caseSLARule:
		if n.ID != n.IncidentID+":"+strings.TrimSuffix(n.Kind, "_overdue") || !noOtherDue("case") || n.DeviceID != "" ||
			!canonicalNotificationID(n.IncidentID, "diagnostic-case-") ||
			!caseNotificationSource(n.Source) || !validDue(n.CaseSLADueAt) {
			return false
		}
		switch n.Kind {
		case "ownership_overdue", "capture_overdue", "assessment_overdue":
			return true
		}
	case platformPreventiveRule:
		return n.ID == n.IncidentID+":overdue" && noOtherDue("platform") && canonicalNotificationID(n.IncidentID, "platform-preventive:") &&
			n.DeviceID == "" && validNotificationComponent(n.Source) && n.Kind == "maintenance_overdue" &&
			n.Severity == "high" && validDue(n.PlatformPreventiveDueAt)
	default:
		if isHardwareSLARule(n.Kind) && isHardwareOpeningRule(n.Rule) {
			return validID && noOtherDue("hardware") && uuidRE.MatchString(n.IncidentID) &&
				uuidRE.MatchString(n.DeviceID) && (n.Source == "native" || n.Source == "synthetic") &&
				validDue(n.HardwareSLADueAt)
		}
		if isHardwareOpeningRule(n.Rule) {
			return n.ID == hardwareOpeningID(n.IncidentID) && noOtherDue("") &&
				uuidRE.MatchString(n.IncidentID) && uuidRE.MatchString(n.DeviceID) &&
				(n.Source == "native" || n.Source == "synthetic") && n.Kind == "opened"
		}
	}
	return false
}

func canonicalNotificationID(value, prefix string) bool {
	if !strings.HasPrefix(value, prefix) {
		return false
	}
	suffix := strings.TrimPrefix(value, prefix)
	n, err := strconv.ParseUint(suffix, 10, 64)
	return err == nil && n > 0 && strconv.FormatUint(n, 10) == suffix
}

func validNotificationComponent(s string) bool {
	if len(s) == 0 || len(s) > 64 || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return !strings.Contains(s, "..")
}

func caseNotificationSource(s string) bool {
	_, ok := diagnosticsession.Question(s)
	return ok && s != "all"
}

func isHardwareSLARule(kind string) bool {
	switch kind {
	case "hardware_ack_overdue", "hardware_assignment_overdue", "hardware_investigation_overdue":
		return true
	}
	return false
}

// Enqueue retries with the same idempotency key may refresh CreatedAt, but may
// never change the event or its source evidence.
func sameNotificationEvent(a, b Notification) bool {
	equalTimePtr := func(x, y *time.Time) bool {
		if (x == nil) != (y == nil) { return false }
		return x == nil || x.Equal(*y)
	}
	return a.ID == b.ID && a.IncidentID == b.IncidentID && a.DeviceID == b.DeviceID &&
		a.Source == b.Source && a.Kind == b.Kind && a.Severity == b.Severity &&
		a.UsageBP == b.UsageBP && a.ForecastStatus == b.ForecastStatus &&
		a.EvidenceAt.Equal(b.EvidenceAt) && a.Rule == b.Rule &&
		a.SecurityCVE == b.SecurityCVE && a.SecurityMatched == b.SecurityMatched &&
		a.FleetAffected == b.FleetAffected &&
		equalTimePtr(a.SecuritySLADueAt, b.SecuritySLADueAt) &&
		equalTimePtr(a.CaseSLADueAt, b.CaseSLADueAt) &&
		equalTimePtr(a.HardwareSLADueAt, b.HardwareSLADueAt) &&
		equalTimePtr(a.PlatformPreventiveDueAt, b.PlatformPreventiveDueAt)
}
