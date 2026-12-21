package telemetry

import (
 "bytes"
 "encoding/json"
 "errors"
 "io"
 "regexp"
 "strings"
 "time"
)

const eventLimit=100
const driverLimit=200
const softwareLimit=100
const sourceWindows="windows_system_snapshot"
const sourceApplication="windows_application_snapshot"
const inventoryWindows="windows_inventory_snapshot"
const driverWindows="windows_pnp_driver_snapshot"
const softwareWindows="windows_machine_software_snapshot"
const sourceFixture=SourceFixture

type ReliabilityEvent struct {
	Provider  string    `json:"provider"`
	EventID   int       `json:"event_id"`
	RecordID  uint64    `json:"record_id"`
	At        time.Time `json:"at"`
	Bugcheck  *uint32   `json:"bugcheck,omitempty"`
	App       string    `json:"app,omitempty"`
	Module    string    `json:"module,omitempty"`
	Exception string    `json:"exception,omitempty"`
}

// Require exact nested fields and reject duplicates/null before typed decoding.
func (e *ReliabilityEvent) UnmarshalJSON(raw []byte) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	t, err := d.Token()
	if err != nil || t != json.Delim('{') {
		return errors.New("event object required")
	}
	seen := map[string]bool{}
	for d.More() {
		t, err = d.Token()
		k, ok := t.(string)
		if err != nil || !ok || seen[k] {
			return errors.New("duplicate or invalid event field")
		}
		switch k {
		case "provider", "event_id", "record_id", "at", "bugcheck", "app", "module", "exception":
		default:
			return errors.New("unknown event field")
		}
		seen[k] = true
		var value json.RawMessage
		if d.Decode(&value) != nil || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return errors.New("null or invalid event field")
		}
	}
	if _, err = d.Token(); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("trailing event data")
	}
	for _, k := range []string{"provider", "event_id", "record_id", "at"} {
		if !seen[k] {
			return errors.New("required event field missing")
		}
	}
	type plain ReliabilityEvent
	var v plain
	if err = json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*e = ReliabilityEvent(v)
	return nil
}

func eventKind(p string, id int) string {
	switch {
	case p == "Microsoft-Windows-WHEA-Logger" && (id == 17 || id == 18 || id == 19):
		return "hardware_error_marker"
	case (p == "disk" || p == "Disk") && (id == 7 || id == 51 || id == 153):
		return "storage_error_marker"
	case p == "Microsoft-Windows-Kernel-Power" && id == 41:
		return "unclean_marker"
	case p == "EventLog" && id == 6008:
		return "unclean_shutdown_marker"
	case p == "User32" && id == 1074:
		return "initiated_marker"
	case p == "Microsoft-Windows-WER-SystemErrorReporting" && id == 1001:
		return "bugcheck_marker"
	case p == "Microsoft-Windows-WindowsUpdateClient" && id == 19:
		return "update_marker"
	case p == "Microsoft-Windows-Kernel-General" && id == 12:
		return "boot_marker"
	}
	return ""
}
var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,79}$`)
var exceptionRE = regexp.MustCompile(`^[0-9a-f]{8}$`)

func safeName(s string) bool { return nameRE.MatchString(s) && !strings.Contains(s, "..") }
func applicationKind(p string, id int) string {
	switch {
	case p == "Application Error" && id == 1000:
		return "crash_marker"
	case p == "Windows Error Reporting" && id == 1001:
		return "wer_marker"
	case p == "Application Hang" && id == 1002:
		return "hang_marker"
	}
	return ""
}

var driverINF = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,59}\.inf$`)
var driverVersion = regexp.MustCompile(`^[0-9]{1,10}(\.[0-9]{1,10}){1,3}$`)

type DriverTuple struct {
	INF     string `json:"inf"`
	Version string `json:"version"`
}

