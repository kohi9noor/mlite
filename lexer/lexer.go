package lexer

import (
	"fmt"
	"strings"

	mliteerror "github.com/kohi9noor/mlite/error"
)

type Lexer struct {
	input    string
	position int
	tokens   []Token
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:    input,
		position: 0,
		tokens:   nil,
	}
}

func (l *Lexer) Lex() []Token {
	l.tokens = nil

	for {
		token := l.nextToken()

		l.tokens = append(l.tokens, token)

		if token.Type == TK_EOF {
			break
		}
	}

	return l.tokens
}

func (l *Lexer) readString() (string, error) {
	// preserve the starting position of the string
	start := l.position
	// starting of the string;

	l.position++

	var builder strings.Builder

	for l.position < len(l.input) {
		ch := l.input[l.position]

		// Closing quote end of the string

		if ch == '"' {
			l.position++
			return builder.String(), nil
		}

		// Handle escape characters;
		// for example: a string like "hello\nworld"

		if ch == '\\' {
			l.position++

			if l.position >= len(l.input) {
				return l.input[start:l.position], &mliteerror.MliteErrorValue{
					Message: "unterminated escape sequence",
				}
			}

			escaped := l.input[l.position]

			switch escaped {
			case '"':
				builder.WriteRune('"')
			case '\\':
				builder.WriteByte('\\')
			case 'n':
				builder.WriteByte('\n')
			case 't':
				builder.WriteByte('\t')
			default:
				return "", fmt.Errorf("invalid escape sequence: \\%c", escaped)
			}

			l.position++
			continue
		}

		builder.WriteByte(ch)
		l.position++
	}

	return l.input[start:l.position], &mliteerror.MliteErrorValue{
		Message: "unterminated string",
	}
}

func (l *Lexer) nextToken() Token {
	// Skip whitespace
	for l.position < len(l.input) {
		ch := l.input[l.position]
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' {
			l.position++
		} else {
			break
		}
	}

	if l.position >= len(l.input) {
		return Token{Type: TK_EOF, Value: ""}
	}

	ch := l.input[l.position]

	// Strings
	if ch == '"' {
		value, err := l.readString()
		if err != nil {
			return Token{Type: TK_ILLEGAL, Value: value}
		}
		return Token{Type: TK_STRING, Value: value}
	}

	// Punctuation
	switch ch {
	case '{':
		l.position++
		return Token{Type: TK_LBRACE, Value: "{"}
	case '}':
		l.position++
		return Token{Type: TK_RBRACE, Value: "}"}
	case '[':
		l.position++
		return Token{Type: TK_LBRACKET, Value: "["}
	case ']':
		l.position++
		return Token{Type: TK_RBRACKET, Value: "]"}
	case ':':
		l.position++
		return Token{Type: TK_COLON, Value: ":"}
	case ',':
		l.position++
		return Token{Type: TK_COMMA, Value: ","}
	case '(':
		l.position++
		return Token{Type: TK_LPAREN, Value: "("}
	case ')':
		l.position++
		return Token{Type: TK_RPAREN, Value: ")"}
	case '-':
		l.position++
		return Token{Type: TK_MINUS, Value: "-"}
	}

	// Numbers
	if isDigit(ch) {
		num := readNumber(l)
		return Token{Type: TK_NUMBER, Value: num}
	}

	// Identifiers and keywords
	if isLetter(ch) || ch == '_' {
		start := l.position

		for l.position < len(l.input) {
			c := l.input[l.position]

			if isLetter(c) || isDigit(c) || c == '_' {
				l.position++
			} else {
				break
			}
		}

		value := l.input[start:l.position]

		keywords := map[string]TokenType{
			"insert":     TK_INSERT,
			"find":       TK_FIND,
			"drop":       TK_DROP,
			"deleteOne":  TK_DELETE_ONE,
			"deleteMany": TK_DELETE_MANY,
			"updateOne":  TK_UPDATE_ONE,
			"updateMany": TK_UPDATE_MANY,
			"true":       TK_TRUE,
			"false":      TK_FALSE,
			"null":       TK_NULL,
		}

		if tokenType, ok := keywords[value]; ok {
			return Token{Type: tokenType, Value: value}
		}

		return Token{Type: TK_IDENTIFIER, Value: value}
	}

	// Unknown character
	l.position++
	return Token{Type: TK_ILLEGAL, Value: string(ch)}
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9' || ch == '.'
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z')
}

func readNumber(l *Lexer) string {
	start := l.position

	for l.position < len(l.input) && isDigit(l.input[l.position]) {
		l.position++
	}

	return l.input[start:l.position]
}
