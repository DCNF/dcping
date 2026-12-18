package version

import "runtime/debug"

const Name = "dcping"

var (
	Version = ""
	Commit  = ""
	Date    = ""
)

func init() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		if Version == "" {
			Version = "devel"
		}
		return
	}
	if Version == "" || Version == "devel" {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			Version = v
		} else {
			Version = "devel"
		}
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			if Commit == "" {
				Commit = s.Value
			}
		case "vcs.time":
			if Date == "" {
				Date = s.Value
			}
		}
	}
}
