package main

import (
	"testing"
)

// helper: lex all tokens from src, excluding the final EOF.
func tokenize(t *testing.T, src string) []Token {
	t.Helper()
	lex := NewLexer(src)
	toks, err := lex.Tokenize()
	if err != nil {
		t.Fatalf("unexpected lex error: %v", err)
	}
	// strip EOF
	if len(toks) > 0 && toks[len(toks)-1].Kind == TokenEOF {
		toks = toks[:len(toks)-1]
	}
	return toks
}

// helper: assert the token sequence matches expected kinds.
func assertKinds(t *testing.T, src string, want ...TokenKind) {
	t.Helper()
	toks := tokenize(t, src)
	if len(toks) != len(want) {
		kinds := make([]TokenKind, len(toks))
		for i, t := range toks {
			kinds[i] = t.Kind
		}
		t.Fatalf("src %q: got %d tokens, want %d\n  got:  %v\n  want: %v",
			src, len(toks), len(want), kinds, want)
	}
	for i, tok := range toks {
		if tok.Kind != want[i] {
			t.Errorf("token[%d]: got kind %d, want %d (src %q)", i, tok.Kind, want[i], src)
		}
	}
}

// ---- Whitespace & EOF -------------------------------------------------------

func TestEmpty(t *testing.T) {
	toks := tokenize(t, "")
	if len(toks) != 0 {
		t.Fatalf("expected no tokens, got %d", len(toks))
	}
}

func TestWhitespaceOnly(t *testing.T) {
	toks := tokenize(t, "   \t\n\r  ")
	if len(toks) != 0 {
		t.Fatalf("expected no tokens from whitespace, got %d", len(toks))
	}
}

func TestEOFToken(t *testing.T) {
	lex := NewLexer("")
	tok, err := lex.NextToken()
	if err != nil {
		t.Fatal(err)
	}
	if tok.Kind != TokenEOF {
		t.Fatalf("expected EOF, got %d", tok.Kind)
	}
}

// ---- Keywords ---------------------------------------------------------------

func TestKeywords(t *testing.T) {
	cases := []struct {
		src  string
		kind TokenKind
	}{
		{"auto", TokenAuto},
		{"break", TokenBreak},
		{"case", TokenCase},
		{"char", TokenCharKw},
		{"const", TokenConst},
		{"continue", TokenContinue},
		{"default", TokenDefault},
		{"do", TokenDo},
		{"double", TokenDouble},
		{"else", TokenElse},
		{"enum", TokenEnum},
		{"float", TokenFloat},
		{"for", TokenFor},
		{"goto", TokenGoto},
		{"if", TokenIf},
		{"inline", TokenInline},
		{"int", TokenInt},
		{"long", TokenLong},
		{"register", TokenRegister},
		{"return", TokenReturn},
		{"short", TokenShort},
		{"signed", TokenSigned},
		{"sizeof", TokenSizeof},
		{"static", TokenStatic},
		{"struct", TokenStruct},
		{"switch", TokenSwitch},
		{"typedef", TokenTypedef},
		{"union", TokenUnion},
		{"unsigned", TokenUnsigned},
		{"void", TokenVoid},
		{"volatile", TokenVolatile},
		{"while", TokenWhile},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			assertKinds(t, tc.src, tc.kind)
		})
	}
}

// Keywords must not match when they are a prefix of a longer identifier.
func TestKeywordNotPrefix(t *testing.T) {
	cases := []string{
		"format", "integer", "character", "doublecheck",
		"foreach", "iffy", "returns", "structure",
		"forklift", "whileaway", "broken", "cases",
	}
	for _, src := range cases {
		t.Run(src, func(t *testing.T) {
			assertKinds(t, src, TokenIdentifier)
		})
	}
}

// ---- Identifiers ------------------------------------------------------------

