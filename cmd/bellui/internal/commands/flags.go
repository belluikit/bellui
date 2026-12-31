package commands

import (
	"fmt"
	"strings"

	"github.com/urfave/cli/v2"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/mobile"
)

type keyValueFlag struct {
	m map[string]string
}

func (k *keyValueFlag) Set(value string) error {
	if k.m == nil {
		k.m = make(map[string]string)
	}
	parts := strings.Split(value, "=")

	if len(parts) < 2 {
		return fmt.Errorf("expected format: key=value, got %s", value)
	}

	k.m[parts[0]] = strings.Join(parts[1:], "=")
	return nil
}

func (k *keyValueFlag) String() string {
	result := ""

	for key, value := range k.m {
		if result == "" {
			result = "\"" + key + "=" + value + "\""
		} else {
			result = result + ", \"" + key + "=" + value + "\""
		}
	}

	return result
}

var stringFlags = map[string]func(*string) cli.Flag{
	"app-version": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "app-version",
			Aliases:     []string{"appVersion"},
			Usage:       "set version number in the form x, x.y or x.y.z semantic version",
			Destination: dst,
		}
	},
	"category": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "category",
			Usage:       "macos: category of the app for store listing",
			Destination: dst,
		}
	},
	"certificate": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "certificate",
			Aliases:     []string{"cert"},
			Usage:       "ios/macos/windows: name of the certificate to sign the build. ios also takes the certificate's SHA-1, and an ios release with -profile picks the identity the profile allows",
			Destination: dst,
		}
	},
	"developer": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "developer",
			Aliases:     []string{"dev"},
			Usage:       "windows: the developer identity for your Microsoft store account",
			Destination: dst,
		}
	},
	"executable": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "executable",
			Aliases:     []string{"exe"},
			Usage:       "set path to executable",
			DefaultText: "current directory main binary",
			Destination: dst,
		}
	},
	"icon": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "icon",
			Usage:       "set name of the application icon file",
			Destination: dst,
		}
	},
	"dst": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "dst",
			Aliases:     []string{"installDir"},
			Usage:       "specify install destination, instead of the OS default",
			Destination: dst,
		}
	},
	"key-name": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "key-name",
			Aliases:     []string{"keyName"},
			Usage:       "android: alias for the signer's private key, which is needed when reading a .keystore file",
			Destination: dst,
		}
	},
	"key-pass": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "key-pass",
			Aliases:     []string{"keyPass"},
			Usage:       "android: password for the signer's private key, which is needed if the private key is password-protected",
			DefaultText: "read from stdin",
			Destination: dst,
		}
	},
	"android-format": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name: "android-format",
			Usage: "android: what to release, \"aab\" (a Google Play bundle, signed with jarsigner) or " +
				"\"apk\" (an .apk signed with apksigner, for sideloading, F-Droid or enterprise distribution)",
			DefaultText: androidFormatAAB,
			Destination: dst,
		}
	},
	"keystore": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "keystore",
			Aliases:     []string{"key-store", "keyStore"},
			Usage:       "android: location of .keystore file containing signing information",
			Destination: dst,
		}
	},
	"keystore-pass": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "keystore-pass",
			Aliases:     []string{"key-store-pass", "keyStorePass"},
			Usage:       "android: password for the .keystore file",
			DefaultText: "read from stdin",
			Destination: dst,
		}
	},
	"name": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "name",
			Usage:       "set name of the application",
			DefaultText: "executable file name",
			Destination: dst,
		}
	},
	"output": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "output",
			Aliases:     []string{"o"},
			Usage:       "specify name for the output file",
			DefaultText: "based on current directory",
			Destination: dst,
		}
	},
	"password": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "password",
			Aliases:     []string{"pass"},
			Usage:       "windows: password for the certificate used to sign the build",
			Destination: dst,
		}
	},
	"profile": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "profile",
			Usage:       "ios/macos: name of the provisioning profile for this build. Leave empty (the default) to use automatic signing for the certificate's team.",
			Destination: dst,
		}
	},
	"src": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "src",
			Aliases:     []string{"source-dir"},
			Usage:       "set directory to package, if executable is not set",
			Destination: dst,
		}
	},
	"tags": func(dst *string) cli.Flag {
		return &cli.StringFlag{
			Name:        "tags",
			Usage:       "set comma-separated list of build tags",
			Destination: dst,
		}
	},
}

