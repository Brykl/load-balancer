package entity

import (
	"errors"
	"testing"
)

type testcaseParams struct {
	name        string
	input       string
	expect      string
	errExpected error
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertErrorIs(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("got err %v, want %v", got, want)
	}
}

func TestValidateDomain(t *testing.T) {
	tests := []testcaseParams{
		{
			name:        "url with scheme and trailing slash",
			input:       "https://api.test.com/",
			expect:      "api.test.com",
			errExpected: nil,
		},
		{
			name:        "url with scheme and path",
			input:       "https://api.test.com/api",
			expect:      "api.test.com",
			errExpected: nil,
		},
		{
			name:        "http url with port",
			input:       "http://api.test.com:8080/v1",
			expect:      "api.test.com",
			errExpected: nil,
		},
		{
			name:        "valid domain name",
			input:       "test.ru",
			expect:      "test.ru",
			errExpected: nil,
		},
		{
			name:        "uppercase and surrounding spaces",
			input:       "  API.Test.COM  ",
			expect:      "api.test.com",
			errExpected: nil,
		},
		{
			name:        "domain with hyphens and digits",
			input:       "my-app-1.sub-2.example.org",
			expect:      "my-app-1.sub-2.example.org",
			errExpected: nil,
		},
		{
			name:        "domain with path and query",
			input:       "test.test/api/hello?=sss",
			expect:      "test.test",
			errExpected: nil,
		},
		{
			name:        "invalid domain without tld",
			input:       "test",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "empty string",
			input:       "",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "whitespace only",
			input:       "   ",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "spaces inside domain",
			input:       "api test.com",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "consecutive dots",
			input:       "api..test.com",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "leading dot",
			input:       ".test.com",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "label starts with hyphen",
			input:       "-api.test.com",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "label ends with hyphen",
			input:       "api-.test.com",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "invalid characters in domain",
			input:       "api$test.com",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
		{
			name:        "only scheme without host",
			input:       "https://",
			expect:      "",
			errExpected: ErrDomainNotValid,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			norm, err := validateDomainName(test.input)
			if test.errExpected != nil {
				assertErrorIs(t, err, test.errExpected)
				if norm != "" {
					t.Fatalf("expected empty result on error, got %q", norm)
				}
				return
			}

			assertNoError(t, err)
			if norm != test.expect {
				t.Fatalf("got %q, want %q", norm, test.expect)
			}
		})
	}
}
