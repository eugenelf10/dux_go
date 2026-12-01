package path_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/eugenelf10/dux_go/path"
)

func TestFindParam(t *testing.T) {
	path := path.New("foo/{bar}/bazz")
	delim := strings.IndexByte(path.Buffer(), '{')
	if delim == -1 {
		t.Fatal("Param not found")
	}
	param, err := path.FindParam()
	if err != nil {
		t.Fatal(err)
	}
	if delim != param.Offset() {
		t.Fatalf("offset = %v, want = %v", param.Offset(), delim)
	}
	end := strings.IndexByte(path.Buffer(), '}')
	if end == -1 {
		t.Fatal("Unclosed param")
	}
	expected := path.Buffer()[delim : end+1]
	if param.Buffer() != expected {
		t.Fatalf("param value = %v, want = %v", param.Buffer(), expected)
	}
}

func TestFindParamError(t *testing.T) {
	tests := []struct {
		rawPath string
		wantErr error
	}{
		{rawPath: "foo/}/bar", wantErr: path.ErrUnexpectedClosingBrace},
		{rawPath: "foo/{}/bar", wantErr: path.ErrEmptyParam},
		{rawPath: "foo/{*}/bar", wantErr: path.ErrEmptyWildcardParam},
		{rawPath: "foo/{ba*zz}/bar", wantErr: path.ErrIllegalCharacter},
		{rawPath: "foo/{/bazz}/bar", wantErr: path.ErrIllegalCharacter},
		{rawPath: "foo/{bazz", wantErr: path.ErrUnclosedParam},
	}

	for _, tc := range tests {
		t.Run("", func(t *testing.T) {
			p := path.New(tc.rawPath)
			param, err := p.FindParam()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want = %v", err, tc.wantErr)
			}
			if param.Ok() {
				t.Fatalf("param.ok = %v, want = %v", param.Ok(), false)
			}
		})
	}
}

func TestNestedViews(t *testing.T) {
	p := path.New("/foo/bar/bazz/{attr}")
	whole := p.IntoView()

	tests := []struct {
		index     int
		wantValue string
	}{
		{4, "/bar/bazz/{attr}"},
		{8, "/bazz/{attr}"},
		{13, "/{attr}"},
		{14, "{attr}"},
	}

	for _, tc := range tests {
		v := whole.After(tc.index)
		if v.Buffer() != tc.wantValue {
			t.Fatalf("view = %v, want = %v", v.Buffer(), tc.wantValue)
		}
		if v.Offset() != tc.index {
			t.Fatalf("offest = %v, want = %v", v.Offset(), tc.index)
		}
	}
}
