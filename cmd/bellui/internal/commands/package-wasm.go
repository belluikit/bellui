package commands

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
)

func (p *Packager) packageWasm() error {
	appDir := util.EnsureSubDir(p.dir, "wasm")

	tpl := webData{
		AppName:    p.Name,
		AppVersion: p.AppVersion,
		WasmFile:   p.Name + ".wasm",
		IsReleased: p.release,
		WebGPU:     usesWebGPU(p.tags),
	}

	return tpl.packageWebInternal(appDir, p.exe, p.icon, p.release)
}

type webData struct {
	AppName    string
	AppVersion string
	WasmFile   string
	IsReleased bool

	// WebGPU says the build renders with WebGPU, the default, rather than
	// WebGL (-tags gl). The page checks for the one the build needs before
	// loading it, and says so when the browser lacks it (#384).
	WebGPU bool
}

// usesWebGPU reports whether a build with these comma-separated tags renders
// with WebGPU: every web build does unless it is tagged gl.
func usesWebGPU(tags string) bool {
	for _, t := range strings.FieldsFunc(tags, func(r rune) bool { return r == ',' || r == ' ' }) {
		if t == "gl" {
			return false
		}
	}
	return true
}

func (w webData) packageWebInternal(appDir string, exeWasmSrc string, icon string, release bool) error {
	var tpl bytes.Buffer
	err := templates.IndexHTML.Execute(&tpl, w)
	if err != nil {
		return err
	}

	index := filepath.Join(appDir, "index.html")
	err = util.WriteFile(index, tpl.Bytes())
	if err != nil {
		return err
	}

	iconDst := filepath.Join(appDir, "icon.png")
	err = util.CopyFile(icon, iconDst)
	if err != nil {
		return err
	}

	spinnerLightFile := filepath.Join(appDir, "spinner_light.gif")
	err = util.WriteFile(spinnerLightFile, templates.SpinnerLight)
	if err != nil {
		return err
	}

	spinnerDarkFile := filepath.Join(appDir, "spinner_dark.gif")
	err = util.WriteFile(spinnerDarkFile, templates.SpinnerDark)
	if err != nil {
		return err
	}

	lightCSSFile := filepath.Join(appDir, "light.css")
	err = util.WriteFile(lightCSSFile, templates.CSSLight)
	if err != nil {
		return err
	}

	darkCSSFile := filepath.Join(appDir, "dark.css")
	err = util.WriteFile(darkCSSFile, templates.CSSDark)
	if err != nil {
		return err
	}

	// Notification service worker for rich-notification action buttons (pre-rebrand tracker #724).
	swFile := filepath.Join(appDir, "bellui-sw.js")
	err = util.WriteFile(swFile, templates.WebServiceWorker)
	if err != nil {
		return err
	}

	goroot, err := GOROOT()
	if err != nil {
		return err
	}

	wasmExecSrc := filepath.Join(goroot, "lib", "wasm", "wasm_exec.js")
	if !util.Exists(wasmExecSrc) { // Fallback for Go < 1.24:
		wasmExecSrc = filepath.Join(goroot, "misc", "wasm", "wasm_exec.js")
	}

	wasmExecDst := filepath.Join(appDir, "wasm_exec.js")
	err = util.CopyFile(wasmExecSrc, wasmExecDst)
	if err != nil {
		return err
	}

	exeWasmDst := filepath.Join(appDir, w.WasmFile)
	err = util.CopyFile(exeWasmSrc, exeWasmDst)
	if err != nil {
		return err
	}

	// Download webgl-debug.js directly from the KhronosGroup repository when needed
	if !release {
		webglDebugFile := filepath.Join(appDir, "webgl-debug.js")
		err := util.WriteFile(webglDebugFile, templates.WebGLDebugJs)
		if err != nil {
			return err
		}
	}

	return nil
}

// GOROOT returns the root of the go binary location.
func GOROOT() (string, error) {
	output, err := exec.Command("go", "env", "GOROOT").Output()
	return strings.TrimSuffix(string(output), "\n"), err
}
