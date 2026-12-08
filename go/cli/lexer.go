package main

import (
	"fmt"
)

// TokenKind represents the type of a lexed token.
// Single-character tokens use their ASCII value directly.
// Multi-character and compound tokens start at 0x80.
type TokenKind uint8

const (
	// Single-character tokens (ASCII values)
	TokenBang        TokenKind = 0x21 // !
	TokenDoubleQuote TokenKind = 0x22 // "
	TokenPound       TokenKind = 0x23 // #
	TokenPercent     TokenKind = 0x25 // %
	TokenAnd         TokenKind = 0x26 // &
	TokenSingleQuote TokenKind = 0x27 // '
	TokenLParen      TokenKind = 0x28 // (
	TokenRParen      TokenKind = 0x29 // )
	TokenStar        TokenKind = 0x2A // *
	TokenPlus        TokenKind = 0x2B // +
	TokenComma       TokenKind = 0x2C // ,
	TokenMinus       TokenKind = 0x2D // -
	TokenDot         TokenKind = 0x2E // .
	TokenFSlash      TokenKind = 0x2F // /
	TokenColon       TokenKind = 0x3A // :
	TokenSemicolon   TokenKind = 0x3B // ;
	TokenLT          TokenKind = 0x3C // <
	TokenEq          TokenKind = 0x3D // =
	TokenGT          TokenKind = 0x3E // >
	TokenQM          TokenKind = 0x3F // ?
	TokenLBracket    TokenKind = 0x5B // [
	TokenRBracket    TokenKind = 0x5D // ]
	TokenCaret       TokenKind = 0x5E // ^
	TokenLBrace      TokenKind = 0x7B // {
	TokenPipe        TokenKind = 0x7C // |
	TokenRBrace      TokenKind = 0x7D // }
	TokenTilde       TokenKind = 0x7E // ~
)

// Multi-character and keyword tokens, sequentially assigned from 0x80.
const (
	// Multi-character operators
	TokenAndAnd            TokenKind = 0x80 + iota // &&
	TokenPlusPlus                                  // ++
	TokenMinusMinus                                // --
	TokenEqEq                                      // ==
	TokenPipePipe                                  // ||
	TokenLineComment                               // //
	TokenBangEq                                    // !=
	TokenPercentEq                                 // %=
	TokenAndEq                                     // &=
	TokenStarEq                                    // *=
	TokenPlusEq                                    // +=
	TokenMinusEq                                   // -=
	TokenFSlashEq                                  // /=
	TokenLTEq                                      // <=
	TokenGTEq                                      // >=
	TokenCaretEq                                   // ^=
	TokenPipeEq                                    // |=
	TokenTildeEq                                   // ~=
	TokenBlockCommentOpen                          // /*
	TokenArrow                                     // ->
	TokenBlockCommentClose                         // */

	// Literals and identifiers
	TokenIdentifier
	TokenLiteralInt
	TokenLiteralString
	TokenLiteralChar

	// Type keywords
	TokenUnsigned
	TokenSigned
	TokenCharKw // 'char' keyword (distinct from TokenChar literal)
	TokenShort
	TokenInt
	TokenLong
	TokenFloat
	TokenDouble
	TokenVoid

	// Language keywords
	TokenAuto
	TokenBreak
	TokenCase
	TokenContinue
	TokenConst
	TokenDefault
	TokenDo
	TokenElse
	TokenExtern
	TokenEnum
	TokenFor
	TokenGoto
	TokenIf
	TokenInline
	TokenReturn
	TokenRegister
	TokenSwitch
	TokenStatic
	TokenStruct
	TokenSizeof
	TokenTypedef
	TokenUnion
	TokenVolatile
	TokenWhile

	TokenEOF
)

