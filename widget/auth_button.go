package widget

import (
	"context"
	"image/color"
	"strings"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ event.Tappable    = (*AuthButton)(nil)
	_ event.Hoverable   = (*AuthButton)(nil)
	_ event.Activatable = (*AuthButton)(nil)

	_ core.Accessible         = (*AuthButton)(nil)
	_ core.AccessibleActioner = (*AuthButton)(nil)
)

// AuthButton is a branded sign-in button that triggers an OIDC or OAuth 2.0
// authentication flow for a specific provider. It displays the provider's
// logo and brand-compliant colors.
//
// Supported providers: "google", "microsoft", "apple", "github", "okta",
// "keycloak", and "custom".
//
// Tab reaches it and Space presses it.
//
// A disabled AuthButton keeps its place in the disabled look and takes no tap
// (#1212). Disabling it does not cancel a sign-in already running; call
// CancelAuth for that.
type AuthButton struct {
	DisableableWidget
	pressTarget
	spaceKey

	provider string
	clientID string
	issuer   string
	scopes   string
	text     string
	logo     bellui.Resource

	onAuthenticated        func(result auth.OIDCResult)
	authenticatedListeners listen.List[func(result auth.OIDCResult)]

	onError        func(err error)
	errorListeners listen.List[func(err error)]

	mu      sync.Mutex
	cancel  context.CancelFunc
	attempt int // counts the sign-ins, for one that was cancelled to leave the next alone
}

// NewAuthButton creates a new authentication button for the given provider.
func NewAuthButton(provider, clientID string, onAuth func(auth.OIDCResult)) *AuthButton {
	b := &AuthButton{
		provider:        provider,
		clientID:        clientID,
		onAuthenticated: onAuth,
	}
	b.ExtendBaseWidget(b)
	return b
}

// Provider is the key of the provider, such as "google".
//
// Since: 2.0
func (b *AuthButton) Provider() string {
	own.Check()
	return b.provider
}

// SetProvider sets the provider to sign in with, such as "google" or "microsoft":
// see [AuthButton]. Its colours, logo and label come with it.
//
// Since: 2.0
func (b *AuthButton) SetProvider(provider string) {
	own.Check()
	if b.provider == provider {
		return
	}
	b.provider = provider
	b.stateChanged(tree.Layout)
}

// ClientID is the OAuth 2.0 client identifier.
//
// Since: 2.0
func (b *AuthButton) ClientID() string {
	own.Check()
	return b.clientID
}

// SetClientID sets the OAuth 2.0 client identifier, for the next sign-in.
//
// Since: 2.0
func (b *AuthButton) SetClientID(id string) {
	own.Check()
	b.clientID = id
}

// Issuer is the OIDC discovery URL the app gave, or empty for the provider's own.
//
// Since: 2.0
func (b *AuthButton) Issuer() string {
	own.Check()
	return b.issuer
}

// SetIssuer sets the OIDC discovery URL, for the next sign-in. "okta", "keycloak"
// and "custom" need one.
//
// When the button saves a refresh token, an issuer of the app's own (any value
// other than the provider preset's, a Microsoft tenant included) is part of the
// token's key, so two buttons for one provider with different issuers, such as
// two Keycloak realms, keep separate tokens. Read a button's token back with
// auth.LoadTokenFor(provider, issuer) and remove it with auth.ClearTokenFor. For
// an empty or preset issuer, auth.LoadToken(provider) finds the same token.
//
// Since: 2.0
func (b *AuthButton) SetIssuer(issuer string) {
	own.Check()
	b.issuer = issuer
}

// Scopes is the list of OAuth scopes the app gave, separated by spaces, or empty
// for the default.
//
// Since: 2.0
func (b *AuthButton) Scopes() string {
	own.Check()
	return b.scopes
}

// SetScopes sets the OAuth scopes to ask for, separated by spaces, for the next
// sign-in. Empty is "openid email profile" for an OIDC provider and "user:email
// read:user" for GitHub.
//
// Since: 2.0
func (b *AuthButton) SetScopes(scopes string) {
	own.Check()
	b.scopes = scopes
}

// Text is the label the app gave, or empty for the provider's own.
//
// Since: 2.0
func (b *AuthButton) Text() string {
	own.Check()
	return b.text
}

