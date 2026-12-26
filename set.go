package command

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	gloo "github.com/gloo-foo/framework"
)

// ErrSet is the error of a run whose set is not valid.
const ErrSet gloo.Error = "tr: invalid set"

// character is a character of the input. See decode for a byte that is not valid
// UTF-8.
type character rune

// characters is the expanded form of a set.
type characters []character

// contains returns the function that reports whether a character is in v, or is
// not in v with a complement.
func (v characters) contains(isComplement trComplementFlag) func(character) bool {
	members := make(map[character]struct{}, len(v))
	for _, c := range v {
		members[c] = struct{}{}
	}
	return func(c character) bool {
		_, isMember := members[c]
		return isMember != bool(isComplement)
	}
}

// first returns the first selected characters, one for each character of to.
func first(to characters, selected func(character) bool) characters {
	found := make(characters, 0, len(to))
	for c := character(0); len(found) < len(to); c++ {
		if selected(c) {
			found = append(found, c)
		}
	}
	return found
}

// token is one character of a set. An escaped character has no other meaning.
type token struct {
	char      character
	isEscaped bool
}

// is reports whether t is the character c with its special meaning.
func (t token) is(c character) bool { return t.char == c && !t.isEscaped }

// expand returns the characters of the set, or ErrSet.
func (v TrSet) expand() (characters, error) {
	tokens, isValid := v.tokens()
	expanded := make(characters, 0, len(tokens))
	for isValid && len(tokens) > 0 {
		var item characters
		var size int
		item, size, isValid = next(tokens)
		expanded, tokens = append(expanded, item...), tokens[size:]
	}
	if !isValid {
		return nil, ErrSet.With(nil, "set", string(v))
	}
	return expanded, nil
}

// tokens resolves the escapes of the set. It reports false for a set that is not
// valid UTF-8, and for a number above \177.
func (v TrSet) tokens() ([]token, bool) {
	tokens := make([]token, 0, len(v))
	for text := string(v); text != ""; {
		c, size := decode([]byte(text))
		isEscaped := c == '\\' && len(text) > 1
		if isEscaped {
			c, size = unescape(TrSet(text))
		}
		tokens = append(tokens, token{char: c, isEscaped: isEscaped})
		text = text[size:]
	}
	return tokens, !hasInvalid(tokens)
}

// hasInvalid reports whether the set held a byte that is not valid UTF-8, or a
// number above \177. Both give a negative character.
func hasInvalid(tokens []token) bool {
	for _, t := range tokens {
		if t.char < 0 {
			return true
		}
	}
	return false
}

// unescape returns the character of the escape at the start of text, and its
// size. The character of a number above \177 is negative. A number has at most 3
// digits, and is not above \377.
func unescape(text TrSet) (character, int) {
	size, number := 1, character(0)
	for size < min(len(text), 4) && '0' <= text[size] && text[size] <= '7' && number < 0o40 {
		number = number*8 + character(text[size]-'0')
		size++
	}
	switch {
	case number > unicode.MaxASCII:
		return -1, size
	case size > 1:
		return number, size
	}
	c, width := utf8.DecodeRuneInString(string(text[1:]))
	if i := strings.IndexRune("abfnrtv", c); i >= 0 {
		return character("\a\b\f\n\r\t\v"[i]), 1 + width
	}
	return character(c), 1 + width
}

// next returns the characters of the first item of tokens, and its size. It
// reports false for an item that is not valid.
func next(tokens []token) (characters, int, bool) {
	if item, size := bracket(tokens); size > 0 {
		return item, size, len(item) > 0
	}
	if len(tokens) > 2 && tokens[1].is('-') {
		return span(tokens[0].char, tokens[2].char), 3, tokens[0].char <= tokens[2].char
	}
	return characters{tokens[0].char}, 1, true
}

// span returns the characters from low through high.
func span(low, high character) characters {
	var all characters
	for c := low; c <= high; c++ {
		all = append(all, c)
	}
	return all
}

// bracket returns the characters of "[:name:]" or "[=c=]", and the size of the
// item. The size is 0 if tokens starts with another item. No characters are
// returned for an unknown name, for a wrong "[=c=]" and for "[c*n]".
func bracket(tokens []token) (characters, int) {
	if len(tokens) < 4 || !tokens[0].is('[') {
		return nil, 0
	}
	kind := tokens[1]
	if !kind.is(':') && !kind.is('=') {
		return nil, repeatSize(tokens)
	}
	size := closing(tokens[2:], kind)
	if size < 0 {
		return nil, 0
	}
	return members(kind, tokens[2:2+size]), size + 4
}

// closing returns the number of tokens before the kind and the "]" that end a
// class, or -1.
func closing(tokens []token, kind token) int {
	for i := range len(tokens) - 1 {
		if tokens[i] == kind && tokens[i+1].is(']') {
			return i
		}
	}
	return -1
}

// repeatSize returns the size of "[c*n]" or "[c*]", or 0 for another item.
func repeatSize(tokens []token) int {
	if !tokens[2].is('*') {
		return 0
	}
	return slices.IndexFunc(tokens, func(t token) bool { return t.is(']') }) + 1
}

// members returns the characters of a class, or the character of "[=c=]".
func members(kind token, body []token) characters {
	name := make([]rune, len(body))
	for i, t := range body {
		name[i] = rune(t.char)
	}
	if kind.is(':') {
		return class(TrSet(name))
	}
	if len(body) != 1 {
		return nil
	}
	return characters{body[0].char}
}

// class returns the characters of the class, or nothing for an unknown name.
func class(name TrSet) characters {
	ranges := map[TrSet][]rune{
		"alnum":  []rune("09AZaz"),
		"alpha":  []rune("AZaz"),
		"blank":  []rune("\t\t  "),
		"cntrl":  []rune("\x00\x1f\x7f\x7f"),
		"digit":  []rune("09"),
		"graph":  []rune("!~"),
		"lower":  []rune("az"),
		"print":  []rune(" ~"),
		"punct":  []rune("!/:@[`{~"),
		"space":  []rune("\t\r  "),
		"upper":  []rune("AZ"),
		"xdigit": []rune("09AFaf"),
	}[name]
	var all characters
	for i := 0; i < len(ranges); i += 2 {
		all = append(all, span(character(ranges[i]), character(ranges[i+1]))...)
	}
	return all
}
