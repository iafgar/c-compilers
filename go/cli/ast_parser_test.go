package main

import (
	"testing"
)

func assertExpr(t *testing.T, caseIndex int, src string, want Expr) {
	t.Helper()
	p := NewAstParser(src)
	expr, err := p.TryParseExpr(PrecedenceMin)
	if err != nil {
		t.Fatalf("unexpected lex error: %v", err)
	}
	if !expr.Equals(want) {
		t.Fatalf("error  at case %d.", caseIndex)
	}
}

func assertStmt(t *testing.T, caseIndex int, src string, want Stmt) {
	t.Helper()
	p := NewAstParser(src)
	stmt, err := p.TryParseStmt()
	if err != nil {
		t.Fatalf("xx")
	}
	if !stmt.Equals(want) {
		t.Fatalf("error at case %d", caseIndex)
	}
}

func assertFunc(t *testing.T, caseIndex int, src string, want Decl) {
	t.Helper()
	p := NewAstParser(src)
	decl, err := p.TryParseDecl()
	if err != nil {
		panic("error parsing the function")
	}

	if !decl.Equals(want) {
		t.Errorf("asdfs")
	}
}

func TestParseExpr(t *testing.T) {
	cases := []struct {
		src  string
		expr Expr
		do   bool
	}{
		// {
		// 	src: "(7 + 13) * (5 + 11)",
		// 	expr: ExprBinary{
		// 		Op: Token{Kind: TokenStar, Lexeme: "*"},
		// 		Left: ExprBinary{
		// 			Op:    Token{Kind: TokenPlus, Lexeme: "+"},
		// 			Left:  ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 7, Lexeme: "7"}},
		// 			Right: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 13, Lexeme: "13"}},
		// 		},
		// 		Right: ExprBinary{
		// 			Op:    Token{Kind: TokenPlus, Lexeme: "+"},
		// 			Left:  ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 5, Lexeme: "5"}},
		// 			Right: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 11, Lexeme: "11"}},
		// 		},
		// 	},
		// 	do: true,
		// },
		// {
		// 	src: "7 + 13 * 5 + 1",
		// 	expr: ExprBinary{
		// 		Op: Token{Kind: TokenPlus, Lexeme: "+"},
		// 		Left: ExprBinary{
		// 			Op:   Token{Kind: TokenPlus, Lexeme: "+"},
		// 			Left: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 7, Lexeme: "7"}},
		// 			Right: ExprBinary{
		// 				Op:    Token{Kind: TokenStar, Lexeme: "*"},
		// 				Left:  ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 13, Lexeme: "13"}},
		// 				Right: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 5, Lexeme: "5"}},
		// 			},
		// 		},
		// 		Right: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 1, Lexeme: "1"}},
		// 	},
		// 	do: true,
		// },
		// {
		// 	src: "var1 = var2 = *ptr = x++",
		// 	expr: ExprBinary{
		// 		Op:   Token{Kind: TokenEq, Lexeme: "="},
		// 		Left: ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "var1"}},
		// 		Right: ExprBinary{
		// 			Op:   Token{Kind: TokenEq, Lexeme: "="},
		// 			Left: ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "var2"}},
		// 			Right: ExprBinary{
		// 				Op: Token{Kind: TokenEq, Lexeme: "="},
		// 				Left: ExprPrefix{
		// 					Op:    Token{Kind: TokenStar, Lexeme: "*"},
		// 					Inner: ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "ptr"}},
		// 				},
		// 				Right: ExprPostfix{
		// 					Op:    Token{Kind: TokenStar, Lexeme: "++"},
		// 					Inner: ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "x"}},
		// 				},
		// 			},
		// 		},
		// 	},
		// 	do: true,
		// },
		{
			src: "*x++ = 0",
			expr: ExprBinary{
				Op: Token{Kind: TokenEq, Lexeme: "="},
				Left: ExprPrefix{
					Op: Token{Kind: TokenStar, Lexeme: "*"},
					Inner: ExprPostfix{
						Op:    Token{Kind: TokenPlusPlus, Lexeme: "++"},
						Inner: ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "x"}},
					},
				},
				Right: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 0, Lexeme: "0"}},
			},
			do: true,
		},
	}
	for i, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			if tc.do {
				assertExpr(t, i, tc.src, tc.expr)
			}
		})
	}
}

func TestParseStmt(t *testing.T) {
	cases := []struct {
		src  string
		stmt Stmt
		do   bool
	}{
		{
			src:  ";",
			stmt: StmtNull{},
			// do:   true,
		},
		{
			src: "if(some_var > 5) ++some_var; else { some_var = 0; x++; }",
			stmt: StmtIf{
				Cond: ExprBinary{
					Op:    Token{Kind: TokenGT},
					Left:  ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "some_var"}},
					Right: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 5, Lexeme: "3"}},
				},
				ThenStmt: StmtExpr{
					Expr: ExprPrefix{
						Op:    Token{Kind: TokenPlusPlus, Lexeme: "++"},
						Inner: ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "some_var"}},
					},
				},
				ElseStmt: StmtBlock{
					Items: []BlockItem{
						StmtExpr{
							Expr: ExprBinary{
								Op:    Token{Kind: TokenEq},
								Left:  ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "some_var"}},
								Right: ExprLiteral{Value: Token{Kind: TokenLiteralInt, LiteralInt32: 0, Lexeme: "0"}},
							},
						},
						StmtExpr{
							Expr: ExprPostfix{
								Op:    Token{Kind: TokenPlusPlus},
								Inner: ExprLiteral{Value: Token{Kind: TokenIdentifier, Lexeme: "x"}},
							},
						},
					},
				},
			},
			do: true,
		},
		{
			src:  "switch (x) { case 1: return \"one\"; break; case 2: return \"two\": default: return \"other\"; }",
			stmt: StmtSwitch{},
			// do: true,
		},
		{
			src:  "while(1) { ++some_var; }",
			stmt: StmtWhile{},
			// do: true,
		},
		{
			src:  "for(int i = 0; i < 10; ++i) { x *= 2; }",
			stmt: StmtFor{},
			// do: true,
		},
		{
			src:  "return 11;",
			stmt: StmtReturn{},
			// do: true,
		},
		{
			src:  "some_var += 1;",
			stmt: StmtExpr{},
			// do: true,
		},
		{
			src:  "some_function(1, 666);",
			stmt: StmtExpr{},
			// do: true,
		},
	}

	for i, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			if tc.do {
				assertStmt(t, i, tc.src, tc.stmt)
			}
		})
	}
}

func TestParseDecl(t *testing.T) {
	cases := []struct {
		src string
		fn  Decl
	}{
		// {
		// 	src: "int main(void) { return 13; }",
		// 	fn: DeclFunc{
		// 		Identifier: "main",
		// 		Params:     make([]string, 0),
		// 		Definition: &StmtBlock{
		// 			items: []BlockItem{
		// 				StmtReturn{
		// 					Value: ExprLiteral{
		// 						Value: Token{Kind: TokenLiteralInt, LiteralInt32: 13, Lexeme: "13"},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// },
	}

	for i, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			assertFunc(t, i, tc.src, tc.fn)
		})
	}
}
