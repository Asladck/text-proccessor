package parser

import (
	"strconv"
	"strings"
	"unicode"

	"text-processor/internal/model"
)

func Parse(text string) []model.Token {
	tokens := make([]model.Token, 0, len(text)/2)

	i := 0
	for i < len(text) {
		r := rune(text[i])

		if unicode.IsSpace(r) {
			i++
			continue
		}

		if text[i] == '(' {
			if cmdToken, next, ok := readCommandToken(text, i); ok {
				tokens = append(tokens, cmdToken)
				i = next
				continue
			}
		}

		j := i
		for j < len(text) && !unicode.IsSpace(rune(text[j])) {
			j++
		}

		field := text[i:j]
		tokens = append(tokens, tokenizeField(field)...)
		i = j
	}

	return tokens
}

func readCommandToken(text string, start int) (model.Token, int, bool) {
	if start >= len(text) || text[start] != '(' {
		return model.Token{}, start, false
	}

	depth := 0
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				raw := text[start : i+1]
				return parseCommand(raw), i + 1, true
			}
		}
	}

	return model.Token{}, start, false
}

func tokenizeField(field string) []model.Token {
	if field == "" {
		return nil
	}

	if isCommand(field) {
		return []model.Token{parseCommand(field)}
	}

	tokens := make([]model.Token, 0, len(field))

	i := 0
	for i < len(field) && isPunctByte(field[i]) {
		tokens = append(tokens, model.Token{Type: model.TokenPunct, Value: string(field[i])})
		i++
	}

	j := i
	for j < len(field) {
		if isPunctByte(field[j]) {
			if j > i {
				tokens = append(tokens, model.Token{Type: model.TokenWord, Value: field[i:j]})
			}
			for j < len(field) && isPunctByte(field[j]) {
				tokens = append(tokens, model.Token{Type: model.TokenPunct, Value: string(field[j])})
				j++
			}
			i = j
			continue
		}
		j++
	}

	if i < len(field) {
		tokens = append(tokens, model.Token{Type: model.TokenWord, Value: field[i:]})
	}

	if len(tokens) == 0 {
		return []model.Token{{Type: model.TokenWord, Value: field}}
	}
	return tokens
}

func isPunctByte(b byte) bool {
	return b == '.' || b == ',' || b == '!' || b == '?' || b == ':' || b == ';' || b == '\''
}

func isCommand(s string) bool {
	return len(s) >= 3 && s[0] == '(' && s[len(s)-1] == ')'
}

func parseCommand(s string) model.Token {
	if len(s) < 2 || s[0] != '(' || s[len(s)-1] != ')' {
		return model.Token{
			Type:  model.TokenWord,
			Value: s,
		}
	}

	inner := strings.TrimSpace(s[1 : len(s)-1])
	parts := strings.SplitN(inner, ",", 2)

	cmd := ""
	if len(parts) > 0 {
		cmd = strings.ToLower(strings.TrimSpace(parts[0]))
	}

	count := 0
	if len(parts) == 2 {
		if n, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil && n > 0 {
			count = n
		}
	}

	return model.Token{
		Type:  model.TokenCommand,
		Value: s,
		Cmd:   cmd,
		Count: count,
	}
}