// SetText sets the label. Empty shows the provider's own.
//
// Since: 2.0
func (b *AuthButton) SetText(text string) {
	own.Check()
	if b.text == text {
		return
	}
	b.text = text
	b.stateChanged(tree.Layout)
}

// Logo is the logo the app gave, or nil for the provider's own.
//
// Since: 2.0
func (b *AuthButton) Logo() bellui.Resource {
	own.Check()
	return b.logo
}

// SetLogo sets the logo. Nil shows the provider's own.
//
// Since: 2.0
func (b *AuthButton) SetLogo(logo bellui.Resource) {
	own.Check()
	if sameResource(b.logo, logo) {
		return
	}
	b.logo = logo
	b.stateChanged(tree.Layout)
}

// OnAuthenticated is the handler [AuthButton.SetOnAuthenticated] set, or nil.
//
// Since: 2.0
func (b *AuthButton) OnAuthenticated() func(result auth.OIDCResult) {
	own.Check()
	return b.onAuthenticated
}

// SetOnAuthenticated sets the one function to call on the main goroutine with the
// user's claims after a sign-in, in place of the one it had. It belongs to
// whoever makes the widget; other code uses
// [AuthButton.AddAuthenticatedListener].
//
// Since: 2.0
func (b *AuthButton) SetOnAuthenticated(authenticated func(result auth.OIDCResult)) {
	own.Check()
	b.onAuthenticated = authenticated
}

// AddAuthenticatedListener adds a function to call on the main goroutine with the
// user's claims after a sign-in, after the handler and the listeners added
// before. The function it returns removes it.
//
// Since: 2.0
func (b *AuthButton) AddAuthenticatedListener(authenticated func(result auth.OIDCResult)) (remove func()) {
	own.Check()
	return b.authenticatedListeners.Add(authenticated)
}

// fireAuthenticated tells the handler and then the listeners.
func (b *AuthButton) fireAuthenticated(result auth.OIDCResult) {
	if f := b.onAuthenticated; f != nil {
		f(result)
	}
	b.authenticatedListeners.Each(func(tell func(result auth.OIDCResult)) { tell(result) })
}

// OnError is the handler [AuthButton.SetOnError] set, or nil.
//
// Since: 2.0
func (b *AuthButton) OnError() func(err error) {
	own.Check()
	return b.onError
}

// SetOnError sets the one function to call on the main goroutine when a sign-in
// fails, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [AuthButton.AddErrorListener].
//
// Since: 2.0
func (b *AuthButton) SetOnError(failed func(err error)) {
	own.Check()
	b.onError = failed
}

// AddErrorListener adds a function to call on the main goroutine when a sign-in
// fails, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (b *AuthButton) AddErrorListener(failed func(err error)) (remove func()) {
	own.Check()
	return b.errorListeners.Add(failed)
}

// fireError tells the handler and then the listeners.
func (b *AuthButton) fireError(err error) {
	if f := b.onError; f != nil {
		f(err)
	}
	b.errorListeners.Each(func(tell func(err error)) { tell(err) })
}

// Tapped triggers the authentication flow in a background goroutine.
// If an authentication is already in progress, or the button is disabled, the
// tap is ignored.
func (b *AuthButton) Tapped(ev *event.PointEvent) {
	dropFocus(b.super())
	b.activate(ev)
}

// FocusGained is called when the button gains the keyboard focus.
//
// Since: 2.0
func (b *AuthButton) FocusGained() {
	b.focused = true
	b.Refresh()
}

// FocusLost is called when the button loses the keyboard focus.
//
// Since: 2.0
func (b *AuthButton) FocusLost() {
	b.focused = false
	b.Refresh()
}

// TypedKey presses the button on Space. The button keeps the focus.
//
// Since: 2.0
func (b *AuthButton) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		b.activate(nil)
	}
}

// AccessibleRole returns [core.RoleButton].
//
// Since: 2.0
func (b *AuthButton) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the button's text. One with nothing to read, such as
// spaces that leave the logo alone, is named by the provider's own text.
//
// Since: 2.0
func (b *AuthButton) AccessibleLabel() string {
	if text := strings.TrimSpace(b.text); text != "" {
		return text
	}
	return b.preset().ButtonText
}

// AccessibleActions returns the "press" action.
//
// Since: 2.0
func (b *AuthButton) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Start the sign-in"}}
}

