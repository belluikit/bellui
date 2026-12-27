// Command webviewzoomprobe checks where an iOS WebView lands when a UIKit
// point is not `scale` pixels: with Display Zoom on, or on a downsampled
// screen such as an iPhone mini's (#1778).
//
// The page draws a solid green band along all four of its inside edges, over
// magenta. Bellui lays the host out full width between two labels and prints
// the host's rectangle in canvas pixels, plus UIScreen's scale and
// nativeScale, to stdout. Take a screenshot and compare: on a right frame all
// four green bands are on screen, the left one starts at x=0 and the right one
// ends at the screen's right edge, and the top and bottom bands sit at the
// printed rectangle's edges. With the frame divided by `scale` instead of
// `nativeScale` the right and bottom bands are pushed off by
// nativeScale/scale.
//
// Run it in an iPhone 13 mini simulator (nativeScale 2.88, scale 3) or on an
// iPhone with Display Zoom on; with them equal nothing may move.
//
//	bellui package -os iossimulator -app-id com.trendvidia.webviewzoomprobe
//	xcrun simctl install booted webviewzoomprobe.app
//	xcrun simctl launch --console booted com.trendvidia.webviewzoomprobe
//	xcrun simctl io booted screenshot shot.png
package main

import (
	"fmt"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/webview"
	"github.com/belluikit/bellui/v2/widget"
)

const page = `data:text/html,` +
	`<html><head><meta name="viewport" content="width=device-width,initial-scale=1"></head>` +
	`<body style="margin:0;background:rgb(255,0,255)">` +
	`<div style="position:fixed;left:0;top:0;right:0;bottom:0;box-sizing:border-box;` +
	`border:12px solid rgb(0,255,0)"></div></body></html>`

func main() {
	a := app.NewWithID("com.trendvidia.webviewzoomprobe")
	w := a.NewWindow("webview zoom #1778")

	host, _ := webview.NewHost(page)
	top := widget.NewLabel("#1778 above the web view")
	bottom := widget.NewLabel("below the web view")
	w.SetContent(container.NewBorder(top, bottom, nil, nil, host))

	go func() {
		time.Sleep(4 * time.Second)
		scale, native := screenScales()
		fmt.Printf("[probe] UIScreen scale=%.4f nativeScale=%.4f\n", scale, native)
		bellui.DoAndWait(func() {
			c := w.Canvas()
			s := c.Scale()
			pos := a.Driver().AbsolutePositionForObject(host)
			sz := host.Size()
			cs := c.Size()
			fmt.Printf("[probe] canvas %.1fx%.1f pt, scale %.4f = %.0fx%.0f px\n",
				cs.Width, cs.Height, s, cs.Width*s, cs.Height*s)
			fmt.Printf("[probe] host pt x=%.1f y=%.1f w=%.1f h=%.1f\n", pos.X, pos.Y, sz.Width, sz.Height)
			fmt.Printf("[probe] host px x0=%.0f y0=%.0f x1=%.0f y1=%.0f\n",
				pos.X*s, pos.Y*s, (pos.X+sz.Width)*s, (pos.Y+sz.Height)*s)
		})
	}()
	bellui.ShowAndRun(w)
}
