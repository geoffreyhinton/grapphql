package scanner

import (
	"testing"

	"github.com/geoffreyhinton/grapphql/graphql/token"
)

func TestScanner_BasicTokens(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []token.Token
	}{
		{"punctuators", "!$():=@[]{}|", []token.Token{
			token.PUNCTUATOR, token.PUNCTUATOR, token.PUNCTUATOR, token.PUNCTUATOR,
			token.PUNCTUATOR, token.PUNCTUATOR, token.PUNCTUATOR, token.PUNCTUATOR,
			token.PUNCTUATOR, token.PUNCTUATOR, token.PUNCTUATOR, token.PUNCTUATOR,
		}},
		{"ellipsis", "...", []token.Token{token.PUNCTUATOR}},
		{"comma", ",", []token.Token{token.COMMA}},
		{"whitespace", " \t", []token.Token{token.WHITE_SPACE, token.WHITE_SPACE}},
		{"line terminators", "\n\r\n\r", []token.Token{token.LINE_TERMINATOR, token.LINE_TERMINATOR, token.LINE_TERMINATOR}},
		{"comment", "# this is a comment", []token.Token{token.COMMENT}},
		{"unicode bom", "\uFEFF", []token.Token{token.UNICODE_BOM}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := New([]byte(tt.input), ScanIgnored)
			var tokens []token.Token
			for scanner.Scan() {
				tokens = append(tokens, scanner.Token())
			}

			if len(tokens) != len(tt.expected) {
				t.Errorf("expected %d tokens, got %d", len(tt.expected), len(tokens))
				return
			}

			for i, expected := range tt.expected {
				if tokens[i] != expected {
					t.Errorf("token %d: expected %v, got %v", i, expected, tokens[i])
				}
			}
		})
	}
}

func TestScanner_Names(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple name", "hello", "hello"},
		{"name with underscore", "_test", "_test"},
		{"name with numbers", "test123", "test123"},
		{"mixed case", "HelloWorld", "HelloWorld"},
		{"complex name", "_hello_World_123", "_hello_World_123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := New([]byte(tt.input), 0)
			if !scanner.Scan() {
				t.Fatal("expected to scan a token")
			}

			if scanner.Token() != token.NAME {
				t.Errorf("expected NAME token, got %v", scanner.Token())
			}

			if scanner.Literal() != tt.expected {
				t.Errorf("expected literal %q, got %q", tt.expected, scanner.Literal())
			}
		})
	}
}

func TestScanner_IntValues(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"zero", "0", "0"},
		{"positive", "123", "123"},
		{"negative", "-456", "-456"},
		{"large number", "9876543210", "9876543210"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := New([]byte(tt.input), 0)
			if !scanner.Scan() {
				t.Fatal("expected to scan a token")
			}

			if scanner.Token() != token.INT_VALUE {
				t.Errorf("expected INT_VALUE token, got %v", scanner.Token())
			}

			if scanner.Literal() != tt.expected {
				t.Errorf("expected literal %q, got %q", tt.expected, scanner.Literal())
			}
		})
	}
}

func TestScanner_FloatValues(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"decimal", "123.456", "123.456"},
		{"negative decimal", "-123.456", "-123.456"},
		{"zero decimal", "0.123", "0.123"},
		{"exponent positive", "1e10", "1e10"},
		{"exponent negative", "1e-10", "1e-10"},
		{"exponent with plus", "1e+10", "1e+10"},
		{"decimal with exponent", "123.456e10", "123.456e10"},
		{"capital E", "1E10", "1E10"},
		{"complex float", "-123.456E-10", "-123.456E-10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := New([]byte(tt.input), 0)
			if !scanner.Scan() {
				t.Fatal("expected to scan a token")
			}

			if scanner.Token() != token.FLOAT_VALUE {
				t.Errorf("expected FLOAT_VALUE token, got %v", scanner.Token())
			}

			if scanner.Literal() != tt.expected {
				t.Errorf("expected literal %q, got %q", tt.expected, scanner.Literal())
			}
		})
	}
}

func TestScanner_StringValues(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedLit string
		expectedVal string
	}{
		{"simple string", `"hello"`, `"hello"`, "hello"},
		{"empty string", `""`, `""`, ""},
		{"string with space", `"hello world"`, `"hello world"`, "hello world"},
		{"escaped quote", `"hello \"world\""`, `"hello \"world\""`, `hello "world"`},
		{"escaped backslash", `"hello\\world"`, `"hello\\world"`, `hello\world`},
		{"escaped newline", `"hello\nworld"`, `"hello\nworld"`, "hello\nworld"},
		{"escaped tab", `"hello\tworld"`, `"hello\tworld"`, "hello\tworld"},
		{"unicode escape", `"hello\u0041world"`, `"hello\u0041world"`, "helloAworld"},
		{"escaped carriage return", `"hello\rworld"`, `"hello\rworld"`, "hello\rworld"},
		{"escaped form feed", `"hello\fworld"`, `"hello\fworld"`, "hello\fworld"},
		{"escaped backspace", `"hello\bworld"`, `"hello\bworld"`, "hello\bworld"},
		{"escaped slash", `"hello\/world"`, `"hello\/world"`, "hello/world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := New([]byte(tt.input), 0)
			if !scanner.Scan() {
				t.Fatal("expected to scan a token")
			}

			if scanner.Token() != token.STRING_VALUE {
				t.Errorf("expected STRING_VALUE token, got %v", scanner.Token())
			}

			if scanner.Literal() != tt.expectedLit {
				t.Errorf("expected literal %q, got %q", tt.expectedLit, scanner.Literal())
			}

			if scanner.StringValue() != tt.expectedVal {
				t.Errorf("expected string value %q, got %q", tt.expectedVal, scanner.StringValue())
			}
		})
	}
}

