package sys

// DeviceInfo holds macOS device locality settings.
type DeviceInfo struct {
	Languages     string
	Locale        string
	InputSources  string
	ComputerName  string
	HostName      string
	LocalHostName string
}
