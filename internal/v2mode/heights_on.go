//go:build v2heights

package v2mode

// Heights says whether answers to HeightForWidth are kept; it needs Tree and Layout.
const Heights = Tree && Layout