// PerformAccessibleAction starts the sign-in, as a tap does.
//
// Since: 2.0
func (b *AuthButton) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		b.activate(nil)
	}
}

// activate shows a press and starts the sign-in. ev is nil for a press that is not
// a pointer's.
func (b *AuthButton) activate(ev *event.PointEvent) {
	if b.Disabled() {
		return
	}
	// The press shows before the lock is taken: pressShape takes it too, and
	// a sync.Mutex is not re-entrant, so showing it under the lock hung the
	// main goroutine on the first tap of a drawn button.
	internalWidget.TapPress(&b.pressTarget, ev)
	b.mu.Lock()
	if b.cancel != nil {
		b.mu.Unlock()
		return // already authenticating
	}
	ctx, cancel := context.WithCancel(context.Background())
	b.cancel = cancel
	b.attempt++
	attempt := b.attempt
	b.mu.Unlock()

	cfg := b.config()
	go func() {
		defer func() {
			b.mu.Lock()
			if b.attempt == attempt {
				b.cancel = nil
			}
			b.mu.Unlock()
		}()
		b.authenticate(ctx, cfg)
	}()
}

// HoverIn does nothing: the button is Hoverable for HoverOut.
func (b *AuthButton) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (b *AuthButton) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the button: it gets no MouseUp
// for a release elsewhere.
func (b *AuthButton) HoverOut() {
	internalWidget.CancelPress(&b.pressTarget)
}

// pressShape is the whole button, in the provider's text colour, unless an
// authentication is already running or the button is disabled, and a tap
// would do nothing (#1091, #1212).
func (b *AuthButton) pressShape() (internalWidget.PressShape, bool) {
	if b.Disabled() {
		return internalWidget.PressShape{}, false
	}
	b.mu.Lock()
	busy := b.cancel != nil
	b.mu.Unlock()
	if busy {
		return internalWidget.PressShape{}, false
	}
	return internalWidget.PressShape{
		Size:         b.Size(),
		CornerRadius: 4, // the button's own corners
		Content:      b.preset().TextColor,
	}, true
}

// CancelAuth cancels any in-flight authentication flow.
func (b *AuthButton) CancelAuth() {
	b.mu.Lock()
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	b.mu.Unlock()
}

// config is what to sign in with. It is read on the main goroutine, before the
// sign-in leaves it.
func (b *AuthButton) config() auth.OIDCConfig {
	return auth.OIDCConfig{
		Provider: b.provider,
		Issuer:   b.issuer,
		ClientID: b.clientID,
		Scopes:   strings.Fields(b.scopes),
	}
}

func (b *AuthButton) authenticate(ctx context.Context, cfg auth.OIDCConfig) {
	// Run Authenticate in a sub-goroutine so we can select on ctx.Done().
	type authResult struct {
		result *auth.OIDCResult
		err    error
	}
	ch := make(chan authResult, 1)
	go func() {
		result, err := authenticate(cfg)
		ch <- authResult{result, err}
	}()

	select {
	case <-ctx.Done():
		return
	case res := <-ch:
		if ctx.Err() != nil {
			return // cancelled while waiting
		}
		if res.err != nil {
			bellui.Do(func() { b.fireError(res.err) })
			return
		}

		// Persist the refresh token so the app can read it back with
		// auth.LoadToken or auth.LoadTokenFor (exchanging it for new tokens is
		// up to the app; the auth package does not do it). Authentication
		// itself succeeded, so a persistence failure is logged and is no error of
		// the sign-in.
		if res.result.RefreshToken != "" {
			if err := saveToken(cfg.Provider, cfg.Issuer, res.result.RefreshToken, res.result.Email); err != nil {
				bellui.LogError("auth: failed to persist refresh token", err)
			}
		}

		r := *res.result
		bellui.Do(func() { b.fireAuthenticated(r) })
	}
}

// authenticate and saveToken are the auth package's sign-in and token store,
// replaceable in tests so that no browser opens and no token is written to the
// user's config directory.
var (
	authenticate = auth.Authenticate
	saveToken    = auth.SaveTokenFor
)

func (b *AuthButton) preset() auth.ProviderPreset {
	if p, ok := auth.Providers[b.provider]; ok {
		return p
	}
	return auth.ProviderPreset{
		Name:       "Custom",
		BgColor:    color.NRGBA{R: 0x4D, G: 0x4D, B: 0x4D, A: 0xFF},
		TextColor:  color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
		ButtonText: "Sign in",
	}
}

