// Package link cleans links a user pastes.
package link

import (
	"net/url"
	"slices"
	"strings"
)

// trackingNames are the lower-case names of query parameters that only carry tracking.
var trackingNames = []string{
	// hh.ru
	"from", "hhtmfrom", "hhtmfromlabel", "hhtmsource", "hhtmsourcelabel",
	// ad click ids and analytics
	"gclid", "gclsrc", "dclid", "gbraid", "wbraid", "fbclid", "msclkid", "yclid", "ysclid", "ttclid", "twclid",
	"li_fat_id", "igshid", "mc_cid", "mc_eid", "_ga", "_gl", "_openstat", "_hsenc", "_hsmi", "rb_clickid",
	"oly_anon_id", "oly_enc_id",
	// LinkedIn
	"trk", "trkinfo", "trackingid", "refid", "lipi", "ebp", "originalsubdomain",
	// generic referral labels and job boards
	"ref", "ref_src", "ref_url", "referrer", "gh_src", "lever-origin", "lever-source", "lever-source[]",
}

var trackingPrefixes = []string{"utm_", "pk_", "mtm_"}

// Clean removes the tracking parameters of a link and leaves everything else as it was written.
func Clean(link string) string {
	// A "?" after "#" belongs to the page itself: some sites keep the address of a vacancy there
	page := len(link)
	if at := strings.Index(link, "#"); at >= 0 {
		page = at
	}
	address, query, found := strings.Cut(link[:page], "?")
	if !found {
		return link
	}
	// Split by hand: encoding a parsed query again would rewrite the parameters that stay
	kept := slices.DeleteFunc(strings.Split(query, "&"), func(pair string) bool {
		name, _, _ := strings.Cut(pair, "=")
		return name == "" || isTracking(name)
	})
	if len(kept) > 0 {
		address += "?" + strings.Join(kept, "&")
	}
	return address + link[page:]
}

func isTracking(name string) bool {
	if decoded, err := url.QueryUnescape(name); err == nil {
		name = decoded
	}
	name = strings.ToLower(name)
	return slices.Contains(trackingNames, name) ||
		slices.ContainsFunc(trackingPrefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}
