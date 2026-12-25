package mobile

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Android refuses an update signed with another certificate, so a change of a
// single byte here makes everyone uninstall their debug apps, data included.
// That is why its SHA-1 signature stays (#1860); see writeDebugSigningFiles.
func TestDebugCertificateNeverChanges(t *testing.T) {
	_, cert, cleanup, err := writeDebugSigningFiles()
	require.NoError(t, err)
	defer cleanup()
	der, err := os.ReadFile(cert)
	require.NoError(t, err)
	sum := sha256.Sum256(der)
	assert.Equal(t, "8898f494dd9c7e0ac873fb2d2917ba0cb8f801c4d6ad107140c71ec9d2c0669e", hex.EncodeToString(sum[:]))
}
