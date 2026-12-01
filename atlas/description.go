// SPDX-License-Identifier: LGPL-3.0-or-later

package atlas

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/czerwonk/atlas_exporter/config"
	log "github.com/sirupsen/logrus"
)

const (
	measurementURL  = "https://atlas.ripe.net/api/v2/measurements/%s/"
	lookupTimeout   = 5 * time.Second
	failedLookupTTL = 5 * time.Minute

	// maxDescriptionLength bounds the label value size, counted in runes.
	maxDescriptionLength = 128
)

type descriptionCacheEntry struct {
	description string
	expires     time.Time // zero means the entry never expires
}

var (
	descriptionMu    sync.Mutex
	descriptionCache = map[string]descriptionCacheEntry{}

	// fetchDescription is a variable so tests can replace it.
	fetchDescription = fetchDescriptionFromAPI
)

// descriptionFor returns the description of a measurement for use as the
// `description` label. It is empty unless description_label is enabled. A
// successful lookup is cached for the life of the process, a failed one for
// failedLookupTTL.
func descriptionFor(id string, cfg *config.Config) string {
	if cfg == nil || !cfg.DescriptionLabel {
		return ""
	}

	descriptionMu.Lock()
	defer descriptionMu.Unlock()

	if e, found := descriptionCache[id]; found && (e.expires.IsZero() || time.Now().Before(e.expires)) {
		return e.description
	}

	desc, err := fetchDescription(id)
	if err != nil {
		log.Warnf("Could not retrieve description of measurement #%s: %v", id, err)
		descriptionCache[id] = descriptionCacheEntry{expires: time.Now().Add(failedLookupTTL)}
		return ""
	}

	desc = sanitizeDescription(desc)
	descriptionCache[id] = descriptionCacheEntry{description: desc}

	return desc
}

// sanitizeDescription makes a description safe to use as a label value: valid
// UTF-8, surrounding whitespace trimmed, truncated to maxDescriptionLength runes.
func sanitizeDescription(desc string) string {
	desc = strings.TrimSpace(strings.ToValidUTF8(desc, "�"))

	if r := []rune(desc); len(r) > maxDescriptionLength {
		desc = string(r[:maxDescriptionLength])
	}

	return desc
}

func fetchDescriptionFromAPI(id string) (string, error) {
	c := &http.Client{Timeout: lookupTimeout}

	resp, err := c.Get(fmt.Sprintf(measurementURL, id))
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	var body struct {
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}

	if body.Description == nil {
		return "", nil
	}

	return *body.Description, nil
}
