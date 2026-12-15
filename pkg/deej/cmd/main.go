package main

import (
	"flag"
	"fmt"
	"github.com/omriharel/deej/pkg/deej"
	"github.com/omriharel/deej/pkg/deej/settingsui"
	"github.com/omriharel/deej/pkg/deej/util"
	"os"
	"path/filepath"
)

var gitCommit, versionTag, buildType string

func crashVersion(version, commit string) string {
	if commit == "" || version == commit || version == "dev-"+commit {
		return version
	}
	if version == "" {
		return commit
	}
	return version + "-" + commit
}

func main() {
	var verbose, settingsOnly, background, checkConfig bool
	var configFile string
	flag.BoolVar(&verbose, "verbose", false, "show verbose logs")
	flag.BoolVar(&verbose, "v", false, "show verbose logs")
	flag.BoolVar(&settingsOnly, "settings", false, "open the interface without starting another mixer")
	flag.BoolVar(&background, "background", false, "run in the tray without opening the interface")
	flag.BoolVar(&checkConfig, "check-config", false, "validate configuration and exit")
	flag.StringVar(&configFile, "config", "", "path to config.yaml (defaults beside the executable)")
	flag.Parse()
	// Until we know the config directory and hold the role lock, opening
	// a crash log could prune reports belonging to a running instance.
	startupFailure := func(err error) {
		fmt.Fprintln(os.Stderr, err)
		if !checkConfig && !background {
			settingsui.ReportError(err)
		}
		os.Exit(1)
	}
	exe, err := os.Executable()
	if err != nil {
		startupFailure(fmt.Errorf("locate Deej executable: %w", err))
	}
	filename := filepath.Join(filepath.Dir(exe), "config.yaml")
	if configFile != "" {
		filename, err = filepath.Abs(configFile)
		if err != nil {
			startupFailure(fmt.Errorf("resolve config path: %w", err))
		}
	}
	if filepath.Base(filename) != "config.yaml" {
		startupFailure(fmt.Errorf("config filename must be config.yaml"))
	}
	if err = os.Chdir(filepath.Dir(filename)); err != nil {
		startupFailure(fmt.Errorf("open config directory: %w", err))
	}
	if checkConfig {
		if _, err = deej.ReadSettings(filename); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Configuration valid")
		return
	}
	version := versionTag
	if version == "" {
		version = gitCommit
	}
	if version == "" {
		version = "development"
	}
	if settingsOnly {
		if err = settingsui.Show(filename, exe, version); err != nil {
			settingsui.ReportError(err)
		}
		return
	}
	cleanup, err := util.AcquireInstance(filepath.Dir(filename))
	if err != nil {
		if util.InstanceAlreadyRunning(err) {
			if !background {
				if err = deej.OpenSettings(filename); err != nil {
					settingsui.ReportError(err)
				}
			}
		} else {
			settingsui.ReportError(err)
		}
		return
	}
	defer cleanup()
	crashErr := util.StartCrashLog(filepath.Dir(filename), "mixer", crashVersion(version, gitCommit))
	logger, err := deej.NewLogger(buildType)
	if err != nil {
		panic(err)
	}
	if crashErr != nil {
		logger.Warnw("Crash logging unavailable", "error", crashErr)
	}
	logger.Infow("Version info", "gitCommit", gitCommit, "versionTag", versionTag, "buildType", buildType)
	d, err := deej.NewDeej(logger, verbose)
	if err != nil {
		logger.Fatalw("Create mixer", "error", err)
	}
	d.SetVersion(version)
	d.SetOpenSettingsOnStart(!background)
	if err = d.Initialize(); err != nil {
		logger.Fatalw("Initialize mixer", "error", err)
	}
}
