package merge

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseJSONC(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, in, want string // want is compact JSON
	}{
		{"comments and trailing comma", "{\n// c\n\"a\":1, /* b */ \"b\":2,}", `{"a":1,"b":2}`},
		{"whitespace only", " \n\t\r", `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseJSONC([]byte(tt.in))
			if err != nil {
				t.Fatal(err)
			}
			b, err := marshal(got, "")
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tt.want {
				t.Errorf("got %s, want %s", b, tt.want)
			}
		})
	}
}

func TestParseJSONCKeepsInput(t *testing.T) {
	t.Parallel()
	in := []byte("{/* c */ \"a\": 1,}")
	want := string(in)
	if _, err := parseJSONC(in); err != nil {
		t.Fatal(err)
	}
	if string(in) != want {
		t.Errorf("input modified: %q", in)
	}
}

func TestParseJSONCInvalid(t *testing.T) {
	t.Parallel()
	_, err := parseJSONC([]byte("{\n  /* unterminated\n}"))
	if _, ok := errors.AsType[*parseError](err); !ok {
		t.Fatalf("err = %v, want a *parseError", err)
	}
	if !strings.HasPrefix(err.Error(), "parse JSONC: ") {
		t.Errorf("err = %q", err)
	}
}

func TestMergePatch(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, target, patch, want string
	}{
		{"nested null deletes", `{"o":{"x":1,"y":2}}`, `{"o":{"x":null}}`, `{"o":{"y":2}}`},
		{"null for absent key", `{"a":1}`, `{"z":null,"o":{"z":null}}`, `{"a":1,"o":{}}`},
		{"nested merge", `{"a":1,"o":{"x":1,"y":2}}`, `{"a":2,"o":{"y":3,"z":4}}`, `{"a":2,"o":{"x":1,"y":3,"z":4}}`},
		{"array replaced", `{"l":[1,2,3]}`, `{"l":[9]}`, `{"l":[9]}`},
		{"scalar target counts as empty", `5`, `{"a":{"b":null}}`, `{"a":{}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			target, err := parseJSONC([]byte(tt.target))
			if err != nil {
				t.Fatal(err)
			}
			patch, err := parseJSONC([]byte(tt.patch))
			if err != nil {
				t.Fatal(err)
			}
			got, err := marshal(mergePatch(target, patch), "")
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestMergePatchDoesNotMutateTarget(t *testing.T) {
	t.Parallel()
	target, _ := parseJSONC([]byte(`{"o":{"x":1}}`))
	patch, _ := parseJSONC([]byte(`{"o":{"x":null,"y":2}}`))
	mergePatch(target, patch)
	if want, _ := parseJSONC([]byte(`{"o":{"x":1}}`)); !reflect.DeepEqual(target, want) {
		t.Errorf("target mutated: %v", target)
	}
}
