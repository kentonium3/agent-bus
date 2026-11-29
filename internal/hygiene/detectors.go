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

	email           = regexp.MustCompile("(?i)[a-z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-z0-9-]+(?:\\.[a-z0-9-]+)*\\.[a-z]{2,}\\b")
	home            = regexp.MustCompile(`(?i)(?:/(?:home|users)/|\b[a-z]:\\users\\|~/)[\pL\pN_.-]+|~[\pL\pN_.-]+/`)
	uuid            = regexp.MustCompile(`(?i)\b[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}\b`)
	exampleUUID     = regexp.MustCompile(`^00000000-0000-(?:0000-0000-000000000000|4000-8000-00000000[0-9]{4})$`)
	tailnetName     = regexp.MustCompile(`(?i)\b(?:[a-z0-9-]+\.)+ts\.net\b`)
	token           = regexp.MustCompile(`(?i)\b(?:gh[pousr]_[a-z0-9]{20,}|github_pat_[a-z0-9_]{20,}|sk-(?:ant-|proj-)?[a-z0-9_-]{20,}|xox[a-z]-[a-z0-9_-]{20,}|(?:AKIA|ASIA)[a-z0-9]{16}|AIza[a-z0-9_-]{35})`)
	privateKey      = regexp.MustCompile(`(?i)-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----`)
	assignment      = regexp.MustCompile(`(?i)\b[\w-]*(?:token|secret|password|passwd|credential|api[-_ ]?key)[\w-]*["']?\s*[:=]\s*["']([a-z0-9_./+=-]{16,})["']`)
	credentialPath  = regexp.MustCompile(`(?i)(?:--[\w-]*(?:token|secret)[\w-]*-(?:file|out)(?:=|[ \t]+)[^\s$<>]*[/\\][^\s$<>]*|[\w.-]+\.token|bearers\.json|credentials\.json|id_(?:rsa|ed25519)|\.net` + `rc)|(?:\.config|config|\$XDG_CONFIG_HOME|\$\{XDG_CONFIG_HOME\})[/\\](?:[\w.-]+[/\\])*tokens?\b`)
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
	for _, match := range credentialPath.FindAllStringIndex(line, -1) {
		start, end := match[0], match[1]
		if strings.EqualFold(line[start:end], "bearers.json") && !rootedPath(line[:start]) {
			continue
		}
		if !codeToken(line, start, end) && !wordBefore(line, start) && !wordAfter(line, end) &&
			(start == 0 || !strings.ContainsRune(".-", rune(line[start-1]))) &&
			(end == len(line) || line[end] != '-') &&
			(end == len(line) || line[end] != '.' || !wordAfter(line, end+1)) {
			hits = append(hits, "credential_path")
			break
		}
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
		value := strings.ToLower(match[1])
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

// rootedPath reports whether the path-like text ending the prefix is absolute,
// home-relative or drive-rooted, so placeholder and repository-relative paths
// to the bearer store are not mistaken for a real one.
func rootedPath(prefix string) bool {
	field := prefix[strings.LastIndexAny(prefix, " \t\"'`(<=")+1:]
	if field == "" || !strings.ContainsAny(field[len(field)-1:], `/\\`) {
		return false
	}
	return field[0] == '/' || field[0] == '~' || len(field) > 2 && field[1] == ':' && unicode.IsLetter(rune(field[0]))
}

// codeToken reports whether a name-dot-token match is a Go-style identifier
// access (dec.Token(), Decoder.Token) rather than a *.token filename: a call
// with an open parenthesis, or a capitalised Token with no path separator
// before it.
func codeToken(line string, start, end int) bool {
	match := line[start:end]
	if !strings.HasSuffix(strings.ToLower(match), ".token") {
		return false
	}
	if end < len(line) && line[end] == '(' {
		return true
	}
	return strings.HasSuffix(match, ".Token") && (start == 0 || !strings.ContainsRune(`/\\`, rune(line[start-1])))
}
