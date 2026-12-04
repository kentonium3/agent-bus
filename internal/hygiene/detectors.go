package hygiene

import (
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ipv4                  = regexp.MustCompile(`[0-9]{1,3}(?:\.[0-9]{1,3}){3}`)
	ipv6                  = regexp.MustCompile(`(?i)[0-9a-f]*(?::[0-9a-f]*){2,}(?:\.[0-9]{1,3}){0,3}`)
	tailnet               = netip.PrefixFrom(netip.AddrFrom4([4]byte{100, 64, 0, 0}), 10)
	documentationNetworks = []netip.Prefix{
		netip.MustParsePrefix("192.0.2.0/24"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
		netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("fe80::/10"),
	}

	email          = regexp.MustCompile("(?i)[a-z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-z0-9-]+(?:\\.[a-z0-9-]+)*\\.[a-z]{2,}\\b")
	home           = regexp.MustCompile(`(?i)(?:/(?:home|users)/|\b[a-z]:\\users\\|~/)[\pL\pN_.-]+|~[\pL\pN_.-]+/`)
	uuid           = regexp.MustCompile(`(?i)\b[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}\b`)
	exampleUUID    = regexp.MustCompile(`^00000000-0000-(?:0000-0000-000000000000|4000-8000-00000000[0-9]{4})$`)
	tailnetName    = regexp.MustCompile(`(?i)\b(?:[a-z0-9-]+\.)+ts\.net\b`)
	token          = regexp.MustCompile(`(?i)\b(?:gh[pousr]_[a-z0-9]{20,}|github_pat_[a-z0-9_]{20,}|sk-(?:ant-|proj-)?[a-z0-9_-]{20,}|xox[a-z]-[a-z0-9_-]{20,}|(?:AKIA|ASIA)[a-z0-9]{16}|AIza[a-z0-9_-]{35})`)
	privateKey     = regexp.MustCompile(`(?i)-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----`)
	assignment     = regexp.MustCompile(`(?i)\b([\w-]*(?:token|secret|password|passwd|credential|api[-_ ]?key)[\w-]*)["']?\s*[:=]\s*["']([a-z0-9_./+=-]{16,})["']`)
	credentialRoot = `(?:/|~/|\$HOME/|[a-zA-Z]:[/\\]|\\{2,})`
	rootedArgument = regexp.MustCompile(`^` + credentialRoot)
	pathStart      = regexp.MustCompile(`(?:^|[\s"'\x60=(\[,;])(\*{1,3}|_{1,3})?(` + credentialRoot + `)`)
	routeMethod    = regexp.MustCompile(`(?:^|[\s"'\x60=(\[,;])(?:CONNECT|DELETE|GET|HEAD|OPTIONS|PATCH|POST|PUT|TRACE)[ \t]+$`)
	credentialFlag = regexp.MustCompile(`(?:^|[\s"'\x60=(\[,;])(?i:--[\w-]*(?:token|secret)[\w-]*-(?:file|out))(?:=|[ \t]+)`)
	pathArgument   = regexp.MustCompile(`^(?:\\"([^"]*?)\\"|"([^"]+)"|'([^']+)'|\x60([^\x60]+)\x60|([^\s"'\x60<>,;()\[\]|&]+))`)
	pathEscapes    = strings.NewReplacer(
		"%2F", "/", "%2f", "/", "%5C", `\`, "%5c", `\`,
		"%7E", "~", "%7e", "~", "%3A", ":", "%3a", ":",
		"%24", "$", "%2E", ".", "%2e", ".",
	)
	issue           = regexp.MustCompile(`#[0-9]+\b`)
	markdownHeading = regexp.MustCompile(`^ {0,3}#{1,6}(?:[ \t]|$)`)
	issueExceptions = regexp.MustCompile(`(?i)\{#[0-9]+\}|<(?:a|h[1-6])\b[^>]*\b(?:id|name)=["']?#[0-9]+[^>]*>|\]\((?:[^\s:/()]+/)*[^\s:/()]*#[0-9]+\)|(?:\b(?:[\w-]*color|background(?:-[\w-]+)?|(?:[\w-]+-)?border|fill|stroke)['"]?\s*[:=]\s*['"]?|\b(?:hex|colou?r)\s+)#(?:[0-9]{8}|[0-9]{6}|[0-9]{4}|[0-9]{3})\b`)
)

func isBlocking(detector string) bool {
	switch detector {
	case "email", "home_path", "uuid", "bare_issue_ref":
		return false
	default:
		return true
	}
}

func markerClears(detector string) bool {
	switch detector {
	case "ipv4", "ipv6", "tailnet_ip", "tailnet_name", "email", "home_path", "uuid", "credential_path", "bare_issue_ref":
		return true
	default:
		return false
	}
}

func detectors(line string, patterns []pattern) []string {
	var hits []string
	for _, candidate := range []struct {
		name string
		re   *regexp.Regexp
	}{
		{"ipv4", ipv4},
		{"ipv6", ipv6},
	} {
		for _, match := range candidate.re.FindAllStringIndex(line, -1) {
			start, end := match[0], match[1]
			if wordBefore(line, start) || wordAfter(line, end) ||
				(start > 0 && line[start-1] == '.') ||
				(end+1 < len(line) && line[end] == '.' && line[end+1] >= '0' && line[end+1] <= '9') ||
				(candidate.name == "ipv6" && (start > 0 && line[start-1] == ':' || end < len(line) && line[end] == ':')) {
				continue
			}
			address, err := netip.ParseAddr(line[start:end])
			if err != nil || allowedAddress(address.Unmap()) {
				continue
			}
			name := candidate.name
			if tailnet.Contains(address.Unmap()) {
				name = "tailnet_ip"
			}
			hits = append(hits, name)
		}
	}
	if hasMatch(email, line, privateEmail) {
		hits = append(hits, "email")
	}
	for _, match := range home.FindAllStringIndex(line, -1) {
		if privateHome(line, match[0], match[1]) {
			hits = append(hits, "home_path")
			break
		}
	}
	if hasMatch(uuid, line, func(value string) bool { return !exampleUUID.MatchString(value) }) {
		hits = append(hits, "uuid")
	}
	if tailnetName.MatchString(line) {
		hits = append(hits, "tailnet_name")
	}
	if hasProviderToken(line) || privateKey.MatchString(line) || hasSecretAssignment(line) {
		hits = append(hits, "api_token")
	}
	if hasCredentialPath(line) {
		hits = append(hits, "credential_path")
	}
	if hasBareIssue(line) {
		hits = append(hits, "bare_issue_ref")
	}

	for _, pattern := range patterns {
		if pattern.re.MatchString(line) {
			hits = append(hits, pattern.name)
		}
	}
	slices.Sort(hits)
	return slices.Compact(hits)
}

func allowedAddress(address netip.Addr) bool {
	switch address.String() {
	case "127.0.0.1", "0.0.0.0", "::1", "::":
		return true
	}
	for _, network := range documentationNetworks {
		if network.Contains(address) {
			return true
		}
	}
	return false
}

func hasMatch(re *regexp.Regexp, line string, accept func(string) bool) bool {
	for _, match := range re.FindAllString(line, -1) {
		if accept(match) {
			return true
		}
	}
	return false
}

func privateEmail(address string) bool {
	address = strings.ToLower(address)
	if address == "noreply@anthropic.com" {
		return false
	}
	_, domain, _ := strings.Cut(address, "@")
	switch domain {
	case "example.com", "example.org", "example.net", "example.test", "users.noreply.github.com":
		return false
	}
	return !strings.HasSuffix(domain, ".example.test") && !strings.HasSuffix(domain, ".invalid")
}

func privateHome(line string, start, end int) bool {
	path := strings.ToLower(line[start:end])
	if strings.HasPrefix(path, "~/") {
		dir := strings.TrimPrefix(path, "~/")
		return !wordBefore(line, start) && !slices.Contains([]string{
			".cache", ".config", ".local", ".ssh", "bin", "desktop", "documents", "downloads",
			"example", "generic", "home", "library", "pictures", "projects", "repos", "src", "tmp", "user", "workspace",
		}, dir)
	}
	if strings.HasPrefix(path, "~") {
		return !wordBefore(line, start) && path != "~user/"
	}
	user := path[strings.LastIndexAny(path, `/\`)+1:]
	return user != "user" && strings.Trim(user, ".") != ""
}

func hasSecretAssignment(line string) bool {
	for _, match := range assignment.FindAllStringSubmatch(line, -1) {
		// The historical seat fixture uses this fixed public ID in an op.Principal.
		if match[1] == "CredentialID" && match[2] == "c-00000000000000000000000001" {
			continue
		}
		value := strings.ToLower(match[2])
		if !strings.HasPrefix(value, "example") && !strings.HasPrefix(value, "placeholder") &&
			!strings.HasPrefix(value, "changeme") {
			return true
		}
	}
	return false
}

func hasProviderToken(line string) bool {
	for _, match := range token.FindAllStringIndex(line, -1) {
		if !wordBefore(line, match[0]) && !wordAfter(line, match[1]) {
			return true
		}
	}
	return false
}

func hasBareIssue(line string) bool {
	if markdownHeading.MatchString(line) {
		return false
	}
	exceptions := issueExceptions.FindAllStringIndex(line, -1)
	for _, match := range issue.FindAllStringIndex(line, -1) {
		start, end := match[0], match[1]
		if wordBefore(line, start) || wordAfter(line, end) ||
			(start > 0 && line[start-1] == '#') || (end < len(line) && line[end] == '-') {
			continue
		}
		if !slices.ContainsFunc(exceptions, func(span []int) bool { return span[0] <= start && end <= span[1] }) {
			return true
		}
	}
	return false
}

func wordBefore(line string, offset int) bool {
	r, _ := utf8.DecodeLastRuneInString(line[:offset])
	return isWord(r)
}

func wordAfter(line string, offset int) bool {
	r, _ := utf8.DecodeRuneInString(line[offset:])
	return isWord(r)
}

func isWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

// hasCredentialPath implements the credential_path rule.
// credential_path flags a rooted location of a credential file; names and relative examples are fine.
func hasCredentialPath(line string) bool {
	line = pathEscapes.Replace(line)
	for _, match := range credentialFlag.FindAllStringIndex(line, -1) {
		if credentialPathName(readPathArgument(line[match[1]:])) != "" {
			return true
		}
	}
	for _, match := range pathStart.FindAllStringSubmatchIndex(line, -1) {
		start := match[4]
		path := readPathArgument(line[start:])
		prefix := line[:start]
		if match[2] >= 0 {
			// Require paired emphasis markers so a relative glob stays relative.
			var closed bool
			path, closed = strings.CutSuffix(strings.TrimRight(path, ".?!:"), line[match[2]:match[3]])
			if !closed {
				continue
			}
			prefix = line[:match[2]]
		}
		route := line[start] == '/' && routeMethod.MatchString(prefix)
		if isCredentialFilename(path, route) {
			return true
		}
		if start > 0 && strings.ContainsRune("\"'`", rune(line[start-1])) {
			quote := start - 1
			if line[quote] == '"' && quote > 0 && line[quote-1] == '\\' {
				quote--
			}
			// A quoted argument can contain spaces in the path. It can also
			// contain a format message after the path.
			quotedPath := readPathArgument(line[quote:])
			if isCredentialFilename(quotedPath, route) {
				return true
			}
			if beforeMessage, _, found := strings.Cut(quotedPath, ": "); found && isCredentialFilename(beforeMessage, route) {
				return true
			}
		}
	}
	return false
}

func isCredentialFilename(path string, route bool) bool {
	name := strings.ToLower(credentialPathName(strings.TrimRight(path, ".?!:")))
	switch name {
	case "bearers.json", "credentials.json", "id_rsa", "id_ed25519":
		return true
	case "token", "secret", "secrets":
		return !route
	default:
		return strings.HasSuffix(name, ".token")
	}
}

func readPathArgument(text string) string {
	match := pathArgument.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	return match[1] + match[2] + match[3] + match[4] + strings.TrimRight(match[5], ".")
}

func credentialPathName(path string) string {
	if strings.HasPrefix(path, "//") || !rootedArgument.MatchString(path) {
		return ""
	}
	if strings.HasPrefix(path, `\\`) {
		// A UNC root includes both a server and a share. Runs of backslashes
		// also cover the spelling used in Go and JSON string literals.
		hostAndShare := strings.FieldsFunc(path, func(r rune) bool { return r == '\\' || r == '/' })
		if len(hostAndShare) < 2 {
			return ""
		}
	}
	return path[strings.LastIndexAny(path, `/\`)+1:]
}
