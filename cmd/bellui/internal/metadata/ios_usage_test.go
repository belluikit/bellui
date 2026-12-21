package metadata

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestIOSUsageDescriptionsRoundTrip verifies the AppDetails.IOSUsageDescriptions
// schema addition serializes to the manifest.pxf format and parses back without
// loss (the map that drives Info.plist usage-string injection).
func TestIOSUsageDescriptionsRoundTrip(t *testing.T) {
	in := &BelluiApp{
		Details: AppDetails{
			Name: "Testing",
			ID:   "com.example.testing",
			IOSUsageDescriptions: map[string]string{
				"NSCameraUsageDescription":            "Scan documents with the camera.",
				"NSMicrophoneUsageDescription":        "Record voice notes.",
				"NSLocationWhenInUseUsageDescription": "Tag notes with your location.",
			},
		},
	}

	buf := &bytes.Buffer{}
	assert.NoError(t, Save(in, buf))

	out, err := Load(bytes.NewReader(buf.Bytes()))
	assert.NoError(t, err)

	assert.Equal(t, in.Details.IOSUsageDescriptions, out.Details.IOSUsageDescriptions)
}

// The per-language usage descriptions (bellui#2048) survive a save and load,
// and the form an author writes by hand parses: a block per language, its
// texts by Info.plist key.
func TestIOSLocalizedUsageDescriptions(t *testing.T) {
	in := &BelluiApp{
		Details: AppDetails{
			Name: "Testing",
			ID:   "com.example.testing",
			IOSUsageDescriptions: map[string]string{
				"NSCameraUsageDescription": "Scan documents with the camera.",
			},
			IOSLocalizedUsageDescriptions: map[string]map[string]string{
				"de":    {"NSCameraUsageDescription": "Dokumente mit der Kamera scannen."},
				"pt-BR": {"NSCameraUsageDescription": "Digitalize documentos com a câmera."},
			},
		},
	}
	buf := &bytes.Buffer{}
	assert.NoError(t, Save(in, buf))
	out, err := Load(bytes.NewReader(buf.Bytes()))
	assert.NoError(t, err)
	assert.Equal(t, in.Details.IOSLocalizedUsageDescriptions, out.Details.IOSLocalizedUsageDescriptions)

	hand := `details {
  name = "Testing"
  ios_usage_descriptions = {
    NSCameraUsageDescription: "Scan documents with the camera."
  }
  ios_localized_usage_descriptions = {
    de: { texts = { NSCameraUsageDescription: "Das \"Scannen\" mit der Kamera, L'appareil." } }
    "zh-Hans": { texts = { NSCameraUsageDescription: "用相机扫描文件。" } }
  }
}
`
	got, err := Load(bytes.NewReader([]byte(hand)))
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, map[string]map[string]string{
		"de":      {"NSCameraUsageDescription": `Das "Scannen" mit der Kamera, L'appareil.`},
		"zh-Hans": {"NSCameraUsageDescription": "用相机扫描文件。"},
	}, got.Details.IOSLocalizedUsageDescriptions)
}