func TestIdentifiers(t *testing.T) {
	cases := []string{"x", "_foo", "Bar", "my_var", "_", "__LINE__", "a1b2c3"}
	for _, src := range cases {
		t.Run(src, func(t *testing.T) {
			assertKinds(t, src, TokenIdentifier)
		})
	}
}

func TestIdentifierText(t *testing.T) {
	assertText(t, "  myVar  ", 0, "myVar")
}

// ---- Numbers ----------------------------------------------------------------

func TestNumbers(t *testing.T) {
	cases := []string{"0", "42", "1234567890", "0b101", "0xff", "0xCAFE", "011"}
	for _, src := range cases {
		t.Run(src, func(t *testing.T) {
			assertKinds(t, src, TokenLiteralInt)
		})
	}
}

func TestNumberText(t *testing.T) {
	assertText(t, "  99  ", 0, "99")
}

// ---- Single-character operators ---------------------------------------------

func TestSingleCharOps(t *testing.T) {
	cases := []struct {
		src  string
		kind TokenKind
	}{
		{"!", TokenBang},
		{"%", TokenPercent},
		{"&", TokenAnd},
		{"(", TokenLParen},
		{")", TokenRParen},
		{"*", TokenStar},
		{"+", TokenPlus},
		{",", TokenComma},
		{"-", TokenMinus},
		{".", TokenDot},
		{"/", TokenFSlash},
		{":", TokenColon},
		{";", TokenSemicolon},
		{"<", TokenLT},
		{"=", TokenEq},
		{">", TokenGT},
		{"?", TokenQM},
		{"[", TokenLBracket},
		{"]", TokenRBracket},
		{"^", TokenCaret},
		{"{", TokenLBrace},
		{"|", TokenPipe},
		{"}", TokenRBrace},
		{"~", TokenTilde},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			assertKinds(t, tc.src, tc.kind)
		})
	}
}

// ---- Compound operators -----------------------------------------------------

func TestCompoundOps(t *testing.T) {
	cases := []struct {
		src  string
		kind TokenKind
	}{
		{"&&", TokenAndAnd},
		{"++", TokenPlusPlus},
		{"--", TokenMinusMinus},
		{"==", TokenEqEq},
		{"||", TokenPipePipe},
		{"//", TokenLineComment},
		{"!=", TokenBangEq},
		{"%=", TokenPercentEq},
		{"&=", TokenAndEq},
		{"*=", TokenStarEq},
		{"+=", TokenPlusEq},
		{"-=", TokenMinusEq},
		{"/=", TokenFSlashEq},
		{"<=", TokenLTEq},
		{">=", TokenGTEq},
		{"^=", TokenCaretEq},
		{"|=", TokenPipeEq},
		{"~=", TokenTildeEq},
		{"/*", TokenBlockCommentOpen},
		{"->", TokenArrow},
		{"*/", TokenBlockCommentClose},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			assertKinds(t, tc.src, tc.kind)
		})
	}
}

// Ensure that e.g. "+" alone is TokenPlus, not accidentally TokenPlusPlus.
func TestCompoundNotGreedy(t *testing.T) {
	assertKinds(t, "+ -", TokenPlus, TokenMinus)
	assertKinds(t, "& |", TokenAnd, TokenPipe)
	assertKinds(t, "< >", TokenLT, TokenGT)
}

// ---- Token position & length ------------------------------------------------

func TestTokenPosition(t *testing.T) {
	src := "int x"
	toks := tokenize(t, src)
	// "int" at pos 0, len 3
	if toks[0].Pos != 0 || toks[0].Len != 3 {
		t.Errorf("'int': pos=%d len=%d, want pos=0 len=3", toks[0].Pos, toks[0].Len)
	}
	// "x" at pos 4, len 1
	if toks[1].Pos != 4 || toks[1].Len != 1 {
		t.Errorf("'x': pos=%d len=%d, want pos=4 len=1", toks[1].Pos, toks[1].Len)
	}
}

