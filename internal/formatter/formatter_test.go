package formatter_test

import (
	"testing"

	"text-processor/internal/formatter"
	"text-processor/internal/model"
)

func word(v string) model.Token  { return model.Token{Type: model.TokenWord, Value: v} }
func punct(v string) model.Token { return model.Token{Type: model.TokenPunct, Value: v} }

func TestFormat_BasicWords(t *testing.T) {
	tokens := []model.Token{word("Hello"), word("world")}
	got := formatter.Format(tokens)
	if got != "Hello world" {
		t.Errorf("expected 'Hello world', got %q", got)
	}
}

func TestFormat_PunctAttaches(t *testing.T) {
	tokens := []model.Token{word("Hello"), punct(","), word("world"), punct(".")}
	got := formatter.Format(tokens)
	if got != "Hello, world." {
		t.Errorf("expected 'Hello, world.', got %q", got)
	}
}

func TestFormat_PunctSequence(t *testing.T) {
	// "..." should have no spaces between dots
	tokens := []model.Token{word("Wait"), punct("."), punct("."), punct(".")}
	got := formatter.Format(tokens)
	if got != "Wait..." {
		t.Errorf("expected 'Wait...', got %q", got)
	}
}

func TestFormat_ArticleA_BeforeVowel(t *testing.T) {
	tokens := []model.Token{word("I"), word("ate"), word("a"), word("apple")}
	got := formatter.Format(tokens)
	if got != "I ate an apple" {
		t.Errorf("expected 'I ate an apple', got %q", got)
	}
}

func TestFormat_ArticleA_BeforeH(t *testing.T) {
	tokens := []model.Token{word("a"), word("hero")}
	got := formatter.Format(tokens)
	if got != "a hero" {
		t.Errorf("expected 'a hero', got %q", got)
	}
}

func TestFormat_ArticleA_BeforeConsonant(t *testing.T) {
	tokens := []model.Token{word("a"), word("dog")}
	got := formatter.Format(tokens)
	if got != "a dog" {
		t.Errorf("expected 'a dog', got %q", got)
	}
}

func TestFormat_ArticleA_Uppercase(t *testing.T) {
	tokens := []model.Token{word("A"), word("apple")}
	got := formatter.Format(tokens)
	if got != "An apple" {
		t.Errorf("expected 'An apple', got %q", got)
	}
}

func TestFormat_SpaceAfterPunct(t *testing.T) {
	tokens := []model.Token{word("Hi"), punct("!"), word("There")}
	got := formatter.Format(tokens)
	if got != "Hi! There" {
		t.Errorf("expected 'Hi! There', got %q", got)
	}
}
