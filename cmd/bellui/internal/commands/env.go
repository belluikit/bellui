package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/lucor/goinfo"
	"github.com/lucor/goinfo/format"
	"github.com/lucor/goinfo/report"
	"github.com/urfave/cli/v2"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/toolkit"
)

// Env returns the env command
func Env() *cli.Command {
	return &cli.Command{
		Name:    "env",
		Aliases: []string{"e"},
		Usage:   "Prints the Bellui module and environment information",
		Action: func(_ *cli.Context) error {
			workDir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("could not get the path for the current working dir: %v", err)
			}

			workDir, err = lookupDirWithGoMod(workDir)
			if err != nil {
				return fmt.Errorf("failed to find go.mod: %v", err)
			}

			reporters := []goinfo.Reporter{
				&belluiReport{GoMod: &report.GoMod{WorkDir: workDir, Module: belluiIn(workDir)}},
				&report.GoVersion{},
				&report.GoEnv{Filter: []string{"GOOS", "GOARCH", "CGO_ENABLED", "GO111MODULE"}},
				&report.OS{},
			}

			err = goinfo.Write(os.Stdout, reporters, &format.Text{})
			if err != nil {
				return err
			}

			return nil
		},
	}
}

// belluiReport defines a custom report for bellui
type belluiReport struct {
	*report.GoMod
}

// Info returns the collected info
func (r *belluiReport) Info() (goinfo.Info, error) {
	info, err := r.GoMod.Info()
	if err != nil {
		return info, err
	}
	// remove info for the report
	delete(info, "module")

	binfo, ok := debug.ReadBuildInfo()
	if !ok {
		info["cli_version"] = "could not retrieve version information (ensure module support is activated and build again)"
	} else {
		info["cli_version"] = binfo.Main.Version
	}

	return info, nil
}

// belluiIn returns the module path of the bellui that the module at or above
// dir uses, and this command's own when there is no such module.
func belluiIn(dir string) string {
	root, err := lookupDirWithGoMod(dir)
	if err != nil {
		return toolkit.Default
	}
	goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return toolkit.Default
	}
	return toolkit.UsedBy(goMod)
}

// lookupDirWithGoMod takes a directory and checks for a go.mod file, traverses back towards the root,
// and returns the first directory with a match
func lookupDirWithGoMod(workDir string) (string, error) {
	for {
		fi, err := os.Stat(filepath.Join(workDir, "go.mod"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if fi != nil {
			break
		}
		parentDir := filepath.Dir(workDir)
		if parentDir == workDir {
			return "", os.ErrNotExist
		}
		workDir = parentDir
	}
	return workDir, nil
}
