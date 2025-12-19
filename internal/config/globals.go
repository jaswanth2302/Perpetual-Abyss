package config

import (
	"runtime/debug"
)


const Title = "HellPot"

var Version = "dev"

func init() {
	if Version != "dev" {
		return
	}
	binInfo := make(map[string]string)
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	for _, v := range info.Settings {
		binInfo[v.Key] = v.Value
	}
	if gitrev, ok := binInfo["vcs.revision"]; ok {
		Version = gitrev[:7]
	}
}

var (
	
	BannerOnly = false
	
	GenConfig = false
	
	NoColor bool
	
	DockerLogging bool
	
	MakeRobots bool
	
	CatchAll bool
	
	ConsoleTimeFormat string
)


var (
	
	HTTPBind string
	
	HTTPPort string
	
	HeaderName string

	
	Paths []string

	
	UseUnixSocket bool

	
	UnixSocketPath        = ""
	UnixSocketPermissions uint32

	
	UseragentBlacklistMatchers []string
)

var (
	RestrictConcurrency bool
	MaxWorkers          int
)

var (
	
	FakeServerName string
)