func (b *AuthButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	bg := canvas.NewRectangle(color.Transparent)
	bg.SetCornerRadius(4)
	label := canvas.NewText("", color.Transparent)
	style := label.TextStyle()
	style.Bold = true
	label.SetTextStyle(style)

	r := &authButtonRenderer{
		bg:    bg,
		press: internalWidget.AttachPress(&b.pressTarget, b.pressShape),
		label: label,
		btn:   b,
	}
	r.sync()
	return r
}

type authButtonRenderer struct {
	internalWidget.BaseRenderer
	bg      *canvas.Rectangle
	label   *canvas.Text
	press   core.CanvasObject
	logoImg *canvas.Image   // nil without a logo
	logo    bellui.Resource // the logo as given, before a disabled tint
	btn     *AuthButton
}

// sync gives the parts the label, the logo and the colours to show.
func (r *authButtonRenderer) sync() {
	preset := r.btn.preset()
	r.label.SetText(r.btn.text)
	if r.label.Text() == "" {
		r.label.SetText(preset.ButtonText)
	}
	r.label.SetTextSize(r.btn.Theme().Size(theme.SizeNameBodyLarge))

	r.logo = r.btn.logo
	if r.logo == nil {
		r.logo = preset.Logo
	}
	switch {
	case r.logo == nil:
		r.logoImg = nil
	case r.logoImg == nil:
		r.logoImg = canvas.NewImageFromResource(r.logo)
		r.logoImg.SetFillMode(canvas.ImageFillContain)
	}
	objects := []core.CanvasObject{r.bg, r.press, r.label}
	if r.logoImg != nil {
		objects = append(objects, r.logoImg)
	}
	r.SetObjects(objects)
	r.applyColors()
}

// applyColors paints the provider's brand colours, or the disabled look: the
// background in the disabled button colour, the label and logo in the
// disabled content colour, as for a disabled Button (#1212).
func (r *authButtonRenderer) applyColors() {
	preset := r.btn.preset()
	if !r.btn.Disabled() {
		var bg color.Color = preset.BgColor
		if r.btn.focused {
			bg = blendColor(bg, theme.StateLayerFocus(preset.TextColor))
		}
		r.bg.SetFillColor(bg)
		r.label.SetColor(preset.TextColor)
		if r.logoImg != nil {
			r.logoImg.SetResource(r.logo)
		}
		return
	}
	th := r.btn.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.bg.SetFillColor(th.Color(theme.ColorNameDisabledButton, v))
	r.label.SetColor(th.Color(theme.ColorNameDisabled, v))
	if r.logoImg != nil {
		r.logoImg.SetResource(theme.NewDisabledResource(r.logo))
	}
}

func (r *authButtonRenderer) MinSize() geo.Size {
	textSize := r.label.MinSize()
	h := textSize.Height + 24 // vertical padding
	w := textSize.Width + 48  // horizontal padding
	if r.logoImg != nil {
		w += h // logo takes a square area
	}
	return geo.NewSize(w, h)
}

func (r *authButtonRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)

	padding := float32(12)
	logoSize := size.Height - padding*2
	x := padding

	if r.logoImg != nil {
		r.logoImg.Move(geo.NewPos(x, padding))
		r.logoImg.Resize(geo.NewSize(logoSize, logoSize))
		x += logoSize + padding
	}

	labelSize := r.label.MinSize()
	r.label.Move(geo.NewPos(x, (size.Height-labelSize.Height)/2))
	r.label.Resize(labelSize) // tight box so the RTL reflection lands correctly

	// Under RTL reflect the row so the logo sits on the right and the label on
	// the left; the full-width bg maps onto itself. The press ripple is left
	// out: a press places it.
	mirrored := []core.CanvasObject{r.bg, r.label}
	if r.logoImg != nil {
		mirrored = append(mirrored, r.logoImg)
	}
	mirrorIfRTL(mirrored, size.Width)
}

func (r *authButtonRenderer) Refresh() {
	r.sync()
	r.bg.Refresh()
	r.label.Refresh()
	if r.logoImg != nil {
		r.logoImg.Refresh()
	}

	r.Layout(r.btn.Size())
	canvas.Refresh(r.btn.super())
}