func (tk TokenKind) String() string {
	switch tk {
	case TokenBang:
		return "TokenBang"
	case TokenDoubleQuote:
		return "TokenDoubleQuote"
	case TokenPound:
		return "TokenPound"
	case TokenPercent:
		return "TokenPercent"
	case TokenAnd:
		return "TokenAnd"
	case TokenSingleQuote:
		return "TokenSingleQuote"
	case TokenLParen:
		return "TokenLParen"
	case TokenRParen:
		return "TokenRParen"
	case TokenStar:
		return "TokenStar"
	case TokenPlus:
		return "TokenPlus"
	case TokenComma:
		return "TokenComma"
	case TokenMinus:
		return "TokenMinus"
	case TokenDot:
		return "TokenDot"
	case TokenFSlash:
		return "TokenFSlash"
	case TokenColon:
		return "TokenColon"
	case TokenSemicolon:
		return "TokenSemicolon"
	case TokenLT:
		return "TokenLT"
	case TokenEq:
		return "TokenEq"
	case TokenGT:
		return "TokenGT"
	case TokenQM:
		return "TokenQM"
	case TokenLBracket:
		return "TokenLBracket"
	case TokenRBracket:
		return "TokenRBracket"
	case TokenCaret:
		return "TokenCaret"
	case TokenLBrace:
		return "TokenLBrace"
	case TokenPipe:
		return "TokenPipe"
	case TokenRBrace:
		return "TokenRBrace"
	case TokenTilde:
		return "TokenTilde"
	case TokenAndAnd:
		return "TokenAndAnd"
	case TokenPlusPlus:
		return "TokenPlusPlus"
	case TokenMinusMinus:
		return "TokenMinusMinus"
	case TokenEqEq:
		return "TokenEqEq"
	case TokenPipePipe:
		return "TokenPipePipe"
	case TokenLineComment:
		return "TokenLineComment"
	case TokenBangEq:
		return "TokenBangEq"
	case TokenPercentEq:
		return "TokenPercentEq"
	case TokenAndEq:
		return "TokenAndEq"
	case TokenStarEq:
		return "TokenStarEq"
	case TokenPlusEq:
		return "TokenPlusEq"
	case TokenMinusEq:
		return "TokenMinusEq"
	case TokenFSlashEq:
		return "TokenFSlashEq"
	case TokenLTEq:
		return "TokenLTEq"
	case TokenGTEq:
		return "TokenGTEq"
	case TokenCaretEq:
		return "TokenCaretEq"
	case TokenPipeEq:
		return "TokenPipeEq"
	case TokenTildeEq:
		return "TokenTildeEq"
	case TokenBlockCommentOpen:
		return "TokenBlockCommentOpen"
	case TokenArrow:
		return "TokenArrow"
	case TokenBlockCommentClose:
		return "TokenBlockCommentClose"

		// Literals and identifiers
	case TokenIdentifier:
		return "TokenIdentifier"
	case TokenLiteralInt:
		return "TokenLiteralInt"
	case TokenLiteralString:
		return "TokenLiteralString"
	case TokenLiteralChar:
		return "TokenLiteralChar"

	case TokenShort:
		return "TokenShort"
	case TokenInt:
		return "TokenInt"
	case TokenLong:
		return "TokenLong"
	case TokenFloat:
		return "TokenFloat"
	case TokenDouble:
		return "TokenDouble"
	case TokenVoid:
		return "TokenVoid"
	case TokenAuto:
		return "TokenAuto"
	case TokenBreak:
		return "TokenBreak"
	case TokenCase:
		return "TokenCase"
	case TokenContinue:
		return "TokenContinue"
	case TokenConst:
		return "TokenConst"
	case TokenDefault:
		return "TokenDefault"
	case TokenDo:
		return "TokenDo"
	case TokenElse:
		return "TokenElse"
	case TokenExtern:
		return "TokenExtern"
	case TokenEnum:
		return "TokenEnum"
	case TokenFor:
		return "TokenFor"
	case TokenGoto:
		return "TokenGoto"
	case TokenIf:
		return "TokenIf"
	case TokenInline:
		return "TokenInline"
	case TokenReturn:
		return "TokenReturn"
	case TokenRegister:
		return "TokenRegister"
	case TokenSwitch:
		return "TokenSwitch"
	case TokenStatic:
		return "TokenStatic"
	case TokenStruct:
		return "TokenStruct"
	case TokenSizeof:
		return "TokenSizeof"
	case TokenTypedef:
		return "TokenTypedef"
	case TokenUnion:
		return "TokenUnion"
	case TokenVolatile:
		return "TokenVolatile"
	case TokenWhile:
		return "TokenWhile"
	case TokenEOF:
		return "TokenEOF"
	}

	panic("invalid TokenKind")
}

// Token is a single lexed unit: its kind, byte offset, and length in the source.
type Token struct {
	Kind TokenKind
	Pos  uint32
	Len  uint32

	LiteralInt32 uint32

	Lexeme string
}

func (t Token) String() string {
	if t.Kind == TokenLiteralInt {
		return fmt.Sprintf("Token{Kind: %s, Pos: %d, Len: %d, LiteralInt32: %d}", t.Kind, t.Pos, t.Len, t.LiteralInt32)
	}
	return fmt.Sprintf("Token{Kind: %s, Pos: %d, Len: %d}", t.Kind, t.Pos, t.Len)
}

// LexError describes a lexer error.
type LexError struct {
	Msg string
	Pos uint32
}

