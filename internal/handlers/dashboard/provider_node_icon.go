package dashboard

import (
	"encoding/base64"
	"errors"
	"strings"
)

// Custom provider node icons (operator-requested, not upstream parity).
//
// A node may carry an `icon` in its data blob: either an absolute http(s)
// URL the dashboard loads as an <img>, or a data:image/...;base64 URI for
// an uploaded logo. The dashboard downscales uploads client-side, so the
// cap here is a storage/abuse bound, not the expected size.
const (
	// maxProviderNodeIconDataURI bounds the whole data URI. 256 KiB of
	// base64 text is ~192 KiB of image, far above a 128x128 logo.
	maxProviderNodeIconDataURI = 256 * 1024
	// maxProviderNodeIconURL bounds a remote icon URL.
	maxProviderNodeIconURL = 2048
)

var providerNodeIconMediaTypes = map[string]bool{
	"image/png":     true,
	"image/jpeg":    true,
	"image/webp":    true,
	"image/svg+xml": true,
	"image/gif":     true,
}

// validateProviderNodeIcon checks a candidate icon value. Empty is valid
// and means "no custom icon" (the dashboard falls back to the generic
// compatible-endpoint artwork). Anything else must be an absolute http(s)
// URL or a base64 image data URI of an allowed media type.
func validateProviderNodeIcon(icon string) error {
	icon = strings.TrimSpace(icon)
	if icon == "" {
		return nil
	}
	if strings.HasPrefix(icon, "data:") {
		return validateProviderNodeIconDataURI(icon)
	}
	if len(icon) > maxProviderNodeIconURL {
		return errors.New("icon URL is too long")
	}
	if !isValidHTTPURL(icon) {
		return errors.New("icon must be an absolute http(s) URL or an image data URI")
	}
	return nil
}

func validateProviderNodeIconDataURI(icon string) error {
	if len(icon) > maxProviderNodeIconDataURI {
		return errors.New("icon image is too large (max 256KB)")
	}
	meta, payload, ok := strings.Cut(strings.TrimPrefix(icon, "data:"), ",")
	if !ok {
		return errors.New("icon data URI is malformed")
	}
	mediaType, encoding, ok := strings.Cut(meta, ";")
	if !ok || encoding != "base64" || !providerNodeIconMediaTypes[strings.ToLower(mediaType)] {
		return errors.New("icon must be a base64 png, jpeg, webp, svg or gif image")
	}
	if payload == "" {
		return errors.New("icon data URI is empty")
	}
	if _, err := base64.StdEncoding.DecodeString(payload); err != nil {
		return errors.New("icon data URI is not valid base64")
	}
	return nil
}
