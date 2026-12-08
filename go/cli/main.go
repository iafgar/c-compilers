package main

import (
	"fmt"
)

const src = `int main(void) {
    int x = 42;
    if (x >= 10 && x != 0) {
        return x;
    }
    return 0;
}`

func main2() {
	lex := NewLexer(src)
	tokens, err := lex.Tokenize()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	for _, tok := range tokens {
		end := int(tok.Pos) + int(tok.Len)
		if end > len(src) {
			end = len(src)
		}
		fmt.Printf("%-20s %q\n", tok, src[tok.Pos:end])
	}
}

func main() {
	p := NewAstParser("var1 = var2 = *ptr = x++ + 15")
	expr, err := p.TryParseExpr(PrecedenceMin)
	if err != nil {
		panic("sdf")
	}

	fmt.Print(expr.SExpr(0))
}
