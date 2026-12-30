// Package validation provides validation for data inside widgets.
package validation

import (
	"errors"
	"regexp"

	"github.com/belluikit/bellui/v2"
)

// NewRegexp creates a new validator that uses regular expression parsing.
// The validator will return nil if valid, otherwise returns an error with a reason text.
//
// Since: 1.0
func NewRegexp(regexpstr, reason string) bellui.StringValidator {
	expression, err := regexp.Compile(regexpstr)
	if err != nil {
		bellui.LogError("Regexp did not compile", err)
		return nil
	}

	err = errors.New(reason)
	return func(text string) error {
		if expression != nil && !expression.MatchString(text) {
			return err
		}

		return nil // Nothing to validate with, same as having no validator.
	}
}
