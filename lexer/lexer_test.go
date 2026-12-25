package lexer

import (
	"testing"
)

func TestLexerSuite(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Token
	}{
		{
			name:  "INSERT statement",
			input: "insert users",
			want: []Token{
				{TK_INSERT, "insert"},
				{TK_IDENTIFIER, "users"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "DELETEONE keyword",
			input: "deleteOne users {where:{email:\"kohinoornimes@gmail.com\"}}",
			want: []Token{
				{TK_DELETE_ONE, "deleteOne"},
				{TK_IDENTIFIER, "users"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "where"},
				{TK_COLON, ":"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "email"},
				{TK_COLON, ":"},
				{TK_STRING, "kohinoornimes@gmail.com"},
				{TK_RBRACE, "}"},
				{TK_RBRACE, "}"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "DELETEMANY keyword",
			input: "deleteMany users {where:{email:\"kohinoornimes@gmail.com\"}}",
			want: []Token{
				{TK_DELETE_MANY, "deleteMany"},
				{TK_IDENTIFIER, "users"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "where"},
				{TK_COLON, ":"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "email"},
				{TK_COLON, ":"},
				{TK_STRING, "kohinoornimes@gmail.com"},
				{TK_RBRACE, "}"},
				{TK_RBRACE, "}"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "UPDATEONE keyword",
			input: "updateOne users {where:{email:\"kohinoornimes@gmail.com\"}}",
			want: []Token{
				{TK_UPDATE_ONE, "updateOne"},
				{TK_IDENTIFIER, "users"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "where"},
				{TK_COLON, ":"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "email"},
				{TK_COLON, ":"},
				{TK_STRING, "kohinoornimes@gmail.com"},
				{TK_RBRACE, "}"},
				{TK_RBRACE, "}"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "UPDATEMANY keyword",
			input: "updateMany users {where:{email:\"kohinoornimes@gmail.com\"}, set:{email:\"nimes@gmail.com\"}}",
			want: []Token{
				{TK_UPDATE_MANY, "updateMany"},
				{TK_IDENTIFIER, "users"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "where"},
				{TK_COLON, ":"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "email"},
				{TK_COLON, ":"},
				{TK_STRING, "kohinoornimes@gmail.com"},
				{TK_RBRACE, "}"},
				{TK_COMMA, ","},
				{TK_IDENTIFIER, "set"},
				{TK_COLON, ":"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "email"},
				{TK_COLON, ":"},
				{TK_STRING, "nimes@gmail.com"},
				{TK_RBRACE, "}"},
				{TK_RBRACE, "}"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "FIND keyword",
			input: "find users {where:{email:\"kohinoornimes@gmail.com\"}}",
			want: []Token{
				{TK_FIND, "find"},
				{TK_IDENTIFIER, "users"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "where"},
				{TK_COLON, ":"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "email"},
				{TK_COLON, ":"},
				{TK_STRING, "kohinoornimes@gmail.com"},
				{TK_RBRACE, "}"},
				{TK_RBRACE, "}"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "DROP keyword",
			input: "drop users",
			want: []Token{
				{TK_DROP, "drop"},
				{TK_IDENTIFIER, "users"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Numbers",
			input: "age:123",
			want: []Token{
				{TK_IDENTIFIER, "age"},
				{TK_COLON, ":"},
				{TK_NUMBER, "123"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "String",
			input: `name:"Kohinoor"`,
			want: []Token{
				{TK_IDENTIFIER, "name"},
				{TK_COLON, ":"},
				{TK_STRING, "Kohinoor"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Boolean and null",
			input: "true false null",
			want: []Token{
				{TK_TRUE, "true"},
				{TK_FALSE, "false"},
				{TK_NULL, "null"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Array",
			input: "items:[1,2,3]",
			want: []Token{
				{TK_IDENTIFIER, "items"},
				{TK_COLON, ":"},
				{TK_LBRACKET, "["},
				{TK_NUMBER, "1"},
				{TK_COMMA, ","},
				{TK_NUMBER, "2"},
				{TK_COMMA, ","},
				{TK_NUMBER, "3"},
				{TK_RBRACKET, "]"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Invalid character",
			input: "@",
			want: []Token{
				{TK_ILLEGAL, "@"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Dollar sign",
			input: "$",
			want: []Token{
				{TK_DOLLAR, "$"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Empty input",
			input: "",
			want: []Token{
				{TK_EOF, ""},
			},
		},
		{
			name:  "Full Statement",
			input: "insert users {name: \"Kohinoor\", age:18, dob: \"2000-01-01\", lang:[\"100\", \"200\", 234, 300], count:{body_count:0, status:\"fuckin virgin\", current_status:\"fucks by life everday\"}}",
			want: []Token{
				{TK_INSERT, "insert"},
				{TK_IDENTIFIER, "users"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "name"},
				{TK_COLON, ":"},
				{TK_STRING, "Kohinoor"},
				{TK_COMMA, ","},
				{TK_IDENTIFIER, "age"},
				{TK_COLON, ":"},
				{TK_NUMBER, "18"},
				{TK_COMMA, ","},
				{TK_IDENTIFIER, "dob"},
				{TK_COLON, ":"},
				{TK_STRING, "2000-01-01"},
				{TK_COMMA, ","},
				{TK_IDENTIFIER, "lang"},
				{TK_COLON, ":"},
				{TK_LBRACKET, "["},
				{TK_STRING, "100"},
				{TK_COMMA, ","},
				{TK_STRING, "200"},
				{TK_COMMA, ","},
				{TK_NUMBER, "234"},
				{TK_COMMA, ","},
				{TK_NUMBER, "300"},
				{TK_RBRACKET, "]"},
				{TK_COMMA, ","},
				{TK_IDENTIFIER, "count"},
				{TK_COLON, ":"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "body_count"},
				{TK_COLON, ":"},
				{TK_NUMBER, "0"},
				{TK_COMMA, ","},
				{TK_IDENTIFIER, "status"},
				{TK_COLON, ":"},
				{TK_STRING, "fuckin virgin"},
				{TK_COMMA, ","},
				{TK_IDENTIFIER, "current_status"},
				{TK_COLON, ":"},
				{TK_STRING, "fucks by life everday"},
				{TK_RBRACE, "}"},
				{TK_RBRACE, "}"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Unterminated string",
			input: `"Kohinoor`,
			want: []Token{
				{TK_ILLEGAL, `"Kohinoor`},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Unterminated object",
			input: `users {name:"Kohinoor"`,
			want: []Token{
				{TK_IDENTIFIER, "users"},
				{TK_LBRACE, "{"},
				{TK_IDENTIFIER, "name"},
				{TK_COLON, ":"},
				{TK_STRING, "Kohinoor"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Unterminated array",
			input: `items:[1,2,3`,
			want: []Token{
				{TK_IDENTIFIER, "items"},
				{TK_COLON, ":"},
				{TK_LBRACKET, "["},
				{TK_NUMBER, "1"},
				{TK_COMMA, ","},
				{TK_NUMBER, "2"},
				{TK_COMMA, ","},
				{TK_NUMBER, "3"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Decimal number",
			input: `price:12.45`,
			want: []Token{
				{TK_IDENTIFIER, "price"},
				{TK_COLON, ":"},
				{TK_NUMBER, "12"},
				{TK_DOT, "."},
				{TK_NUMBER, "45"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Negative number",
			input: `age:-123`,
			want: []Token{
				{TK_IDENTIFIER, "age"},
				{TK_COLON, ":"},
				{TK_MINUS, "-"},
				{TK_NUMBER, "123"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Escaped quotes",
			input: `name:"Hello \"World\""`,
			want: []Token{
				{TK_IDENTIFIER, "name"},
				{TK_COLON, ":"},
				{TK_STRING, `Hello "World"`},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Identifier with underscore",
			input: `user_name`,
			want: []Token{
				{TK_IDENTIFIER, "user_name"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Identifier with numbers",
			input: `user123`,
			want: []Token{
				{TK_IDENTIFIER, "user123"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Multiple invalid characters",
			input: `@#`,
			want: []Token{
				{TK_ILLEGAL, "@"},
				{TK_ILLEGAL, "#"},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Empty string",
			input: `name:""`,
			want: []Token{
				{TK_IDENTIFIER, "name"},
				{TK_COLON, ":"},
				{TK_STRING, ""},
				{TK_EOF, ""},
			},
		},
		{
			name:  "Nested arrays",
			input: `items:[[1,2],[3,4]]`,
			want: []Token{
				{TK_IDENTIFIER, "items"},
				{TK_COLON, ":"},
				{TK_LBRACKET, "["},
				{TK_LBRACKET, "["},
				{TK_NUMBER, "1"},
				{TK_COMMA, ","},
				{TK_NUMBER, "2"},
				{TK_RBRACKET, "]"},
				{TK_COMMA, ","},
				{TK_LBRACKET, "["},
				{TK_NUMBER, "3"},
				{TK_COMMA, ","},
				{TK_NUMBER, "4"},
				{TK_RBRACKET, "]"},
				{TK_RBRACKET, "]"},
				{TK_EOF, ""},
			},
		},
	}

	passed := 0

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			lexer := NewLexer(tt.input)

			got := lexer.Lex()

			// Beautiful inspector
			t.Logf("\n========== %s ==========", tt.name)

			PrintTokens(got)

			// Verify token count
			if len(got) != len(tt.want) {
				t.Fatalf(
					"Expected %d tokens, got %d",
					len(tt.want), len(got),
				)
			}

			// Verify each token
			for i, expected := range tt.want {
				if got[i] != expected {
					t.Errorf(
						"Token %d: expected %+v, got %+v",
						i+1, expected, got[i],
					)
				}
			}

			passed++
		})
	}

	t.Logf("Lexer suite completed: %d test cases", passed)
}
