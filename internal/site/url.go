package site

import (
	"net/url"
	"strings"
)

// escapeURLPath escapes each segment of a slash-joined path for use in a URL,
// leaving the separators intact. Playlist paths come from YAML filename stems,
// so a space or # must be encoded: a raw space is not a legal URI and a raw #
// starts a fragment. On-disk paths are never passed through this function.
func escapeURLPath(p string) string {
	p = strings.Trim(p, "/")
	if p == "" {
		return ""
	}
	segments := strings.Split(p, "/")
	for i := range segments {
		segments[i] = url.PathEscape(segments[i])
	}
	return strings.Join(segments, "/")
}

// rootHref returns a root-relative, escaped URL for a hub-relative path.
func rootHref(rel string) string {
	return "/" + escapeURLPath(rel)
}

// nodeHref returns the absolute-from-root directory URL for a node path.
func nodeHref(p string) string {
	if escapeURLPath(p) == "" {
		return "/"
	}
	return rootHref(p) + "/"
}

// joinURL appends a hub-relative, possibly unsafe path to an absolute base URL.
func joinURL(base, rel string) string {
	return strings.TrimRight(base, "/") + "/" + escapeURLPath(rel)
}

// URLPath is the escaped, slash-joined path used in links. Templates use it
// instead of Path, which stays the on-disk path.
func (n *Node) URLPath() string {
	return escapeURLPath(n.Path)
}
