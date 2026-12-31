package forbidigo

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestParseValidPatterns(t *testing.T) {
	for _, tc := range []struct {
		name            string
		ptrn            string
		expectedComment string
		expectedPattern string
		expectedPackage string
	}{
		{
			name: "simple expression, no comment",
			ptrn: `fmt\.Errorf`,
		},
		{
			name: "anchored expression, no comment",
			ptrn: `^fmt\.Errorf$`,
		},
		{
			name:            "contains multiple subexpression, with comment",
			ptrn:            `(f)mt\.Errorf(# a comment)?`,
			expectedComment: "a comment",
		},
		{
			name:            "simple expression with comment",
			ptrn:            `fmt\.Println(# Please don't use this!)?`,
			expectedComment: "Please don't use this!",
		},
		{
			name:            "deeply nested expression with comment",
			ptrn:            `fmt\.Println((((# Please don't use this!))))?`,
			expectedComment: "Please don't use this!",
		},
		{
			name:            "anchored expression with comment",
			ptrn:            `^fmt\.Println(# Please don't use this!)?$`,
			expectedComment: "Please don't use this!",
		},
		{
			name:            "match import",
			ptrn:            `{p: "^fmt\\.Println$"}`,
			expectedPattern: `^fmt\.Println$`,
		},
		{
			name: "match import with YAML",
			ptrn: `{msg: hello world,
p: ^fmt\.Println$
}`,
			expectedComment: "hello world",
			expectedPattern: `^fmt\.Println$`,
		},
		{
			name:            "match import with YAML, no line breaks",
			ptrn:            `{p: ^fmt\.Println$}`,
			expectedPattern: `^fmt\.Println$`,
		},
		{
			name: "simple YAML",
			ptrn: `p: ^fmt\.Println$
`,
			expectedPattern: `^fmt\.Println$`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ptrn, err := parse(tc.ptrn)
			require.Nil(t, err)
			expectedPattern := tc.expectedPattern
			if expectedPattern == "" {
				expectedPattern = tc.ptrn
			}
			assert.Equal(t, expectedPattern, ptrn.Pattern.String(), "pattern")
			if tc.expectedPackage == "" {
				assert.Nil(t, ptrn.Package)
			} else {
				assert.Equal(t, tc.expectedPackage, ptrn.Package.String(), "package RE")
			}
			assert.Equal(t, tc.expectedComment, ptrn.Msg, "comment")
		})
	}
}

func TestParseInvalidPattern_ReturnsError(t *testing.T) {
	_, err := parse(`fmt\`)
	assert.NotNil(t, err)
}

func TestUnmarshalYAML(t *testing.T) {
	for _, tc := range []struct {
		name            string
		yaml            string
		expectedErr     string
		expectedComment string
		expectedPattern string
	}{
		{
			name: "string: simple expression, no comment",
			yaml: `fmt\.Errorf`,
		},
		{
			name:            "string: contains multiple subexpression, with comment",
			yaml:            `(f)mt\.Errorf(# a comment)?`,
			expectedComment: "a comment",
		},
		{
			name:            "struct: simple expression, no comment",
			yaml:            `p: fmt\.Errorf`,
			expectedPattern: `fmt\.Errorf`,
		},
		{
			name:            "match import with YAML",
			yaml:            `p: ^fmt\.Println$	`,
			expectedPattern: `^fmt\.Println$`,
		},
		{
			name:        "string: invalid regexp",
			yaml:        `fmt\`,
			expectedErr: "unable to compile source code pattern `fmt\\`: error parsing regexp: trailing backslash at end of expression: ``",
		},
		{
			name:        "struct: invalid regexp",
			yaml:        `p: fmt\	`,
			expectedErr: "unable to compile source code pattern `fmt\\`: error parsing regexp: trailing backslash at end of expression: ``",
		},
		{
			name: "invalid struct",
			yaml: `Foo: bar`,
			expectedErr: `yaml: unmarshal errors:
  line 1: field Foo not found in type forbidigo.yamlPattern`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p Pattern
			err := yaml.Unmarshal([]byte(tc.yaml), &p)
			if tc.expectedErr == "" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				require.Equal(t, tc.expectedErr, err.Error())
				return
			}
			expectedPattern := tc.expectedPattern
			if expectedPattern == "" {
				expectedPattern = tc.yaml
			}
			assert.Equal(t, expectedPattern, p.Pattern.String(), "pattern")
			assert.Equal(t, tc.expectedComment, p.Msg, "comment")
		})
	}
}

func TestUnmarshalPatterns(t *testing.T) {
	var patterns []Pattern
	err := yaml.Unmarshal([]byte(`
- ^print$
- p: ^fmt\.Println(# use logging)?$
  pkg: ^fmt$
  msg: overridden
`), &patterns)
	require.NoError(t, err)
	require.Len(t, patterns, 2)
	assert.True(t, patterns[0].Pattern.MatchString("print"))
	assert.Nil(t, patterns[0].Package)
	assert.True(t, patterns[1].Pattern.MatchString("fmt.Println"))
	assert.True(t, patterns[1].Package.MatchString("fmt"))
	assert.Equal(t, "use logging", patterns[1].Msg)

	err = yaml.Unmarshal([]byte(`{p: print, pkg: '['}`), &patterns[0])
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable to compile package pattern")
}
