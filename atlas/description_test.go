// SPDX-License-Identifier: LGPL-3.0-or-later

package atlas

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/czerwonk/atlas_exporter/config"
	"github.com/stretchr/testify/assert"
)

func TestSanitizeDescription(t *testing.T) {
	assert.Equal(t, "[atlasctl:a:b]", sanitizeDescription("  [atlasctl:a:b]\n"))
	assert.Equal(t, "", sanitizeDescription(""))

	long := sanitizeDescription(strings.Repeat("ä", 200))
	assert.Equal(t, maxDescriptionLength, utf8.RuneCountInString(long))
	assert.True(t, utf8.ValidString(long))

	assert.True(t, utf8.ValidString(sanitizeDescription("a\xffb")))
}

func TestDescriptionFor(t *testing.T) {
	orig := fetchDescription
	defer func() { fetchDescription = orig }()

	calls := 0
	fetchDescription = func(id string) (string, error) {
		calls++
		if id == "bad" {
			return "", errors.New("boom")
		}
		return "[atlasctl:n:c]", nil
	}

	off := &config.Config{}
	assert.Equal(t, "", descriptionFor("1", off))
	assert.Equal(t, 0, calls, "disabled by default")

	var nilCfg *config.Config
	assert.Equal(t, "", descriptionFor("1", nilCfg))

	on := &config.Config{DescriptionLabel: true}
	assert.Equal(t, "[atlasctl:n:c]", descriptionFor("100", on))
	assert.Equal(t, "[atlasctl:n:c]", descriptionFor("100", on))
	assert.Equal(t, 1, calls, "success is cached")

	assert.Equal(t, "", descriptionFor("bad", on))
	assert.Equal(t, "", descriptionFor("bad", on))
	assert.Equal(t, 2, calls, "failure is negatively cached")
}
