package transformer_test

import (
	"testing"

	"text-processor/internal/model"
	"text-processor/internal/transformer"
)

func word(v string) model.Token { return model.Token{Type: model.TokenWord, Value: v} }
func cmd(c string, n int) model.Token {
	return model.Token{Type: model.TokenCommand, Cmd: c, Count: n}
}

func TestApply_Up(t *testing.T) {
	tokens := []model.Token{word("hello"), cmd("up", 0)}
	out := transformer.Apply(tokens)
	if len(out) != 1 || out[0].Value != "HELLO" {
		t.Errorf("expected HELLO, got %+v", out)
	}
}

func TestApply_Low(t *testing.T) {
	tokens := []model.Token{word("WORLD"), cmd("low", 0)}
	out := transformer.Apply(tokens)
	if out[0].Value != "world" {
		t.Errorf("expected world, got %q", out[0].Value)
	}
}

func TestApply_Cap(t *testing.T) {
	tokens := []model.Token{word("hELLO"), cmd("cap", 0)}
	out := transformer.Apply(tokens)
	if out[0].Value != "Hello" {
		t.Errorf("expected Hello, got %q", out[0].Value)
	}
}

func TestApply_UpN(t *testing.T) {
	tokens := []model.Token{word("foo"), word("bar"), word("baz"), cmd("up", 2)}
	out := transformer.Apply(tokens)
	if out[1].Value != "BAR" || out[2].Value != "BAZ" {
		t.Errorf("unexpected values: %+v", out)
	}
	if out[0].Value != "foo" {
		t.Errorf("first word should be unchanged, got %q", out[0].Value)
	}
}

func TestApply_Hex(t *testing.T) {
	tokens := []model.Token{word("1a"), cmd("hex", 0)}
	out := transformer.Apply(tokens)
	if out[0].Value != "26" {
		t.Errorf("expected 26, got %q", out[0].Value)
	}
}

func TestApply_Bin(t *testing.T) {
	tokens := []model.Token{word("101"), cmd("bin", 0)}
	out := transformer.Apply(tokens)
	if out[0].Value != "5" {
		t.Errorf("expected 5, got %q", out[0].Value)
	}
}

func TestApply_CommandRemoved(t *testing.T) {
	tokens := []model.Token{word("hi"), cmd("up", 0)}
	out := transformer.Apply(tokens)
	if len(out) != 1 {
		t.Errorf("command token should be removed, got %d tokens", len(out))
	}
}

func TestApply_CommandAtStart(t *testing.T) {
	tokens := []model.Token{cmd("up", 0), word("hello")}
	out := transformer.Apply(tokens)
	if len(out) != 1 || out[0].Value != "hello" {
		t.Errorf("unexpected output: %+v", out)
	}
}

func TestApply_InvalidHex(t *testing.T) {
	tokens := []model.Token{word("xyz"), cmd("hex", 0)}
	out := transformer.Apply(tokens)
	if out[0].Value != "xyz" {
		t.Errorf("invalid hex should leave word unchanged, got %q", out[0].Value)
	}
}
