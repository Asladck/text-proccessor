package model

type TokenType int

const (
	TokenWord TokenType = iota
	TokenCommand
	TokenPunct
)

type Token struct {
	Type  TokenType
	Value string

	Cmd   string
	Count int
}
