package formatter

import (
	"strings"
	"text-processor/internal/model"
)

func Format(tokens []model.Token) string {
	if len(tokens) == 0 {
		return ""
	}

	tokens = fixArticles(tokens)

	var sb strings.Builder
	sb.Grow(len(tokens) * 6)

	var prevTok *model.Token
	inQuotes := false

	for i := range tokens {
		tok := tokens[i]

		if tok.Type == model.TokenCommand {
			continue
		}

		if prevTok != nil {
			if needsSpaceBetween(*prevTok, tok, inQuotes) {
				sb.WriteByte(' ')
			}
		}

		if isQuote(tok) {
			inQuotes = !inQuotes
		}

		sb.WriteString(tok.Value)

		prevCopy := tok
		prevTok = &prevCopy
	}

	return strings.TrimSpace(sb.String())
}

func needsSpaceBetween(prev, curr model.Token, inQuotesBeforeCurr bool) bool {
	if curr.Type == model.TokenPunct {
		if isQuote(curr) {
			if !inQuotesBeforeCurr {
				return true
			}
			return false
		}
		return false
	}

	if curr.Type == model.TokenWord {
		if prev.Type == model.TokenPunct {
			if isQuote(prev) {
				if inQuotesBeforeCurr {
					return false
				}
				return true
			}
			return true
		}
		if prev.Type == model.TokenWord {
			return true
		}
	}

	return true
}

func isQuote(t model.Token) bool {
	return t.Type == model.TokenPunct && t.Value == "'"
}

func fixArticles(tokens []model.Token) []model.Token {
	result := make([]model.Token, len(tokens))
	copy(result, tokens)

	for i, tok := range result {
		if tok.Type != model.TokenWord {
			continue
		}
		if strings.ToLower(tok.Value) != "a" {
			continue
		}
		next := nextWord(result, i+1)
		if next == "" {
			continue
		}

		if needsAn(next) {
			if tok.Value == "A" {
				result[i].Value = "An"
			} else {
				result[i].Value = "an"
			}
		}
	}

	return result
}

func nextWord(tokens []model.Token, start int) string {
	for i := start; i < len(tokens); i++ {
		if tokens[i].Type == model.TokenWord {
			return tokens[i].Value
		}
	}
	return ""
}

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u'
}

func needsAn(word string) bool {
	word = strings.ToLower(word)

	if strings.HasPrefix(word, "honest") ||
		strings.HasPrefix(word, "hour") ||
		strings.HasPrefix(word, "heir") {
		return true
	}

	if strings.HasPrefix(word, "uni") ||
		strings.HasPrefix(word, "use") {
		return false
	}

	return isVowel(rune(word[0]))
}