func TestCompoundOpLength(t *testing.T) {
	src := "&&"
	toks := tokenize(t, src)
	if toks[0].Len != 2 {
		t.Errorf("'&&': len=%d, want 2", toks[0].Len)
	}
}

// ---- PeekToken & MatchToken -------------------------------------------------

func TestPeekTokenDoesNotAdvance(t *testing.T) {
	lex := NewLexer("int")
	tok1, _ := lex.PeekToken()
	tok2, _ := lex.PeekToken()
	if tok1.Pos != tok2.Pos || tok1.Kind != tok2.Kind {
		t.Error("PeekToken should be idempotent")
	}
}

func TestMatchTokenAdvancesOnMatch(t *testing.T) {
	lex := NewLexer("int x")
	if !lex.MatchToken(TokenInt) {
		t.Fatal("expected MatchToken to match 'int'")
	}
	tok, _ := lex.NextToken()
	if tok.Kind != TokenIdentifier {
		t.Errorf("after matching 'int', expected identifier, got %d", tok.Kind)
	}
}

func TestMatchTokenDoesNotAdvanceOnMiss(t *testing.T) {
	lex := NewLexer("int")
	pos := lex.pos
	if lex.MatchToken(TokenFloat) {
		t.Fatal("MatchToken should not match TokenFloat against 'int'")
	}
	if lex.pos != pos {
		t.Error("MatchToken should restore position on miss")
	}
}

// ---- Full expression --------------------------------------------------------

func TestExpression(t *testing.T) {
	assertKinds(t, "x + y * 2",
		TokenIdentifier, TokenPlus, TokenIdentifier, TokenStar, TokenLiteralInt)
}

func TestComparisonChain(t *testing.T) {
	assertKinds(t, "a >= 0 && b != 3",
		TokenIdentifier, TokenGTEq, TokenLiteralInt,
		TokenAndAnd,
		TokenIdentifier, TokenBangEq, TokenLiteralInt)
}

func TestArrowOp(t *testing.T) {
	assertKinds(t, "p->field",
		TokenIdentifier, TokenArrow, TokenIdentifier)
}

func TestPointerDecl(t *testing.T) {
	assertKinds(t, "int *ptr;",
		TokenInt, TokenStar, TokenIdentifier, TokenSemicolon)
}

// ---- Full function ----------------------------------------------------------

func TestFunctionDecl(t *testing.T) {
	src := `int add(int a, int b) {
    return a + b;
}`
	assertKinds(t, src,
		TokenInt, TokenIdentifier, TokenLParen,
		TokenInt, TokenIdentifier, TokenComma,
		TokenInt, TokenIdentifier, TokenRParen,
		TokenLBrace,
		TokenReturn, TokenIdentifier, TokenPlus, TokenIdentifier, TokenSemicolon,
		TokenRBrace,
	)
}

func TestIfStatement(t *testing.T) {
	src := `if (x == 0) { return -1; }`
	assertKinds(t, src,
		TokenIf, TokenLParen,
		TokenIdentifier, TokenEqEq, TokenLiteralInt,
		TokenRParen, TokenLBrace,
		TokenReturn, TokenMinus, TokenLiteralInt, TokenSemicolon,
		TokenRBrace,
	)
}

func TestForLoop(t *testing.T) {
	src := `for (i = 0; i < 10; i++) { }`
	assertKinds(t, src,
		TokenFor, TokenLParen,
		TokenIdentifier, TokenEq, TokenLiteralInt, TokenSemicolon,
		TokenIdentifier, TokenLT, TokenLiteralInt, TokenSemicolon,
		TokenIdentifier, TokenPlusPlus,
		TokenRParen, TokenLBrace, TokenRBrace,
	)
}

// ---- Error handling ---------------------------------------------------------

func TestUnexpectedCharacter(t *testing.T) {
	lex := NewLexer("@")
	_, err := lex.NextToken()
	if err == nil {
		t.Fatal("expected error for unexpected character '@'")
	}
}
