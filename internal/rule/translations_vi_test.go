package rule

import (
	"testing"

	"github.com/libtnb/assert/check"
	"github.com/libtnb/validator/translations"
)

func TestValidatorTranslationsViCoversAllKeys(t *testing.T) {
	zh := translations.ZhHans()
	vi := ValidatorTranslationsVi()

	for k := range zh {
		v, ok := vi[k]
		check.True(t, ok, "missing Vietnamese translation for rule %q", k)
		check.NotEmpty(t, v, "empty Vietnamese translation for rule %q", k)
	}
}
