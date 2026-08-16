package version

// Values can be overridden at link time:
//
//	go build -ldflags "-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Version=1.1.0"
var (
	Version = "1.1.0"
	Commit  = "none"
	Date    = "unknown"
)

// String returns a short human-readable version line.
func String() string {
	return "hozon " + Version
}

// Detail returns version with build metadata.
func Detail() string {
	return "hozon " + Version + " (" + Commit + ", built " + Date + ")"
}
