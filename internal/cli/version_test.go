package cli

import (
	"runtime/debug"
	"testing"
)

func TestBuildVersion(t *testing.T) {
	for _, tag := range []string{"v0.4.6-preview.1", "v0.4.4-preview.1", "v0.4.3-preview.1", "v0.4.3-rc.2", "v0.4.3", "v0.4.3-0.20261103042116-77419ec0a2d2"} {
		info := &debug.BuildInfo{Main: debug.Module{Path: "github.com/NARUBROWN/spine-cli", Version: tag}}
		if got := versionFromBuildInfo(info, true); got != tag[1:] {
			t.Errorf("installed %s reports %s", tag, got)
		}
	}
	for _, tag := range []string{"", "(devel)", "preview", "--help"} {
		info := &debug.BuildInfo{Main: debug.Module{Path: "github.com/NARUBROWN/spine-cli", Version: tag}}
		if got := versionFromBuildInfo(info, true); got != developmentVersion {
			t.Errorf("local build %q reports %s", tag, got)
		}
	}
	if got := versionFromBuildInfo(nil, false); got != developmentVersion {
		t.Fatal(got)
	}
	info := &debug.BuildInfo{Main: debug.Module{Path: "example.com/other", Version: "v1.0.0"}}
	if got := versionFromBuildInfo(info, true); got != developmentVersion {
		t.Fatal(got)
	}
}

func TestDependencyChannelForInstalledVersion(t *testing.T) {
	for version, want := range map[string]string{
		"0.4.6-preview.5": "preview", "0.4.6-rc.2": "rc", "0.4.6": "main",
		"0.4.6-dev": "preview", "0.4.6-rc.1.0.20261214000000-aaaaaaaaaaaa": "preview",
	} {
		if got := dependencyChannelForVersion(version); got != want {
			t.Errorf("%s: got %s, want %s", version, got, want)
		}
	}
	original := defaultDependencyChannel
	defer func() { defaultDependencyChannel = original }()
	for _, channel := range []string{"preview", "rc", "main"} {
		defaultDependencyChannel = channel
		args := []string{"shop", "--module", "example.com/shop"}
		opts, err := parseNewOptions(args)
		if err != nil || opts.DependencyChannel != channel {
			t.Fatalf("%s: %v %v", channel, opts, err)
		}
		opts, err = parseNewOptions(append(args, "--channel", "preview"))
		if err != nil || opts.DependencyChannel != "preview" {
			t.Fatalf("override: %v %v", opts, err)
		}
	}
}