func (e *LexError) Error() string {
	return fmt.Sprintf("lex error at %d: %s", e.Pos, e.Msg)
}

// Lexer holds the source string and current read position.
type Lexer struct {
	src string
	pos int
}

// NewLexer creates a Lexer for the given source string.
func NewLexer(src string) *Lexer {
	return &Lexer{src: src}
}

// peek returns the character at pos+n without advancing.
func (l *Lexer) peek(n int) byte {
	i := l.pos + n
	if i >= len(l.src) {
		return 0
	}
	return l.src[i]
}

// advance moves the position forward by n bytes.
func (l *Lexer) advance(n int) {
	l.pos += n
}

// skipWhitespace advances past spaces, tabs, and newlines.
func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.src) {
		switch l.src[l.pos] {
		case ' ', '\t', '\n', '\r':
			l.pos++
		default:
			return
		}
	}
}

// matchKeyword attempts to match a full keyword at the current position.
// A keyword only matches if it is not immediately followed by an alphanumeric
// character or underscore (i.e. it must be a complete token).
func (l *Lexer) matchKeyword(kw string) bool {
	end := l.pos + len(kw)
	if end > len(l.src) {
		return false
	}
	if l.src[l.pos:end] != kw {
		return false
	}
	// Ensure the keyword is not a prefix of a longer identifier.
	if end < len(l.src) && (isAlnum(l.src[end]) || l.src[end] == '_') {
		return false
	}
	l.pos = end
	return true
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isAlpha(c byte) bool { return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') }
func isAlnum(c byte) bool { return isDigit(c) || isAlpha(c) }

func toLowercase(c byte) byte { return c | 32 }

// lexWord tries to match a keyword at the current position.
// Returns the keyword's TokenKind and true on success, or 0 and false if
// the word is not a keyword (and the position is left unchanged).
func (l *Lexer) lexWord() (TokenKind, bool) {
	switch l.peek(0) {
	case 'a':
		if l.matchKeyword("auto") {
			return TokenAuto, true
		}
	case 'b':
		if l.matchKeyword("break") {
			return TokenBreak, true
		}
	case 'c':
		switch {
		case l.matchKeyword("case"):
			return TokenCase, true
		case l.matchKeyword("continue"):
			return TokenContinue, true
		case l.matchKeyword("const"):
			return TokenConst, true
		case l.matchKeyword("char"):
			return TokenCharKw, true
		}
	case 'd':
		switch {
		case l.matchKeyword("default"):
			return TokenDefault, true
		case l.matchKeyword("double"):
			return TokenDouble, true
		case l.matchKeyword("do"):
			return TokenDo, true
		}
	case 'e':
		switch {
		case l.matchKeyword("else"):
			return TokenElse, true
		case l.matchKeyword("enum"):
			return TokenEnum, true
		case l.matchKeyword("extern"):
			return TokenExtern, true
		}
	case 'f':
		switch {
		case l.matchKeyword("for"):
			return TokenFor, true
		case l.matchKeyword("float"):
			return TokenFloat, true
		}
	case 'g':
		if l.matchKeyword("goto") {
			return TokenGoto, true
		}
	case 'i':
		switch {
		case l.matchKeyword("inline"):
			return TokenInline, true
		case l.matchKeyword("int"):
			return TokenInt, true
		case l.matchKeyword("if"):
			return TokenIf, true
		}
	case 'l':
		if l.matchKeyword("long") {
			return TokenLong, true
		}
	case 'r':
		switch {
		case l.matchKeyword("return"):
			return TokenReturn, true
		case l.matchKeyword("register"):
			return TokenRegister, true
		}
	case 's':
		switch {
		case l.matchKeyword("switch"):
			return TokenSwitch, true
		case l.matchKeyword("static"):
			return TokenStatic, true
		case l.matchKeyword("struct"):
			return TokenStruct, true
		case l.matchKeyword("sizeof"):
			return TokenSizeof, true
		case l.matchKeyword("signed"):
			return TokenSigned, true
		case l.matchKeyword("short"):
			return TokenShort, true
		}
	case 't':
		if l.matchKeyword("typedef") {
			return TokenTypedef, true
		}
	case 'u':
		switch {
		case l.matchKeyword("union"):
			return TokenUnion, true
		case l.matchKeyword("unsigned"):
			return TokenUnsigned, true
		}
	case 'v':
		switch {
		case l.matchKeyword("volatile"):
			return TokenVolatile, true
		case l.matchKeyword("void"):
			return TokenVoid, true
		}
	case 'w':
		if l.matchKeyword("while") {
			return TokenWhile, true
		}
	}
	return 0, false
}

// NextToken lexes and returns the next token, advancing the lexer.
func (l *Lexer) NextToken() (Token, error) {
	l.skipWhitespace()

	start := l.pos
	if l.pos >= len(l.src) {
		return Token{
			Kind:   TokenEOF,
			Pos:    uint32(start),
			Len:    0,
			Lexeme: l.src[start:l.pos],
		}, nil
	}

	c0 := l.peek(0)
	c1 := l.peek(1)

	// --- Word tokens: keywords and identifiers ---
	if isAlpha(c0) || c0 == '_' {
		if kind, ok := l.lexWord(); ok {
			return Token{
				Kind:   kind,
				Pos:    uint32(start),
				Len:    uint32(l.pos - start),
				Lexeme: l.src[start:l.pos],
			}, nil
		}
		// Not a keyword: consume as identifier.
		for l.pos < len(l.src) && (isAlnum(l.src[l.pos]) || l.src[l.pos] == '_') {
			l.pos++
		}
		return Token{
			Kind:   TokenIdentifier,
			Pos:    uint32(start),
			Len:    uint32(l.pos - start),
			Lexeme: l.src[start:l.pos],
		}, nil
	}

	// --- Numeric literals ---
	if isDigit(c0) {
		if l.peek(0) == '0' {
			if toLowercase(l.peek(1)) == 'b' { // binary
				l.advance(2)

				value := uint32(0)
				for l.pos < len(l.src) && isAlnum(l.src[l.pos]) {
					if !(l.src[l.pos] >= '0' && l.src[l.pos] <= '1') {
						break
					}
					value *= 2
					value += uint32(l.src[l.pos] - '0')
					l.pos++
				}
				// check if the end of the number is a) a word boundary b) modifier (llu, ull, etc) c) out-of-range number
				return Token{
					Kind:         TokenLiteralInt,
					Pos:          uint32(start),
					Len:          uint32(l.pos - start),
					LiteralInt32: value,
					Lexeme:       l.src[start:l.pos],
				}, nil
			} else if toLowercase(l.peek(1)) == 'x' { // hex
				l.advance(2)

				value := uint32(0)
				for l.pos < len(l.src) && isAlnum(l.src[l.pos]) {
					if !((l.src[l.pos] >= '0' && l.src[l.pos] <= '9') || (toLowercase(l.src[l.pos]) >= 'a' && toLowercase(l.src[l.pos]) <= 'f')) {
						break
					}

					value *= 16
					if l.src[l.pos] >= '0' && l.src[l.pos] <= '9' {
						value += uint32(l.src[l.pos] - '0')
					} else if toLowercase(l.src[l.pos]) >= 'a' && toLowercase(l.src[l.pos]) <= 'f' {
						value += uint32(toLowercase(l.src[l.pos]) - 'a')
					}

					l.pos++
				}
				// check if the end of the number is a) a word boundary b) modifier (llu, ull, etc) c) out-of-range number
				return Token{
					Kind:         TokenLiteralInt,
					Pos:          uint32(start),
					Len:          uint32(l.pos - start),
					LiteralInt32: value,
				}, nil
			} else { // octal
				l.advance(1)

				value := uint32(0)
				for l.pos < len(l.src) && isAlnum(l.src[l.pos]) {
					if !(l.src[l.pos] >= '0' && l.src[l.pos] <= '8') {
						break
					}
					value *= 8
					value += uint32(l.src[l.pos] - '0')
					l.pos++
				}
				// check if the end of the number is a) a word boundary b) modifier (llu, ull, etc) c) out-of-range number
				return Token{
					Kind:         TokenLiteralInt,
					Pos:          uint32(start),
					Len:          uint32(l.pos - start),
					LiteralInt32: value,
					Lexeme:       l.src[start:l.pos],
				}, nil
			}
		}

		value := uint32(0)
		for l.pos < len(l.src) && isAlnum(l.src[l.pos]) {
			if !(l.src[l.pos] >= '0' && l.src[l.pos] <= '9') {
				break
			}
			value *= 10
			value += uint32(l.src[l.pos] - '0')
			l.pos++
		}
		// check if the end of the number is a) a word boundary b) modifier (llu, ull, etc) c) out-of-range number
		return Token{
			Kind:         TokenLiteralInt,
			Pos:          uint32(start),
			Len:          uint32(l.pos - start),
			LiteralInt32: value,
			Lexeme:       l.src[start:l.pos],
		}, nil
	}

	// --- Operators and punctuation ---
	var kind TokenKind
	switch c0 {
	case '!':
		if c1 == '=' {
			kind = TokenBangEq
			l.advance(2)
		} else {
			kind = TokenBang
			l.advance(1)
		}
	case '%':
		if c1 == '=' {
			kind = TokenPercentEq
			l.advance(2)
		} else {
			kind = TokenPercent
			l.advance(1)
		}
	case '&':
		switch c1 {
		case '&':
			kind = TokenAndAnd
			l.advance(2)
		case '=':
			kind = TokenAndEq
			l.advance(2)
		default:
			kind = TokenAnd
			l.advance(1)
		}
	case '(':
		kind = TokenLParen
		l.advance(1)
	case ')':
		kind = TokenRParen
		l.advance(1)
	case '*':
		switch c1 {
		case '=':
			kind = TokenStarEq
			l.advance(2)
		case '/':
			kind = TokenBlockCommentClose
			l.advance(2)
		default:
			kind = TokenStar
			l.advance(1)
		}
	case '+':
		switch c1 {
		case '=':
			kind = TokenPlusEq
			l.advance(2)
		case '+':
			kind = TokenPlusPlus
			l.advance(2)
		default:
			kind = TokenPlus
			l.advance(1)
		}
	case ',':
		kind = TokenComma
		l.advance(1)
	case '-':
		switch c1 {
		case '=':
			kind = TokenMinusEq
			l.advance(2)
		case '-':
			kind = TokenMinusMinus
			l.advance(2)
		case '>':
			kind = TokenArrow
			l.advance(2)
		default:
			kind = TokenMinus
			l.advance(1)
		}
	case '.':
		kind = TokenDot
		l.advance(1)
	case '/':
		switch c1 {
		case '=':
			kind = TokenFSlashEq
			l.advance(2)
		case '/':
			kind = TokenLineComment
			l.advance(2)
		case '*':
			kind = TokenBlockCommentOpen
			l.advance(2)
		default:
			kind = TokenFSlash
			l.advance(1)
		}
	case ':':
		kind = TokenColon
		l.advance(1)
	case ';':
		kind = TokenSemicolon
		l.advance(1)
	case '<':
		if c1 == '=' {
			kind = TokenLTEq
			l.advance(2)
		} else {
			kind = TokenLT
			l.advance(1)
		}
	case '=':
		if c1 == '=' {
			kind = TokenEqEq
			l.advance(2)
		} else {
			kind = TokenEq
			l.advance(1)
		}
	case '>':
		if c1 == '=' {
			kind = TokenGTEq
			l.advance(2)
		} else {
			kind = TokenGT
			l.advance(1)
		}
	case '?':
		kind = TokenQM
		l.advance(1)
	case '[':
		kind = TokenLBracket
		l.advance(1)
	case ']':
		kind = TokenRBracket
		l.advance(1)
	case '^':
		if c1 == '=' {
			kind = TokenCaretEq
			l.advance(2)
		} else {
			kind = TokenCaret
			l.advance(1)
		}
	case '{':
		kind = TokenLBrace
		l.advance(1)
	case '|':
		switch c1 {
		case '=':
			kind = TokenPipeEq
			l.advance(2)
		case '|':
			kind = TokenPipePipe
			l.advance(2)
		default:
			kind = TokenPipe
			l.advance(1)
		}
	case '}':
		kind = TokenRBrace
		l.advance(1)
	case '~':
		if c1 == '=' {
			kind = TokenTildeEq
			l.advance(2)
		} else {
			kind = TokenTilde
			l.advance(1)
		}
	default:
		l.pos++
		return Token{Pos: uint32(start)}, &LexError{
			Msg: fmt.Sprintf("unexpected character %q", c0),
			Pos: uint32(start),
		}
	}

	return Token{
		Kind:   kind,
		Pos:    uint32(start),
		Len:    uint32(l.pos - start),
		Lexeme: l.src[start:l.pos],
	}, nil
}

// PeekToken returns the next token without consuming it.
func (l *Lexer) PeekToken() (Token, error) {
	saved := l.pos
	tok, err := l.NextToken()
	l.pos = saved
	return tok, err
}

// MatchToken consumes the next token if it matches the expected kind.
func (l *Lexer) MatchToken(expected TokenKind) bool {
	saved := l.pos
	tok, err := l.PeekToken()
	if err == nil && tok.Kind == expected {
		l.NextToken()
		return true
	}
	l.pos = saved
	return false
}

// Tokenize lexes the entire source into a slice of tokens.
func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token
	for {
		tok, err := l.NextToken()
		if err != nil {
			return tokens, err
		}
		tokens = append(tokens, tok)
		if tok.Kind == TokenEOF {
			break
		}
	}
	return tokens, nil
}
