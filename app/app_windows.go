//go:build !ci && !android && !ios && !wasm && !tinygo && !noos && !tamago

package app

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/belluikit/bellui/v2"
	internalapp "github.com/belluikit/bellui/v2/internal/app"
)

// notificationTemplate reads its values from environment variables rather than
// interpolating them into the script body. PowerShell does not re-evaluate the
// contents of an environment variable, so attacker-influenced notification text
// (e.g. "$(Start-Process calc.exe)") is treated as literal data instead of an
// expression — closing the command-injection hole (pre-rebrand tracker #287).
const notificationTemplate = `$title = $env:BELLUI_NOTIFY_TITLE
$content = $env:BELLUI_NOTIFY_CONTENT
$iconPath = "file:///" + $env:BELLUI_NOTIFY_ICON
$appID = $env:BELLUI_NOTIFY_APPID
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
$template = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastImageAndText02)
$toastXml = [xml] $template.GetXml()
$toastXml.GetElementsByTagName("text")[0].AppendChild($toastXml.CreateTextNode($title)) > $null
$toastXml.GetElementsByTagName("text")[1].AppendChild($toastXml.CreateTextNode($content)) > $null
$toastXml.GetElementsByTagName("image")[0].SetAttribute("src", $iconPath) > $null
$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml($toastXml.OuterXml)
$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($appID).Show($toast);`

func (a *belluiApp) OpenURL(url *url.URL) error {
	arg, err := openerArg(url)
	if err != nil {
		return err
	}
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", arg)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func (a *belluiApp) SendNotification(n *bellui.Notification) {
	iconFilePath := a.cachedIconPath()
	appID := a.UniqueID()
	if appID == "" || strings.Index(appID, "missing-id") == 0 {
		appID = a.Metadata().Name
	}

	// Values are passed to the script via the environment so that PowerShell
	// treats them as inert data, never as code (pre-rebrand tracker #287).
	env := []string{
		"BELLUI_NOTIFY_TITLE=" + n.Title,
		"BELLUI_NOTIFY_CONTENT=" + n.Content,
		"BELLUI_NOTIFY_ICON=" + iconFilePath,
		"BELLUI_NOTIFY_APPID=" + appID,
	}
	go runScript("notify", notificationTemplate, env)
}

// badgeDriver is implemented by the glfw driver on Windows to draw a taskbar
// overlay-icon count badge (ITaskbarList3::SetOverlayIcon). Asserted so the app
// package stays free of the COM/GDI backend and non-glfw drivers no-op.
type badgeDriver interface {
	SetBadge(count int)
}

// SetBadge draws a count badge on the app's taskbar button(s) via the Windows
// overlay-icon affordance (pre-rebrand tracker #706), part of the [bellui.BadgeApp] optional interface.
// A count <= 0 clears it. Best-effort: unsupported drivers no-op.
func (a *belluiApp) SetBadge(count int) {
	if d, ok := a.Driver().(badgeDriver); ok {
		d.SetBadge(count)
	}
}

func runScript(name, script string, env []string) {
	if err := runScriptFile(name, script, env); err != nil {
		bellui.LogError("Failed to launch windows notify script", err)
	}
}

// scriptLaunch runs the script whose path is in BELLUI_SCRIPT_PATH. The path
// travels in the environment, as the notification's text does, so a temp
// directory with a space or a quote in it cannot split the command (#1819).
const scriptLaunch = "(Get-Content -Encoding UTF8 -LiteralPath $env:BELLUI_SCRIPT_PATH -Raw) | Invoke-Expression"

// runScriptFile writes script to a temp file of its own and runs it with
// PowerShell. CreateTemp names each file uniquely: a shared counter let two
// notifications at once share a file, and the first one's Remove deleted
// the second's script (#1819).
func runScriptFile(name, script string, env []string) error {
	appID := bellui.CurrentApp().UniqueID()
	f, err := os.CreateTemp("", fmt.Sprintf("bellui-%s-%s-*.ps1", sanitizeTempName(appID), name))
	if err != nil {
		return fmt.Errorf("writing the script: %w", err)
	}
	tmpFilePath := f.Name()
	defer os.Remove(tmpFilePath)
	_, err = f.WriteString(script)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("writing the script: %w", err)
	}

	cmd := exec.Command("PowerShell", "-ExecutionPolicy", "Bypass", scriptLaunch)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(append(os.Environ(), env...), "BELLUI_SCRIPT_PATH="+tmpFilePath)
	return cmd.Run()
}

// sanitizeTempName keeps a temp-file name pattern free of path separators,
// which CreateTemp refuses.
func sanitizeTempName(s string) string {
	return strings.NewReplacer("/", "_", "\\", "_").Replace(s)
}

func watchTheme(s *settings) {
	s.stopTheme = internalapp.WatchTheme(func() {
		bellui.Do(s.setupTheme)
	})
}

func (a *belluiApp) registerRepositories() {
	// no-op
}
