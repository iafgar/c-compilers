package main

import "fmt"

type AstParser struct {
	lex Lexer
}

func NewAstParser(src string) AstParser {
	p := AstParser{lex: *NewLexer(src)}
	return p
}

type Comparable interface {
	Equals(Comparable) bool
}

type SExpression interface {
	SExpr(int) string
}

type Expr interface {
	Comparable
	SExpression
	isExpr()
}

type ExprLiteral struct {
	Value Token
}

type ExprFuncCall struct {
	Identifier Token
	Args       []Expr
}

type ExprPrefix struct {
	Op    Token
	Inner Expr
}

type ExprPostfix struct {
	Op    Token
	Inner Expr
}

type ExprBinary struct { // infix
	Op    Token
	Left  Expr
	Right Expr
}

type ExprTernary struct {
	Op    Token
	Left  Expr
	Mid   Expr
	Right Expr
}

func (ExprLiteral) isExpr()  {}
func (ExprFuncCall) isExpr() {}
func (ExprPrefix) isExpr()   {}
func (ExprPostfix) isExpr()  {}
func (ExprBinary) isExpr()   {}
func (ExprTernary) isExpr()  {}

func (self ExprLiteral) Equals(other Comparable) bool {
	switch o := other.(type) {
	case ExprLiteral:
		return self.Value.LiteralInt32 == o.Value.LiteralInt32
	case *ExprLiteral:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (self ExprFuncCall) Equals(other Comparable) bool {
	panic("ExprFuncCall.Equals not implemented")
}

func (self ExprPrefix) Equals(other Comparable) bool {
	switch o := other.(type) {
	case ExprPrefix:
		return self.Inner.Equals(o.Inner)
	case *ExprPrefix:
		return self.Inner.Equals(*o)
	default:
		return false
	}
}

func (self ExprPostfix) Equals(other Comparable) bool {
	switch o := other.(type) {
	case ExprPostfix:
		return self.Inner.Equals(o.Inner)
	case *ExprPostfix:
		return self.Inner.Equals(*o)
	default:
		return false
	}
}

func (self ExprBinary) Equals(other Comparable) bool {
	switch o := other.(type) {
	case ExprBinary:
		if self.Op.Kind != o.Op.Kind {
			return false
		}
		if !self.Left.Equals(o.Left) {
			return false
		}
		return self.Right.Equals(o.Right)
	case *ExprBinary:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (self ExprTernary) Equals(other Comparable) bool {
	panic("ExprTernary.Equals not implemented")
}

func padSExpr(ident int) string {
	return fmt.Sprintf("%*s", ident*2, "")
}

func (self ExprLiteral) SExpr(ident int) string {
	// return fmt.Sprintf("(identifier %s)", self.Value.Lexeme)
	if self.Value.Kind == TokenLiteralInt {
		return fmt.Sprintf("%s", self.Value.Lexeme)
	}

	return fmt.Sprintf("'%s'", self.Value.Lexeme)
}

func (self ExprFuncCall) SExpr(ident int) string {
	pad := padSExpr(ident)
	return fmt.Sprintf("(func-call %s\n%s%s)", self.Identifier.Lexeme, pad, "args")
}

func (self ExprPrefix) SExpr(ident int) string {
	return fmt.Sprintf("(pre %s %s)", self.Op.Lexeme, self.Inner.SExpr(ident+1))
}

func (self ExprPostfix) SExpr(ident int) string {
	return fmt.Sprintf("(post %s %s)", self.Op.Lexeme, self.Inner.SExpr(ident+1))
}

func (self ExprBinary) SExpr(ident int) string {
	pad := padSExpr(ident + 1)
	return fmt.Sprintf("(%s %s\n%s%s\n%s)", self.Op.Lexeme,
		self.Left.SExpr(ident+1),
		pad, self.Right.SExpr(ident+1),
		padSExpr(ident),
	)
}

func (self ExprTernary) SExpr(ident int) string {
	pad := padSExpr(ident)
	return fmt.Sprintf("(? %s\n%s%s\n%s%s)", self.Left.SExpr(ident+1), pad, self.Mid.SExpr(ident+1), pad, self.Mid.SExpr(ident+1))
}

type Precedence int

const (
	PrecedenceInvalid Precedence = iota
	PrecedenceMin
	PrecedenceComma
	PrecedenceAssignment
	PrecedenceConditional
	PrecedenceLogicOr
	PrecedenceLogicAnd
	PrecedenceComparison
	PrecedenceRelational
	PrecedenceSum
	PrecedenceProduct
	PrecedenceUnary
	PrecedenceGrouping
	PrecedenceLiteral
)

func (t *Token) IsBinary() bool {
	switch t.Kind {
	// Comma
	case TokenComma:
		fallthrough

	// Assignment
	case TokenEq:
		fallthrough
	case TokenPlusEq:
		fallthrough
	case TokenMinusEq:
		fallthrough
	case TokenStarEq:
		fallthrough
	case TokenFSlashEq:
		fallthrough
	case TokenPercentEq:
		fallthrough

	// Conditional
	case TokenQM:
		fallthrough

	// LogicOr
	case TokenPipePipe:
		fallthrough

	// LogicAnd
	case TokenAndAnd:
		fallthrough

	// Comparison
	case TokenEqEq:
		fallthrough
	case TokenBangEq:
		fallthrough

	// Relational
	case TokenGT:
		fallthrough
	case TokenLT:
		fallthrough
	case TokenGTEq:
		fallthrough
	case TokenLTEq:
		fallthrough

	// Sum
	case TokenPlus:
		fallthrough
	case TokenMinus:
		fallthrough

	// Product
	case TokenStar:
		fallthrough
	case TokenFSlash:
		fallthrough
	case TokenPercent:
		return true

	default:
		return false
	}
}

func (t *Token) GetBinaryPrecedence() Precedence {
	switch t.Kind {
	// Assignment
	case TokenEq:
		fallthrough
	case TokenPlusEq:
		fallthrough
	case TokenMinusEq:
		fallthrough
	case TokenStarEq:
		fallthrough
	case TokenFSlashEq:
		fallthrough
	case TokenPercentEq:
		return PrecedenceAssignment

	// Conditional
	case TokenQM:
		return PrecedenceConditional

	// LogicOr
	case TokenPipePipe:
		return PrecedenceLogicOr

	// LogicAnd
	case TokenAndAnd:
		return PrecedenceLogicAnd

	// Comparison
	case TokenEqEq:
		fallthrough
	case TokenBangEq:
		return PrecedenceComparison

	// Relational
	case TokenGT:
		fallthrough
	case TokenLT:
		fallthrough
	case TokenGTEq:
		fallthrough
	case TokenLTEq:
		return PrecedenceRelational

	// Sum
	case TokenPlus:
		fallthrough
	case TokenMinus:
		return PrecedenceSum

	// Product
	case TokenStar:
		fallthrough
	case TokenFSlash:
		fallthrough
	case TokenPercent:
		return PrecedenceProduct

	// Literal
	case TokenLiteralInt:
		return PrecedenceLiteral

	default:
		return PrecedenceInvalid
	}
}

func (p *AstParser) TryParseExprFactor() (Expr, error) {
	tok, err := p.lex.PeekToken()
	if err != nil {
		return nil, err
	}

	var factor Expr
	switch tok.Kind {
	case TokenLiteralInt:
		p.lex.NextToken()
		return &ExprLiteral{
			Value: tok,
		}, nil
	case TokenIdentifier:
		p.lex.NextToken()
		if p.lex.MatchToken(TokenLParen) {
			panic("TODO: Implement function calls")
		}
		factor = ExprLiteral{
			Value: tok,
		}
	case TokenLParen:
		p.lex.NextToken()
		expr, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			return nil, err
		}
		p.lex.MatchToken(TokenRParen)
		factor = expr

	// Prefix operators
	case TokenPlusPlus:
		fallthrough
	case TokenMinusMinus:
		fallthrough
	case TokenBang:
		fallthrough
	case TokenTilde:
		fallthrough
	case TokenStar:
		fallthrough
	case TokenAnd:
		p.lex.NextToken()

		expr, err := p.TryParseExpr(PrecedenceUnary)
		if err != nil {
			return nil, err
		}
		factor = ExprPrefix{
			Op:    tok,
			Inner: expr,
		}
	default:
		return nil, fmt.Errorf("something something")
	}

	tok, err = p.lex.PeekToken()
	if err != nil {
		return nil, err
	}

	if tok.Kind == TokenPlusPlus || tok.Kind == TokenMinusMinus {
		p.lex.NextToken()
		node := ExprPostfix{
			Op:    tok,
			Inner: factor,
		}
		factor = node
	}

	return factor, nil
}

func (p *AstParser) TryParseExpr(minPrec Precedence) (Expr, error) {
	left, err := p.TryParseExprFactor()
	if err != nil {
		return nil, err
	}

	tok, err := p.lex.PeekToken()
	if err != nil {
		return nil, err
	}
	for tok.IsBinary() && tok.GetBinaryPrecedence() > minPrec {
		switch tok.Kind {
		case TokenEq:
			p.lex.NextToken()

			right, err := p.TryParseExpr(PrecedenceMin)
			if err != nil {
				return nil, err
			}

			node := &ExprBinary{
				Op:    tok,
				Left:  left,
				Right: right,
			}

			left = node
		case TokenQM:
			p.lex.NextToken()
			panic("ternary operator")
		default:
			p.lex.NextToken()

			right, err := p.TryParseExpr(tok.GetBinaryPrecedence())
			if err != nil {
				return nil, err
			}

			node := &ExprBinary{
				Op:    tok,
				Left:  left,
				Right: right,
			}
			left = node
		}

		tok, err = p.lex.PeekToken()
		if err != nil {
			panic(err)
		}
	}

	return left, nil
}

type BlockItem interface {
	Comparable
	isBlockItem()
}

type Stmt interface {
	BlockItem
	isStmt()
}

type StmtNull struct{}

type StmtIf struct {
	Cond     Expr
	ThenStmt Stmt
	ElseStmt Stmt
}

type StmtSwitch struct {
	Cond Expr
}

type StmtWhile struct {
	Cond Expr
	Body Stmt
}

type StmtDoWhile struct {
	Cond Expr
	Body Stmt
}

type StmtFor struct {
	Pre  Decl
	Cond Expr
	Post Expr
	Body Stmt
}

type StmtReturn struct {
	Value Expr
}

type StmtBlock struct {
	Items []BlockItem
}

type StmtExpr struct {
	Expr Expr
}

func (s StmtNull) isStmt()    {}
func (s StmtIf) isStmt()      {}
func (s StmtSwitch) isStmt()  {}
func (s StmtWhile) isStmt()   {}
func (s StmtDoWhile) isStmt() {}
func (s StmtFor) isStmt()     {}
func (s StmtReturn) isStmt()  {}
func (s StmtBlock) isStmt()   {}
func (s StmtExpr) isStmt()    {}

func (StmtNull) isBlockItem()    {}
func (StmtIf) isBlockItem()      {}
func (StmtSwitch) isBlockItem()  {}
func (StmtWhile) isBlockItem()   {}
func (StmtDoWhile) isBlockItem() {}
func (StmtFor) isBlockItem()     {}
func (StmtReturn) isBlockItem()  {}
func (StmtBlock) isBlockItem()   {}
func (StmtExpr) isBlockItem()    {}

func (self StmtNull) Equals(other Comparable) bool {
	switch other.(type) {
	case StmtNull:
		return true
	case *StmtNull:
		return true
	default:
		return false
	}
}

func (self StmtIf) Equals(other Comparable) bool {
	switch o := other.(type) {
	case StmtIf:
		if !self.Cond.Equals(o.Cond) {
			return false
		}
		if !self.ThenStmt.Equals(o.ThenStmt) {
			return false
		}
		return self.ElseStmt.Equals(o.ElseStmt)
	case *StmtIf:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (s StmtSwitch) Equals(other Comparable) bool {
	panic("not implemented")
}

func (self StmtWhile) Equals(other Comparable) bool {
	switch o := other.(type) {
	case StmtWhile:
		if !self.Cond.Equals(o.Cond) {
			return false
		}
		return self.Body.Equals(o.Body)
	case *StmtWhile:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (self StmtDoWhile) Equals(other Comparable) bool {
	switch o := other.(type) {
	case StmtDoWhile:
		if !self.Cond.Equals(o.Cond) {
			return false
		}
		return self.Body.Equals(o.Body)
	case *StmtDoWhile:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (self StmtFor) Equals(other Comparable) bool {
	switch o := other.(type) {
	case StmtFor:
		if !self.Pre.Equals(o.Pre) {
			return false
		}
		if !self.Cond.Equals(o.Cond) {
			return false
		}
		if !self.Post.Equals(o.Post) {
			return false
		}
		return self.Body.Equals(o.Body)
	case *StmtFor:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (self StmtReturn) Equals(other Comparable) bool {
	switch o := other.(type) {
	case StmtReturn:
		return self.Value.Equals(o.Value)
	case *StmtReturn:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (self StmtBlock) Equals(other Comparable) bool {
	switch o := other.(type) {
	case StmtBlock:
		for i := range self.Items {
			if !self.Items[i].Equals(o.Items[i]) {
				return false
			}
		}
		return true
	case *StmtBlock:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (self StmtExpr) Equals(other Comparable) bool {
	switch o := other.(type) {
	case StmtExpr:
		return self.Expr.Equals(o.Expr)
	case *StmtExpr:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

type Decl interface {
	BlockItem
	isDelc()
}

type DeclVar struct {
	Identifier Token
	Definition Expr
}

type DeclFunc struct {
	Identifier string
	Params     []string
	Definition *StmtBlock
}

func (d DeclVar) isDelc()  {}
func (d DeclFunc) isDelc() {}

func (d DeclVar) isBlockItem()  {}
func (d DeclFunc) isBlockItem() {}

func (self DeclVar) Equals(other Comparable) bool {
	return false
}

func (self DeclFunc) Equals(other Comparable) bool {
	switch o := other.(type) {
	case DeclFunc:
		if self.Identifier != o.Identifier {
			return false
		}

		if len(self.Params) != len(o.Params) {
			return false
		}

		for i := range self.Params {
			if self.Params[i] != o.Params[i] {
				return false
			}
		}

		if self.Definition == nil && o.Definition == nil {
			return true
		} else if self.Definition != nil && o.Definition != nil {
			return self.Definition.Equals(o.Definition)
		}

		return false
	case *DeclFunc:
		if o == nil {
			return false
		}
		return self.Equals(*o)
	default:
		return false
	}
}

func (p *AstParser) TryParseBlockItem() (BlockItem, error) {
	stmt, err := p.TryParseStmt()
	if err != nil {
		if true { // if invalid stmt
			decl, err := p.TryParseDecl()
			if err != nil {
				return nil, err
			}
			return decl, nil
		}
		return nil, err
	}

	return stmt, nil
}

func (p *AstParser) TryParseBlock() (StmtBlock, error) {
	block := StmtBlock{
		Items: make([]BlockItem, 0),
	}

	for {
		if p.lex.MatchToken(TokenRBrace) {
			break
		}

		blockItem, err := p.TryParseBlockItem()
		if err != nil {
			panic("xx")
		}
		block.Items = append(block.Items, blockItem)
	}
	return block, nil
}

func (p *AstParser) TryParseStmt() (Stmt, error) {
	tok, err := p.lex.PeekToken()
	if err != nil {
		return nil, err
	}
	switch tok.Kind {
	case TokenSemicolon:
		p.lex.NextToken()
		return &StmtNull{}, nil
	case TokenIf:
		p.lex.NextToken()

		if !p.lex.MatchToken(TokenLParen) {
			return nil, err
		}

		cond, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			return nil, err
		}
		if !p.lex.MatchToken(TokenRParen) {
			panic("xx")
		}

		thenStmt, err := p.TryParseStmt()
		if err != nil {
			return nil, err
		}

		if p.lex.MatchToken(TokenElse) {
			elseStmt, err := p.TryParseStmt()
			if err != nil {
				return nil, err
			}
			return &StmtIf{
				Cond:     cond,
				ThenStmt: thenStmt,
				ElseStmt: elseStmt,
			}, nil
		}

		return &StmtIf{
			Cond:     cond,
			ThenStmt: thenStmt,
		}, nil
	case TokenSwitch:
		panic("not implemented yet unu")
	case TokenWhile:
		p.lex.NextToken()

		if !p.lex.MatchToken(TokenLParen) {
			panic("sdfsd")
		}
		cond, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			panic(err)
		}
		if !p.lex.MatchToken(TokenRParen) {
			panic("sdfs")
		}

		body, err := p.TryParseStmt()
		if err != nil {
			panic("xx")
		}

		return &StmtWhile{
			Cond: cond,
			Body: body,
		}, nil
	case TokenDo:
		p.lex.NextToken()

		body, err := p.TryParseStmt()
		if err != nil {
			panic("xx")
		}

		if !p.lex.MatchToken(TokenWhile) {
			panic("xx")
		}
		if !p.lex.MatchToken(TokenLParen) {
			panic("xx")
		}
		cond, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			panic("xx")
		}
		if !p.lex.MatchToken(TokenLParen) {
			panic("xx")
		}
		if !p.lex.MatchToken(TokenSemicolon) {
			panic("xx")
		}

		return &StmtDoWhile{
			Cond: cond,
			Body: body,
		}, nil
	case TokenFor:
		p.lex.NextToken()

		if !p.lex.MatchToken(TokenLParen) {
			panic("xx")
		}
		pre, err := p.TryParseDecl()
		if err != nil {
			panic("xx")
		}
		cond, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			panic("xx")
		}
		if !p.lex.MatchToken(TokenSemicolon) {
			panic("xx")
		}
		post, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			panic("xx")
		}
		if !p.lex.MatchToken(TokenLParen) {
			panic("xx")
		}
		body, err := p.TryParseStmt()
		if err != nil {
			panic("xx")
		}

		return &StmtFor{
			Pre:  pre,
			Cond: cond,
			Post: post,
			Body: body,
		}, nil
	case TokenReturn:
		p.lex.NextToken()
		expr, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			return nil, err
		}
		if !p.lex.MatchToken(TokenSemicolon) {
			return nil, fmt.Errorf("sdfsdf")
		}

		return &StmtReturn{
			Value: expr,
		}, nil
	case TokenLBrace:
		p.lex.NextToken()

		block, err := p.TryParseBlock()
		if err != nil {
			return nil, err
		}
		return block, nil
	default:
		expr, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			return nil, err
		}
		if !p.lex.MatchToken(TokenSemicolon) {
			panic("sdfs")
		}
		return StmtExpr{
			Expr: expr,
		}, nil
	}

}

func (p *AstParser) TryParseDecl() (Decl, error) {
	if !p.lex.MatchToken(TokenInt) {
		panic("sdfsdf")
	}

	identifier, err := p.lex.PeekToken()
	if err != nil {
		panic("sdfsdf")
	}
	if identifier.Kind != TokenIdentifier {
		panic("not a valid identifier")
	}
	p.lex.NextToken()

	tok, err := p.lex.PeekToken()
	if err != nil {
		panic("sdf")
	}

	switch tok.Kind {
	case TokenLParen:
		// it's either a function definition or declaration
		p.lex.NextToken()

		// parse parameter list
		paramList := make([]string, 0)
		tok, err := p.lex.PeekToken()
		if err != nil {
			panic("lkj")
		}
		if tok.Kind == TokenVoid {
			// empty param list
			p.lex.NextToken()
			if !p.lex.MatchToken(TokenRParen) {
				panic("invalid parameter list")
			}
		} else {
			for {
				if !p.lex.MatchToken(TokenInt) {
					panic("not a valid type")
				}
				p.lex.NextToken()

				paramIdentifier, err := p.lex.PeekToken()
				if err != nil {
					panic("lksdlk")
				}
				if paramIdentifier.Kind != TokenIdentifier {
					panic("not a valid identifier")
				}

				paramList = append(paramList, paramIdentifier.Lexeme)

				tok, err := p.lex.PeekToken()
				if err != nil {
					panic("sdfsd")
				}
				if tok.Kind == TokenComma {
					p.lex.NextToken()
				} else if tok.Kind == TokenRParen {
					p.lex.NextToken()
					break
				} else {
					panic("invalid token.Kind")
				}
			}
		}

		tok, err = p.lex.PeekToken()
		if err != nil {
			panic("lkjsdlfks")
		}

		switch tok.Kind {
		case TokenSemicolon:
			p.lex.NextToken()

			return DeclFunc{
				Identifier: identifier.Lexeme,
				Params:     paramList,
				Definition: nil,
			}, nil

		case TokenLBrace:
			p.lex.NextToken()

			block, err := p.TryParseBlock()
			if err != nil {
				panic("error parsing function's body")
			}

			return DeclFunc{
				Identifier: identifier.Lexeme,
				Params:     paramList,
				Definition: &block,
			}, nil
		default:
			panic("invalid function definition")
		}
	case TokenSemicolon:
		// variable declaration (tentative definition)
		p.lex.NextToken()
		return &DeclVar{
			Identifier: identifier,
		}, nil
	case TokenEq:
		// variable definition
		p.lex.NextToken()
		expr, err := p.TryParseExpr(PrecedenceMin)
		if err != nil {
			panic("lkjl")
		}
		if !p.lex.MatchToken(TokenSemicolon) {
			panic("sdfsd")
		}
		return &DeclVar{
			Identifier: identifier,
			Definition: expr,
		}, nil
	default:
		panic("invalid token.Kind")
	}
}

type AstProgram struct {
	TopLevel []Decl
}

func (p *AstParser) TryParseProgram() AstProgram {
	return AstProgram{}
}