// The --app-id usage of each command that takes one. The commands use the id
// for different targets, so one shared text named targets a command refuses:
// install's said darwin and windows (#1390).
const (
	appIDUsagePackage = "set app-id in reversed domain notation for android, darwin, and windows targets, or a valid provisioning profile for ios"
	appIDUsageInstall = "set app-id in reversed domain notation for android and iossimulator targets, or a valid provisioning profile for ios"
	appIDUsageInit    = "set app-id in reversed domain notation, written to manifest.pxf (default: made from the module path)"
)

// appIDFlag is a command's --app-id flag (aliases --id and --appID), with
// that command's usage.
func appIDFlag(dst *string, usage string) cli.Flag {
	return &cli.StringFlag{
		Name:        "app-id",
		Aliases:     []string{"id", "appID"},
		Usage:       usage,
		Destination: dst,
	}
}

// targetFlag is a command's --target (alias --os) flag. Its usage lists the
// targets that command accepts, which differ between commands, so the help
// cannot name a target the command refuses or leave out one it takes (#1369).
func targetFlag(dst *string, targets ...string) cli.Flag {
	return &cli.StringFlag{
		Name:        "target",
		Aliases:     []string{"os"},
		Usage:       "set operating system to target (" + strings.Join(targets, ", ") + ")",
		Destination: dst,
	}
}

var boolFlags = map[string]func(*bool) cli.Flag{
	"pprof": func(dst *bool) cli.Flag {
		return &cli.BoolFlag{
			Name:        "pprof",
			Usage:       "enable pprof profiling",
			Destination: dst,
		}
	},
	"release": func(dst *bool) cli.Flag {
		return &cli.BoolFlag{
			Name:        "release",
			Usage:       "build in release mode: optimized and non-debuggable, still locally installable (debug-key-signed on Android) — use 'bellui release' for store distribution",
			Destination: dst,
		}
	},
	"use-raw-icon": func(dst *bool) cli.Flag {
		return &cli.BoolFlag{
			Name:        "use-raw-icon",
			Usage:       "skip any OS-specific icon pre-processing",
			Value:       false,
			Destination: dst,
		}
	},
	"verbose": func(dst *bool) cli.Flag {
		return &cli.BoolFlag{
			Name:        "verbose",
			Aliases:     []string{"v"},
			Usage:       "show details when running",
			Destination: dst,
		}
	},
}

var intFlags = map[string]func(*int) cli.Flag{
	"android-min-sdk": func(dst *int) cli.Flag {
		return &cli.IntFlag{
			Name:        "android-min-sdk",
			Usage:       "android: the lowest Android API level the app installs on (at least 21)",
			Value:       mobile.DefaultAndroidMinSDK,
			Destination: dst,
		}
	},
	"app-build": func(dst *int) cli.Flag {
		return &cli.IntFlag{
			Name:        "app-build",
			Aliases:     []string{"appBuild"},
			Usage:       "set build number (integer >0, increasing with each build)",
			Destination: dst,
		}
	},
	"http-port": func(dst *int) cli.Flag {
		return &cli.IntFlag{
			Name:        "http-port",
			Usage:       "set listening port of http server listen on",
			DefaultText: "8080",
			Value:       8080,
			Destination: dst,
		}
	},
	"pprof-port": func(dst *int) cli.Flag {
		return &cli.IntFlag{
			Name:        "pprof-port",
			Usage:       "specify pprof profiling port",
			Value:       6060,
			Destination: dst,
		}
	},
}

var genericFlags = map[string]func(cli.Generic) cli.Flag{
	"metadata": func(dst cli.Generic) cli.Flag {
		return &cli.GenericFlag{
			Name:  "metadata",
			Usage: "specify custom metadata key value pair that you do not want to store in your manifest.pxf (key=value)",
			Value: dst,
		}
	},
}
