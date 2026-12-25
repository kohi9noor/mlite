package lexer

import (
	"fmt"
	"strings"
)

type TokenType string

const (
	// Keywords
	TK_INSERT      TokenType = "INSERT"
	TK_FIND        TokenType = "FIND"
	TK_UPDATE_MANY TokenType = "UPDATEMANY"
	TK_UPDATE_ONE  TokenType = "UPDATEONE"
	TK_DROP        TokenType = "DROP"
	TK_DELETE_ONE  TokenType = "DELETEONE"
	TK_DELETE_MANY TokenType = "DELETEMANY"

	// Identifiers and literals
	TK_IDENTIFIER TokenType = "IDENTIFIER"
	TK_STRING     TokenType = "STRING"
	TK_NUMBER     TokenType = "NUMBER"
	TK_LITERAL    TokenType = "LITERAL"
	TK_DOT        TokenType = "."
	TK_MINUS      TokenType = "-"

	TK_TRUE  TokenType = "TRUE"
	TK_FALSE TokenType = "FALSE"
	TK_NULL  TokenType = "NULL"

	// SYMBOLS
	TK_LBRACE   TokenType = "{"
	TK_RBRACE   TokenType = "}"
	TK_LBRACKET TokenType = "["
	TK_RBRACKET TokenType = "]"
	TK_COMMA    TokenType = ","
	TK_COLON    TokenType = ":"
	TK_LPAREN   TokenType = "("
	TK_RPAREN   TokenType = ")"
	TK_DOLLAR   TokenType = "$"

	TK_ILLEGAL TokenType = "ILLEGAL"
	TK_EOF     TokenType = "EOF"
)

type Token struct {
	Type  TokenType
	Value string
}

func PrintTokens(tokens []Token) {
	const width = 75

	line := strings.Repeat("─", width)

	fmt.Println()
	fmt.Println("╔" + strings.Repeat("═", width) + "╗")
	fmt.Printf("║%s║\n", center("MLITE LEXER INSPECTOR", width))
	fmt.Printf("║%s║\n", center("TOKEN ANALYSIS & DEBUGGING", width))
	fmt.Println("╚" + strings.Repeat("═", width) + "╝")

	fmt.Println()
	fmt.Printf("  %-5s %-20s %-40s\n",
		"INDEX", "TOKEN TYPE", "VALUE")

	fmt.Println("  " + line)

	for i, token := range tokens {
		color := tokenColor(token.Type)

		fmt.Printf(
			"  %-5d %s%-20s%s %-40q\n",
			i+1,
			color,
			token.Type,
			"\033[0m",
			token.Value,
		)
	}

	fmt.Println("  " + line)

	fmt.Println()
	fmt.Printf("  Total tokens : %d\n", len(tokens))

	fmt.Println()
	fmt.Println("  " + strings.Repeat("─", 75))
	fmt.Printf("  STATUS       : \033[32m✓ TOKENIZATION COMPLETE\033[0m\n")
	fmt.Println("  ENGINE       : MLITE / GO LEXER")
	fmt.Println("  " + strings.Repeat("─", 75))
	fmt.Println()
}

func center(text string, width int) string {
	padding := width - len(text)
	left := padding / 2
	right := padding - left

	return strings.Repeat(" ", left) +
		text +
		strings.Repeat(" ", right)
}

func tokenColor(tokenType TokenType) string {
	switch tokenType {
	case TK_INSERT, TK_UPDATE_MANY, TK_FIND, TK_DROP, TK_DELETE_ONE, TK_DELETE_MANY:
		return "\033[35m" // Purple

	case TK_IDENTIFIER:
		return "\033[36m" // Cyan

	case TK_STRING:
		return "\033[32m" // Green

	case TK_NUMBER:
		return "\033[33m" // Yellow

	case TK_TRUE, TK_FALSE, TK_NULL:
		return "\033[34m" // Blue

	case TK_LBRACE, TK_RBRACE, TK_LBRACKET, TK_RBRACKET, TK_COLON, TK_COMMA:
		return "\033[37m" // White

	case TK_ILLEGAL:
		return "\033[31m" // Red

	case TK_EOF:
		return "\033[90m" // Gray

	default:
		return "\033[0m"
	}
}
