package parser_test

import (
	"fmt"
	"testing"

	"text-processor/internal/model"
	"text-processor/internal/parser"
)

func TestParse_Words(t *testing.T) {
	tokens := parser.Parse("hello world")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	for _, tok := range tokens {
		if tok.Type != model.TokenWord {
			t.Errorf("expected word token, got %v", tok.Type)
		}
	}
}

func TestParse_Command(t *testing.T) {
	tokens := parser.Parse("hello (up)")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	if tokens[1].Type != model.TokenCommand {
		t.Errorf("expected command token")
	}
	if tokens[1].Cmd != "up" {
		t.Errorf("expected cmd=up, got %q", tokens[1].Cmd)
	}
}

func TestParse_CommandWithCount(t *testing.T) {
	tokens := parser.Parse("(cap, 3)")
	fmt.Println(tokens)
	if len(tokens) != 1 || tokens[0].Cmd != "cap" || tokens[0].Count != 3 {
		t.Errorf("unexpected command token: %+v", tokens[0])
	}
}

func TestParse_Punctuation(t *testing.T) {
	tokens := parser.Parse("Hello !")
	found := false
	for _, tok := range tokens {
		if tok.Type == model.TokenPunct && tok.Value == "!" {
			found = true
		}
	}
	if !found {
		t.Error("expected punctuation token '!'")
	}
}

func TestParse_AttachedPunctuation(t *testing.T) {
	// "hello," should produce word "hello" + punct ","
	tokens := parser.Parse("hello,")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens for 'hello,', got %d", len(tokens))
	}
	if tokens[0].Value != "hello" {
		t.Errorf("expected 'hello', got %q", tokens[0].Value)
	}
	if tokens[1].Type != model.TokenPunct {
		t.Errorf("expected punct token")
	}
}
