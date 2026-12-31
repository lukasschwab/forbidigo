package forbidigo

import (
	"bytes"
	"fmt"
	"regexp"
	"regexp/syntax"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Pattern describes a forbidden use of an identifier.
type Pattern struct {
	// Pattern matches the literal or type-expanded source text. It must not be nil.
	Pattern *regexp.Regexp
	// Package restricts matches to a full import path. Nil matches any package.
	Package *regexp.Regexp
	// Msg optionally explains why the use is forbidden.
	Msg string
}

// UnmarshalYAML compiles a regular expression string or a mapping with keys
// p, pkg and msg. An embedded comment in the expression takes precedence over msg.
func (p *Pattern) UnmarshalYAML(value *yaml.Node) error {
	type yamlPattern struct {
		Pattern string `yaml:"p"`
		Package string `yaml:"pkg"`
		Msg     string `yaml:"msg"`
	}
	var raw yamlPattern
	if value.Kind == yaml.ScalarNode {
		if err := value.Decode(&raw.Pattern); err != nil {
			return err
		}
	} else if err := unmarshalStrict(&raw, value); err != nil {
		return err
	}
	compiled, err := compilePattern(raw.Pattern, raw.Package, raw.Msg)
	if err != nil {
		return err
	}
	*p = compiled
	return nil
}

func (p *Pattern) matches(matchTexts []string) bool {
	for _, text := range matchTexts {
		if p.Pattern.MatchString(text) {
			return true
		}
	}
	return false
}

// unmarshalStrict implements missing yaml.UnmarshalStrict in gopkg.in/yaml.v3.
// See https://github.com/go-yaml/yaml/issues/639.
// Inspired by https://github.com/ffenix113/zigbee_home/pull/68
func unmarshalStrict(to any, node *yaml.Node) error {
	buf := &bytes.Buffer{}
	if err := yaml.NewEncoder(buf).Encode(node); err != nil {
		return err
	}

	decoder := yaml.NewDecoder(buf)
	decoder.KnownFields(true)
	return decoder.Decode(to)
}

var _ yaml.Unmarshaler = &Pattern{}

// parse accepts a regular expression or, if the string starts with { or contains a line break, a
// JSON or YAML representation of a Pattern.
func parse(ptrn string) (Pattern, error) {
	if !strings.HasPrefix(strings.TrimSpace(ptrn), "{") && !strings.Contains(ptrn, "\n") {
		return compilePattern(ptrn, "", "")
	}

	var p Pattern
	if err := yaml.Unmarshal([]byte(ptrn), &p); err != nil {
		return Pattern{}, fmt.Errorf("parsing as JSON or YAML failed: %w", err)
	}
	// Empty and null documents bypass UnmarshalYAML.
	if p.Pattern == nil {
		return compilePattern("", "", "")
	}
	return p, nil
}

func compilePattern(pattern, pkg, msg string) (Pattern, error) {
	ptrnRe, err := regexp.Compile(pattern)
	if err != nil {
		return Pattern{}, fmt.Errorf("unable to compile source code pattern `%s`: %s", pattern, err)
	}
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return Pattern{}, fmt.Errorf("unable to parse source code pattern `%s`: %s", pattern, err)
	}
	if comment := extractComment(re); comment != "" {
		msg = comment
	}

	p := Pattern{Pattern: ptrnRe, Msg: msg}
	if pkg != "" {
		p.Package, err = regexp.Compile(pkg)
		if err != nil {
			return Pattern{}, fmt.Errorf("unable to compile package pattern `%s`: %s", pkg, err)
		}
	}

	return p, nil
}

// Traverse the leaf submatches in the regex tree and extract a comment, if any
// is present.
func extractComment(re *syntax.Regexp) string {
	for _, sub := range re.Sub {
		subStr := sub.String()
		if strings.HasPrefix(subStr, "#") {
			return strings.TrimSpace(strings.TrimPrefix(sub.String(), "#"))
		}
		if len(sub.Sub) > 0 {
			if comment := extractComment(sub); comment != "" {
				return comment
			}
		}
	}
	return ""
}