func (v *DriverTuple) UnmarshalJSON(b []byte) error {
	d := json.NewDecoder(bytes.NewReader(b))
	x, e := d.Token()
	if e != nil || x != json.Delim('{') {
		return errors.New("driver object required")
	}
	seen := map[string]bool{}
	var out DriverTuple
	for d.More() {
		k, e := d.Token()
		s, ok := k.(string)
		if e != nil || !ok || seen[s] {
			return errors.New("invalid driver field")
		}
		seen[s] = true
		var raw json.RawMessage
		if d.Decode(&raw) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errors.New("invalid driver value")
		}
		switch s {
		case "inf":
			e = json.Unmarshal(raw, &out.INF)
		case "version":
			e = json.Unmarshal(raw, &out.Version)
		default:
			return errors.New("unknown driver field")
		}
		if e != nil {
			return e
		}
	}
	if _, e = d.Token(); e != nil || len(seen) != 2 || d.Decode(new(any)) != io.EOF {
		return errors.New("incomplete driver object")
	}
	*v = out
	return nil
}

var softwareLabel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()+,&-]{0,79}$`)
var softwareVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()+-]{0,39}$`)

type SoftwareTuple struct {
	Name      string `json:"name"`
	Publisher string `json:"publisher"`
	Version   string `json:"version"`
}

func (v *SoftwareTuple) UnmarshalJSON(b []byte) error {
	d := json.NewDecoder(bytes.NewReader(b))
	x, e := d.Token()
	if e != nil || x != json.Delim('{') {
		return errors.New("software object required")
	}
	seen := map[string]bool{}
	var out SoftwareTuple
	for d.More() {
		k, e := d.Token()
		s, ok := k.(string)
		if e != nil || !ok || seen[s] {
			return errors.New("invalid software field")
		}
		seen[s] = true
		var raw json.RawMessage
		if d.Decode(&raw) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errors.New("invalid software value")
		}
		switch s {
		case "name":
			e = json.Unmarshal(raw, &out.Name)
		case "publisher":
			e = json.Unmarshal(raw, &out.Publisher)
		case "version":
			e = json.Unmarshal(raw, &out.Version)
		default:
			return errors.New("unknown software field")
		}
		if e != nil {
			return e
		}
	}
	if _, e = d.Token(); e != nil || len(seen) != 3 || d.Decode(new(any)) != io.EOF {
		return errors.New("incomplete software object")
	}
	*v = out
	return nil
}

