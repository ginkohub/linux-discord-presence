package activity

import (
	"bufio"
	"os"
	"strings"
)

// detectEnvironmentName returns the distro name from /etc/os-release, such as
// "Debian GNU/Linux 13 (trixie)".
func detectEnvironmentName() string {
	if name := detectDistroName(); name != "" {
		return name
	}
	return "Linux Desktop"
}

func detectDistroID() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "ID=") {
			return strings.ToLower(strings.Trim(strings.TrimPrefix(line, "ID="), `"'`))
		}
	}
	return ""
}

func detectDistroName() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return ""
	}
	defer f.Close()

	var name, version, versionID, prettyName string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch {
		case strings.HasPrefix(line, "PRETTY_NAME="):
			prettyName = strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"'`)
		case strings.HasPrefix(line, "NAME="):
			name = strings.Trim(strings.TrimPrefix(line, "NAME="), `"'`)
		case strings.HasPrefix(line, "VERSION="):
			version = strings.Trim(strings.TrimPrefix(line, "VERSION="), `"'`)
		case strings.HasPrefix(line, "VERSION_ID="):
			versionID = strings.Trim(strings.TrimPrefix(line, "VERSION_ID="), `"'`)
		}
	}
	return distroName(prettyName, name, firstNonEmpty(version, versionID))
}

// distroName prefers the full PRETTY_NAME and falls back to NAME plus a version.
func distroName(prettyName, name, version string) string {
	if prettyName != "" {
		return prettyName
	}
	if name != "" && version != "" {
		return name + " " + version
	}
	return name
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
