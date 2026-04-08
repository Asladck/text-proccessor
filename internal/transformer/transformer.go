package transformer

import (
	"strconv"
	"strings"
	"unicode"

	"text-processor/internal/model"
)

const removedTokenType model.TokenType = -1

func Apply(tokens []model.Token) []model.Token {
	if len(tokens) == 0 {
		return nil
	}

	result := make([]model.Token, len(tokens))
	copy(result, tokens)

	for i := 0; i < len(result); i++ {
		if result[i].Type != model.TokenCommand {
			continue
		}

		cmd := result[i]
		switch cmd.Cmd {
		case "up", "low", "cap":
			applyCase(result, i, cmd.Cmd, effectiveCount(cmd))
		case "hex":
			applyNumericConv(result, i, 16)
		case "bin":
			applyNumericConv(result, i, 2)
		default:
		}

		result[i].Type = removedTokenType
	}

	return filterRemoved(result)
}

func effectiveCount(cmd model.Token) int {
	if cmd.Count <= 0 {
		return 1
	}
	return cmd.Count
}

func applyCase(tokens []model.Token, cmdIdx int, caseType string, n int) {
	if n <= 0 || cmdIdx <= 0 {
		return
	}

	affected := 0
	for i := cmdIdx - 1; i >= 0 && affected < n; i-- {
		if tokens[i].Type != model.TokenWord {
			continue
		}
		tokens[i].Value = transformCase(tokens[i].Value, caseType)
		affected++
	}
}

func transformCase(word, caseType string) string {
	switch caseType {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		return capitalizeWord(word)
	default:
		return word
	}
}

func capitalizeWord(word string) string {
	if word == "" {
		return word
	}
	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}

func applyNumericConv(tokens []model.Token, cmdIdx int, base int) {
	if cmdIdx <= 0 {
		return
	}

	for i := cmdIdx - 1; i >= 0; i-- {
		if tokens[i].Type != model.TokenWord {
			continue
		}
		if converted, ok := convertBase(tokens[i].Value, base); ok {
			tokens[i].Value = converted
		}
		return
	}
}

func convertBase(s string, base int) (string, bool) {
	if s == "" {
		return "", false
	}
	n, err := strconv.ParseInt(s, base, 64)
	if err != nil {
		return "", false
	}
	return strconv.FormatInt(n, 10), true
}

func filterRemoved(tokens []model.Token) []model.Token {
	out := make([]model.Token, 0, len(tokens))
	for _, t := range tokens {
		if t.Type != removedTokenType {
			out = append(out, t)
		}
	}
	return out
}
