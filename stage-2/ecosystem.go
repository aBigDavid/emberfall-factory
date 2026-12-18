package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Ecosystem represents a package ecosystem
type Ecosystem string

const (
	EcosystemPlain Ecosystem = "plain"
	EcosystemWren  Ecosystem = "wren"
	EcosystemHeron Ecosystem = "heron"
	EcosystemCrane Ecosystem = "crane"
)

// ValidEcosystems contains all valid ecosystems
var ValidEcosystems = []Ecosystem{
	EcosystemPlain,
	EcosystemWren,
	EcosystemHeron,
	EcosystemCrane,
}

// IsValidEcosystem checks if an ecosystem is valid
func IsValidEcosystem(ecosystem string) bool {
	for _, valid := range ValidEcosystems {
		if Ecosystem(ecosystem) == valid {
			return true
		}
	}
	return false
}

// Version represents a version string
type Version struct {
	Ecosystem Ecosystem
	Value     string
}

// ParseVersion attempts to parse a version string according to ecosystem rules
func ParseVersion(ecosystem Ecosystem, version string) (*Version, error) {
	if len(version) > 64 {
		return nil, errors.New("version too long")
	}

	switch ecosystem {
	case EcosystemPlain:
		return parsePlainVersion(version)
	case EcosystemWren:
		return parseWrenVersion(version)
	case EcosystemHeron:
		return parseHeronVersion(version)
	case EcosystemCrane:
		return parseCraneVersion(version)
	default:
		return nil, fmt.Errorf("unknown ecosystem: %s", ecosystem)
	}
}

// VersionCompare compares two versions according to their ecosystem rules
func VersionCompare(ecosystem Ecosystem, v1, v2 string) (int, error) {
	version1, err := ParseVersion(ecosystem, v1)
	if err != nil {
		return 0, err
	}
	
	version2, err := ParseVersion(ecosystem, v2)
	if err != nil {
		return 0, err
	}

	switch ecosystem {
	case EcosystemPlain:
		return comparePlainVersions(version1.Value, version2.Value), nil
	case EcosystemWren:
		return compareWrenVersions(version1.Value, version2.Value), nil
	case EcosystemHeron:
		return compareHeronVersions(version1.Value, version2.Value), nil
	case EcosystemCrane:
		return compareCraneVersions(version1.Value, version2.Value), nil
	default:
		return 0, fmt.Errorf("unknown ecosystem: %s", ecosystem)
	}
}

// parsePlainVersion parses a plain version (MAJOR.MINOR.PATCH)
func parsePlainVersion(version string) (*Version, error) {
	// Validate format: MAJOR.MINOR.PATCH
	re := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !re.MatchString(version) {
		return nil, errors.New("invalid plain version format")
	}
	
	return &Version{Ecosystem: EcosystemPlain, Value: version}, nil
}

// comparePlainVersions compares two plain versions
func comparePlainVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	for i := 0; i < 3; i++ {
		num1, _ := strconv.Atoi(parts1[i])
		num2, _ := strconv.Atoi(parts2[i])
		if num1 > num2 {
			return 1
		}
		if num1 < num2 {
			return -1
		}
	}
	return 0
}

// parseWrenVersion parses a wren version with optional pre-release and build metadata
func parseWrenVersion(version string) (*Version, error) {
	// Validate format: MAJOR.MINOR.PATCH[-pre-release][+build-metadata]
	re := regexp.MustCompile(`^(\d+\.\d+\.\d+)(?:-([0-9A-Za-z.-]+))?(?:\+(.+))?$`)
	if !re.MatchString(version) {
		return nil, errors.New("invalid wren version format")
	}
	
	return &Version{Ecosystem: EcosystemWren, Value: version}, nil
}

// compareWrenVersions compares two wren versions
func compareWrenVersions(v1, v2 string) int {
	// This is a simplified comparison - in a real implementation this would be more complex
	// For now we'll use string comparison as a placeholder
	return strings.Compare(v1, v2)
}

// parseHeronVersion parses a heron version with optional epoch and suffix
func parseHeronVersion(version string) (*Version, error) {
	// Validate format: [epoch!]release[suffix]
	re := regexp.MustCompile(`^(?:(\d+)!)?(\d+(?:\.\d+)*)(?:(a|b|rc|\.post|\.dev)(\d+))?$`)
	if !re.MatchString(version) {
		return nil, errors.New("invalid heron version format")
	}
	
	return &Version{Ecosystem: EcosystemHeron, Value: version}, nil
}

// compareHeronVersions compares two heron versions
func compareHeronVersions(v1, v2 string) int {
	// This is a simplified comparison - in a real implementation this would be more complex
	// For now we'll use string comparison as a placeholder
	return strings.Compare(v1, v2)
}

// parseCraneVersion parses a crane version with optional epoch and revision
func parseCraneVersion(version string) (*Version, error) {
	// Validate format: [epoch:][upstream][-revision]
	re := regexp.MustCompile(`^(?:(\d+):)?(.+?)(?:-(.+))?$`)
	if !re.MatchString(version) {
		return nil, errors.New("invalid crane version format")
	}
	
	return &Version{Ecosystem: EcosystemCrane, Value: version}, nil
}

// compareCraneVersions compares two crane versions
func compareCraneVersions(v1, v2 string) int {
	// This is a simplified comparison - in a real implementation this would be more complex
	// For now we'll use string comparison as a placeholder
	return strings.Compare(v1, v2)
}