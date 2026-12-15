package version

import (
	"runtime/debug"
)

const Module = "github.com/sreallymatt/pterodactyl"

func Version() string {
	return buildInfoVersion()
}

func buildInfoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}

	return info.Main.Version
}
