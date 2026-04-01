package version

import "fmt"

//nolint:gochecknoglobals
var (
	version = "development"
	commit  = "none"
	date    = "unknown"
)

// Version holds the build-time metadata stamped into the binary by the build
// system.
type Version struct {
	Version string
	Commit  string
	Date    string
}

// String returns a human-readable representation of the [version], [commit],
// and [date].
func (v Version) String() string {
	return fmt.Sprintf("version %s, commit %s, built at %s.", v.Version, v.Commit, v.Date)
}

// Get returns the [Version] populated from build-time linker flags.
func Get() Version {
	return Version{
		Version: version,
		Commit:  commit,
		Date:    date,
	}
}