func TestScanner_BlockStrings(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedVal string
	}{
		{"simple block string", `"""hello"""`, "hello"},
		{"empty block string", `""""""`, ""},
		{"block string with newlines", `"""
hello
world
"""`, "hello\nworld"},
		{"block string with common indent", `"""
    hello
    world
"""`, "hello\nworld"},
		{"block string with mixed indent", `"""
    hello
      world
    end
"""`, "hello\n  world\nend"},
		{"block string with escaped quotes", `"""hello\"\"\"world"""`, `hello"""world`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := New([]byte(tt.input), 0)
			if !scanner.Scan() {
				t.Fatal("expected to scan a token")
			}

			if scanner.Token() != token.STRING_VALUE {
				t.Errorf("expected STRING_VALUE token, got %v", scanner.Token())
			}

			if scanner.StringValue() != tt.expectedVal {
				t.Errorf("expected string value %q, got %q", tt.expectedVal, scanner.StringValue())
			}
		})
	}
}

func TestScanner_ErrorHandling(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectError    bool
		errorSubstring string
	}{
		{"illegal character", "€", true, "illegal character"},
		{"invalid utf8", string([]byte{0xFF, 0xFE}), true, "invalid utf-8"},
		{"unterminated string", `"hello`, true, "unterminated string"},
		{"illegal dot", ".", true, "illegal character"},
		{"illegal unicode escape", `"hello\u123"`, true, "illegal unicode escape"},
		{"illegal escape sequence", `"hello\x"`, true, "illegal escape sequence"},
		{"illegal bom position", "hello\uFEFF", true, "illegal byte order mark"},
		{"bad exponent", "1e", true, "exponent digit expected"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scanner := New([]byte(tt.input), 0)
			// Scan all tokens
			for scanner.Scan() {
				// Keep scanning
			}

			errors := scanner.Errors()
			if tt.expectError && len(errors) == 0 {
				t.Error("expected an error but got none")
			} else if !tt.expectError && len(errors) > 0 {
				t.Errorf("expected no errors but got: %v", errors)
			}

			if tt.expectError && len(errors) > 0 {
				found := false
				for _, err := range errors {
					if err.Error() == tt.errorSubstring {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error containing %q, but errors were: %v", tt.errorSubstring, errors)
				}
			}
		})
	}
}

func TestScanner_IgnoredTokens(t *testing.T) {
	input := " \t# comment\n,hello"

	// Test with ignored tokens included
	t.Run("with ignored tokens", func(t *testing.T) {
		scanner := New([]byte(input), ScanIgnored)
		expectedTokens := []token.Token{
			token.WHITE_SPACE,
			token.WHITE_SPACE,
			token.COMMENT,
			token.LINE_TERMINATOR,
			token.COMMA,
			token.NAME,
		}

		var tokens []token.Token
		for scanner.Scan() {
			tokens = append(tokens, scanner.Token())
		}

		if len(tokens) != len(expectedTokens) {
			t.Errorf("expected %d tokens, got %d", len(expectedTokens), len(tokens))
			return
		}

		for i, expected := range expectedTokens {
			if tokens[i] != expected {
				t.Errorf("token %d: expected %v, got %v", i, expected, tokens[i])
			}
		}
	})

	// Test with ignored tokens filtered out
	t.Run("without ignored tokens", func(t *testing.T) {
		scanner := New([]byte(input), 0)
		expectedTokens := []token.Token{token.NAME}

		var tokens []token.Token
		for scanner.Scan() {
			tokens = append(tokens, scanner.Token())
		}

		if len(tokens) != len(expectedTokens) {
			t.Errorf("expected %d tokens, got %d", len(expectedTokens), len(tokens))
			return
		}

		for i, expected := range expectedTokens {
			if tokens[i] != expected {
				t.Errorf("token %d: expected %v, got %v", i, expected, tokens[i])
			}
		}
	})
}

func TestScanner_ComplexGraphQL(t *testing.T) {
	input := `{
		user(id: 123) {
			name
			email
		}
	}`

	scanner := New([]byte(input), 0)
	expectedTokens := []token.Token{
		token.PUNCTUATOR, // {
		token.NAME,       // user
		token.PUNCTUATOR, // (
		token.NAME,       // id
		token.PUNCTUATOR, // :
		token.INT_VALUE,  // 123
		token.PUNCTUATOR, // )
		token.PUNCTUATOR, // {
		token.NAME,       // name
		token.NAME,       // email
		token.PUNCTUATOR, // }
		token.PUNCTUATOR, // }
	}

	var tokens []token.Token
	for scanner.Scan() {
		tokens = append(tokens, scanner.Token())
	}

	if len(tokens) != len(expectedTokens) {
		t.Errorf("expected %d tokens, got %d", len(expectedTokens), len(tokens))
		return
	}

	for i, expected := range expectedTokens {
		if tokens[i] != expected {
			t.Errorf("token %d: expected %v, got %v", i, expected, tokens[i])
		}
	}
}

func TestScanner_MaxErrors(t *testing.T) {
	// Create input with more than 10 illegal characters
	input := "€€€€€€€€€€€€€€€" // 15 illegal characters

	scanner := New([]byte(input), 0)
	for scanner.Scan() {
		// Keep scanning
	}

	errors := scanner.Errors()
	if len(errors) != 10 {
		t.Errorf("expected exactly 10 errors (max), got %d", len(errors))
	}
}