func validDriver(d DriverTuple) bool {
	return driverINF.MatchString(d.INF) && driverVersion.MatchString(d.Version)
}
func validSoftware(d SoftwareTuple) bool {
	return softwareLabel.MatchString(d.Name) && softwareLabel.MatchString(d.Publisher) && softwareVersion.MatchString(d.Version) && strings.TrimSpace(d.Name) == d.Name && strings.TrimSpace(d.Publisher) == d.Publisher && strings.TrimSpace(d.Version) == d.Version
}
type Events struct {Source string `json:"source"`; Events []ReliabilityEvent `json:"events"`; Truncated bool `json:"truncated"`}
type Inventory struct {Source string `json:"source"`; VisibleLogicalCPUs int `json:"process_visible_logical_cpus"`; OSVisibleRAMBytes uint64 `json:"os_visible_ram_bytes"`; OSVolumeCallerTotalBytes uint64 `json:"os_volume_caller_total_bytes"`}
type Drivers struct {Source string `json:"source"`; Complete bool `json:"complete"`; Drivers []DriverTuple `json:"drivers"`}
type Software struct {Source string `json:"source"`; Complete bool `json:"complete"`; Software []SoftwareTuple `json:"software"`}
func ValidateSystem(s Events, collected time.Time) error {
	if (s.Source != sourceWindows && s.Source != sourceFixture) || collected.IsZero() || s.Events == nil || len(s.Events) > eventLimit {
		return errors.New("invalid snapshot envelope")
	}
	seen := map[uint64]bool{}
	for _, e := range s.Events {
		if e.App != "" || e.Module != "" || e.Exception != "" || eventKind(e.Provider, e.EventID) == "" || e.RecordID == 0 || seen[e.RecordID] || e.At.IsZero() || e.At.After(collected.Add(2*time.Minute)) || e.At.Before(collected.Add(-48*time.Hour)) || (e.Bugcheck != nil && eventKind(e.Provider, e.EventID) != "unclean_marker") {
			return errors.New("invalid event metadata")
		}
		seen[e.RecordID] = true
	}
	return nil
}
func ValidateApplication(s Events, collected time.Time) error {
	if (s.Source != sourceApplication && s.Source != sourceFixture) || collected.IsZero() || s.Events == nil || len(s.Events) > eventLimit {
		return errors.New("invalid application snapshot envelope")
	}
	seen := map[uint64]bool{}
	for _, e := range s.Events {
		k := applicationKind(e.Provider, e.EventID)
		if k == "" || e.RecordID == 0 || seen[e.RecordID] || e.At.IsZero() || e.At.After(collected.Add(2*time.Minute)) || e.At.Before(collected.Add(-48*time.Hour)) || e.Bugcheck != nil {
			return errors.New("invalid application event")
		}
		if e.App != "" || e.Module != "" || e.Exception != "" {
			if k != "crash_marker" || !safeName(e.App) || !safeName(e.Module) || !exceptionRE.MatchString(e.Exception) {
				return errors.New("invalid fault signature")
			}
		}
		seen[e.RecordID] = true
	}
	return nil
}
func ValidateInventory(s Inventory, collected time.Time) error {
	if (s.Source != inventoryWindows && s.Source != sourceFixture) || collected.IsZero() || s.VisibleLogicalCPUs < 1 || s.VisibleLogicalCPUs > 65536 || s.OSVisibleRAMBytes == 0 || s.OSVolumeCallerTotalBytes == 0 {
		return errors.New("invalid inventory snapshot")
	}
	return nil
}
func ValidateDrivers(s Drivers, collected time.Time) error {
	if (s.Source != sourceFixture && s.Source != driverWindows) || collected.IsZero() || s.Drivers == nil || len(s.Drivers) > driverLimit || (s.Complete && len(s.Drivers) == 0) {
		return errors.New("invalid driver snapshot")
	}
	seen := map[DriverTuple]bool{}
	for _, d := range s.Drivers {
		if !validDriver(d) || seen[d] {
			return errors.New("invalid driver tuple")
		}
		seen[d] = true
	}
	return nil
}
func ValidateSoftware(s Software, collected time.Time) error {
	if (s.Source != sourceFixture && s.Source != softwareWindows) || collected.IsZero() || s.Software == nil || len(s.Software) > softwareLimit || (s.Complete && len(s.Software) == 0) {
		return errors.New("invalid software snapshot")
	}
	seen := map[SoftwareTuple]bool{}
	for _, d := range s.Software {
		if !validSoftware(d) || seen[d] {
			return errors.New("invalid software tuple")
		}
		seen[d] = true
	}
	return nil
}

// Decode only the exact stream body. Identity and collection time are transport metadata.
func ValidateStream(stream string,b []byte,at time.Time)error{
 if at.IsZero(){return errors.New("missing collection time")}
 switch stream{
 case "heartbeat": _,e:=DecodeHeartbeat(b);return e
 case "performance": _,e:=DecodePerformance(b,at);return e
 case "system": var s Events;if !exact(b,"source","events","truncated") || json.Unmarshal(b,&s)!=nil{return errors.New("invalid stream payload")};return ValidateSystem(s,at)
 case "application": var s Events;if !exact(b,"source","events","truncated") || json.Unmarshal(b,&s)!=nil{return errors.New("invalid stream payload")};return ValidateApplication(s,at)
 case "inventory": var s Inventory;if !exact(b,"source","process_visible_logical_cpus","os_visible_ram_bytes","os_volume_caller_total_bytes") || json.Unmarshal(b,&s)!=nil{return errors.New("invalid stream payload")};return ValidateInventory(s,at)
 case "drivers": var s Drivers;if !exact(b,"source","complete","drivers") || json.Unmarshal(b,&s)!=nil{return errors.New("invalid stream payload")};return ValidateDrivers(s,at)
 case "software": var s Software;if !exact(b,"source","complete","software") || json.Unmarshal(b,&s)!=nil{return errors.New("invalid stream payload")};return ValidateSoftware(s,at)
 default:return errors.New("unsupported stream")
 }
}
func SupportedStream(s string)bool{switch s{case "heartbeat","performance","system","application","inventory","drivers","software":return true};return false}
