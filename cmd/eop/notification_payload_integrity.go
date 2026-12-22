package main

// Validate the V1 producer contract before encoding a retained notification.
// These checks do not establish that the underlying diagnostic finding is true.
func notificationPayloadValid(n Notification) bool {
	if !uuidRE.MatchString(n.IncidentID) || n.ID != n.IncidentID+":"+n.Kind || n.CreatedAt.IsZero() || n.EvidenceAt.IsZero() || n.EvidenceAt.After(n.CreatedAt) || (n.Severity != "warning" && n.Severity != "high") {
		return false
	}
	transition := n.Kind == "opened" || (n.Kind == "severity_increased" && n.Severity == "high")
	switch n.Rule {
	case "":
		if !uuidRE.MatchString(n.DeviceID) || (n.Source != performanceWindows && n.Source != sourceFixture) || n.UsageBP < 0 || n.UsageBP > 10000 {
			return false
		}
		switch n.Kind {
		case "opened", "severity_increased":
			return (n.ForecastStatus == "threshold_reached" && n.UsageBP >= capacityThreshold && n.Severity == "high") || (n.Kind == "opened" && n.ForecastStatus == "projected_threshold" && n.UsageBP < capacityThreshold && n.Severity == "warning")
		case "warning_cleared":
			return n.UsageBP <= recoveryThreshold && (n.ForecastStatus == "outside_warning_horizon" || n.ForecastStatus == "no_rising_trend")
		}
	case "REL-002":
		return uuidRE.MatchString(n.DeviceID) && n.Kind == "opened" && n.Severity == "high" && (n.Source == sourceWindows || n.Source == sourceFixture)
	case "REL-003":
		return uuidRE.MatchString(n.DeviceID) && n.Kind == "opened" && n.Severity == "warning" && (n.Source == sourceApplication || n.Source == sourceFixture)
	case fleetIncidentRule:
		return transition && n.DeviceID == "" && (n.Source == sourceApplication || n.Source == sourceFixture) && n.FleetAffected >= fleetMinDevices && ((n.Severity == "high" && n.FleetAffected >= fleetHighDevices) || (n.Severity == "warning" && n.FleetAffected < fleetHighDevices))
	case securityIncidentRule:
		return transition && n.DeviceID == "" && validAdvisorySource(n.Source) && advisoryID.MatchString(n.SecurityCVE) && n.SecurityMatched > 0
	case securitySLARule:
		return n.DeviceID == "" && validAdvisorySource(n.Source) && advisoryID.MatchString(n.SecurityCVE) && n.SecuritySLADueAt != nil && !n.SecuritySLADueAt.IsZero() && !n.SecuritySLADueAt.After(n.CreatedAt) && (n.Kind == "sla_ack_overdue" || n.Kind == "sla_assignment_overdue" || n.Kind == "sla_unresolved_overdue")
	}
	return false
}
