# text-processor

A CLI tool that reads a text file, applies transformation commands, fixes punctuation spacing, and corrects `a`/`an` articles.

## Usage

```
go run . input.txt output.txt
```

## Project Structure

```
text-processor/
├── main.go                         ← entry point (go run .)
├── go.mod
├── cmd/app/                       ← architecture reference (mirrors main.go)
├── internal/
│   ├── model/token.go              ← shared data structures
│   ├── parser/parser.go            ← tokenizer
│   ├── transformer/transformer.go  ← command execution
│   ├── formatter/formatter.go      ← spacing + article fixes
│   └── service/service.go          ← pipeline orchestration
└── pkg/utils/utils.go              ← shared helpers
```

## Commands


`(hex)`        | Convert preceding word from hex → decimal  
`(bin)`        | Convert preceding word from binary → decimal 
`(up)`         | UPPERCASE preceding word               
`(low)`        | lowercase preceding word               
`(cap)`        | Capitalize preceding word              
`(up, N)`      | UPPERCASE last N words                 
`(low, N)`     | lowercase last N words                 
`(cap, N)`     | Capitalize last N words                

## Example

**input.txt**
```
this is a apple and a house.
ff (hex) 1010 (bin)

hello (up) WORLD (low) GOLANG (cap)

one two three four five (up, 3)
SIX SEVEN EIGHT NINE TEN LOL (low, 5)
alpha beta gamma delta epsilon (cap, 5)

this , is . weird ! spacing ? test ; case :

wait ... what !? really ?

he said ' hello world         ' and then left .

this is a orange and a banana
this is a honest man and a university

mix of commands ff (hex) and 111 (bin) in one line

edge (up, 10)
(cap)
(bin)
(hex)

multiple (up) (low) (cap) commands

xyz (hex)
```

**output.txt**
```
this is an apple and a house. 255 10 HELLO world Golang one two THREE FOUR FIVE SIX seven eight nine ten lol Alpha Beta Gamma Delta Epsilon this, is. weird! spacing? test; case: wait... what!? really? he said 'hello world' and then left. this is an orange and a banana this is an honest man and a university MIX OF COMMANDS 255 AND 7 IN ONE LINE Edge Multiple commands xyz
```

## Running Tests

```
go test ./...
```
