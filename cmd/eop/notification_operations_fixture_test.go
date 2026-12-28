package main

import "time"

// payloadCapacityNotice builds a current producer-valid capacity notice for
// notification operations tests. The fixture deliberately uses the same
// retained Notification contract as the live producer.
func payloadCapacityNotice(incident, kind string, now time.Time) Notification {
	return Notification{
		ID: incident + ":" + kind, IncidentID: incident, DeviceID: uuid(),
		Source: sourceFixture, Kind: kind, Severity: "high", UsageBP: 9700,
		ForecastStatus: "threshold_reached", EvidenceAt: now.Add(-time.Minute),
		CreatedAt: now, Status: "pending", NextAttempt: now,
	}
}
