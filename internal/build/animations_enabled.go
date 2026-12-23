//go:build !no_animations && !tamago && !noos && !tinygo

package build

// NoAnimations is true if the application was built without animations: by
// passing the no_animations build tag, or for the embedded driver, which runs
// none. A pop-up that faded there would never show, nor leave (#2063).
const NoAnimations = false
