package mobile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/belluikit/bellui/cmd/bellui/internal/templates"
)

// iosAppIconSizes are the square PNGs, Icon_<size>.png, that the AppIcon
// set's Contents.json (templates.XCAssetsDarwin) names: iPhone 60pt @2x and
// @3x, iPad 76pt @1x and @2x, and the 1024 px marketing icon.
var iosAppIconSizes = []int{120, 180, 76, 152, 1024}

// writeIOSAppIcon fills the generated Xcode project's AppIcon set with icon,
// resized to each size the set names. Xcode then compiles the set while it
// builds and signs the app, so the icons are sealed with everything else.
// They used to be compiled into the finished .app afterwards, which broke
// its signature (#677). With no icon the set is left empty, which Xcode
// still expects.
//
// An icon with an alpha channel is drawn onto black first, so no PNG in the
// set has one: App Store Connect refuses a large app icon with alpha (error
// 90717, #1725), and iOS shows transparent icon areas as black anyway.
func writeIOSAppIcon(icon, setDir string) error {
	if err := mkdir(setDir); err != nil {
		return err
	}
	if icon == "" {
		if buildN {
			return nil
		}
		return os.WriteFile(filepath.Join(setDir, "Contents.json"), []byte(contentsJSON), 0o600)
	}
	contents := new(bytes.Buffer)
	if err := templates.XCAssetsDarwin.Execute(contents, nil); err != nil {
		return err
	}
	if !buildN {
		if err := os.WriteFile(filepath.Join(setDir, "Contents.json"), contents.Bytes(), 0o600); err != nil {
			return err
		}
	}
	src, err := flattenIOSIcon(icon)
	if err != nil {
		return err
	}
	if src != icon {
		defer os.RemoveAll(filepath.Dir(src))
	}
	for _, size := range iosAppIconSizes {
		s := strconv.Itoa(size)
		cmd := exec.Command("sips", "-o", filepath.Join(setDir, "Icon_"+s+".png"), "-Z", s, src)
		if err := runCmd(cmd); err != nil {
			return err
		}
	}
	return nil
}

// flattenIOSIcon returns icon itself when its PNG has no alpha channel.
// Otherwise it writes a copy drawn onto black into a new temporary directory,
// which the caller removes, and returns that copy's path. The copy keeps the
// source's colour-space chunks, so a Display P3 icon stays P3. bellui's own
// default icon has alpha; an app's own icon with alpha is reported, since
// what it shows changes in the store listing.
func flattenIOSIcon(icon string) (string, error) {
	data, err := os.ReadFile(icon)
	if err != nil {
		return "", err
	}
	chunks, err := pngChunks(data)
	if err != nil {
		return "", fmt.Errorf("app icon %s: %w", icon, err)
	}
	if !pngHasAlpha(chunks) {
		return icon, nil
	}
	if buildN {
		printcmd("# draw %s onto black: iOS app icons have no alpha channel", icon)
		return icon, nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("app icon %s: %w", icon, err)
	}
	if !bytes.Equal(data, templates.DefaultIcon) {
		log.Printf("The app icon %s has an alpha channel, which App Store Connect refuses (error 90717). "+
			"The iOS icons are drawn onto black, which is how iOS shows transparent icon areas. "+
			"Give an Icon.png without alpha to choose the background", icon)
	}

	b := img.Bounds()
	flat := image.NewRGBA(b)
	draw.Draw(flat, b, image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(flat, b, img, b.Min, draw.Over)
	encoded := new(bytes.Buffer)
	if err := png.Encode(encoded, flat); err != nil { // opaque, so encoded as RGB without alpha
		return "", err
	}
	out, err := withColourChunks(encoded.Bytes(), chunks)
	if err != nil {
		return "", err
	}

	dir, err := os.MkdirTemp("", "bellui-ios-icon-*")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "Icon.png")
	if err := os.WriteFile(path, out, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return path, nil
}

// pngChunk is one chunk of a PNG file. raw is the whole chunk as stored:
// length, type, data and CRC, so it can be copied into another file as is.
type pngChunk struct {
	typ string
	raw []byte
}

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// pngChunks splits a PNG file into its chunks, in file order.
func pngChunks(data []byte) ([]pngChunk, error) {
	if !bytes.HasPrefix(data, pngSignature) {
		return nil, errors.New("not a PNG file")
	}
	var chunks []pngChunk
	for rest := data[len(pngSignature):]; len(rest) > 0; {
		if len(rest) < 12 {
			return nil, errors.New("truncated PNG chunk")
		}
		n := binary.BigEndian.Uint32(rest)
		if uint64(n)+12 > uint64(len(rest)) {
			return nil, errors.New("truncated PNG chunk")
		}
		size := int(n) + 12
		chunks = append(chunks, pngChunk{typ: string(rest[4:8]), raw: rest[:size]})
		rest = rest[size:]
	}
	if len(chunks) == 0 || chunks[0].typ != "IHDR" || len(chunks[0].raw) < 8+13 {
		return nil, errors.New("PNG file does not start with IHDR")
	}
	return chunks, nil
}

// pngHasAlpha reports whether a PNG has an alpha channel: a colour type with
// alpha (grey+alpha 4, RGBA 6) or a tRNS chunk, which gives palette or plain
// grey/RGB images transparency. App Store Connect refuses either.
func pngHasAlpha(chunks []pngChunk) bool {
	if colourType := chunks[0].raw[8+9]; colourType == 4 || colourType == 6 {
		return true
	}
	for _, c := range chunks {
		if c.typ == "tRNS" {
			return true
		}
	}
	return false
}

// withColourChunks returns the PNG encoded with the colour-space chunks of
// src (iCCP, sRGB, gAMA, cHRM) inserted after its IHDR, where the PNG spec
// wants them. Go's encoder writes none, so without them a tagged icon would
// be read as sRGB.
func withColourChunks(encoded []byte, src []pngChunk) ([]byte, error) {
	chunks, err := pngChunks(encoded)
	if err != nil {
		return nil, err
	}
	out := bytes.NewBuffer(append([]byte(nil), pngSignature...))
	out.Write(chunks[0].raw)
	for _, c := range src {
		switch c.typ {
		case "iCCP", "sRGB", "gAMA", "cHRM":
			out.Write(c.raw)
		}
	}
	for _, c := range chunks[1:] {
		out.Write(c.raw)
	}
	return out.Bytes(), nil
}
