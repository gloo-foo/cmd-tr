// Package command provides tr, which translates, deletes and squeezes characters.
package command

import (
	"cmp"
	"slices"
	"unicode/utf8"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// ErrOperand is the error of a run whose second set is missing or is not used.
const ErrOperand gloo.Error = "tr: the options and the second set do not fit"

// Tr edits the characters of its input, as GNU tr does.
//
//   - T1: Without an option, each character of from becomes the character at the
//     same place in to. The last character of to serves the places after its end.
//     If from holds a character twice, its last place counts.
//   - T2: TrDelete deletes the characters of from.
//   - T3: TrSqueeze outputs a run of one character once, for the characters of the
//     last set that is not empty. It runs after the translation or the deletion.
//   - T4: TrComplement uses all characters that are not in from, in the order of
//     their numbers.
//   - T5: The input is one run of characters, and the newline of each line is one
//     of them. The output is cut into lines at its newlines.
//   - T6: A set holds characters, ranges such as "a-z", classes such as
//     "[:upper:]", and "[=c=]" for the character c. Each of them is valid in both
//     sets, and GNU tr accepts fewer of them in the second set. The escapes are \a \b \f \n \r
//     \t \v, \\ and an octal number from \0 to \177. A class holds only ASCII
//     characters, in the order of their numbers.
//   - T7: A set that is not valid fails with ErrSet. The form "[c*n]" of GNU tr is
//     not valid here.
//   - T8: TrDelete without TrSqueeze takes no second set, and TrSqueeze alone can
//     do without one. Each other run needs one. Otherwise the run fails with
//     ErrOperand.
//   - T9: A byte that is not valid UTF-8 is one character that no set can hold.
func Tr(from, to TrSet, options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	set1, err1 := from.expand()
	set2, err2 := to.expand()
	if err := cmp.Or(err1, err2, s.check(set2)); err != nil {
		return patterns.Fail[[]byte](err)
	}
	return gloo.Pipe(patterns.StatefulMap(func() func([]byte) ([]byte, error) {
		edits := s.edits(set1, set2)
		return func(line []byte) ([]byte, error) { return editAll(slices.Concat(line, []byte("\n")), edits), nil }
	}), patterns.Lines())
}

// check returns ErrOperand if the options do not fit the second set.
func (s Settings) check(set2 characters) error {
	isMissing := len(set2) == 0
	isDelete, isSqueeze := bool(s.isDelete), bool(s.isSqueeze)
	if isDelete && !isSqueeze && !isMissing || isDelete == isSqueeze && isMissing {
		return ErrOperand
	}
	return nil
}

// edit returns the character that replaces c, and false if c has no replacement.
type edit func(c character) (character, bool)

// edits returns the edits of one run, in their order.
func (s Settings) edits(set1, set2 characters) []edit {
	selected := set1.contains(s.isComplement)
	var edits []edit
	switch {
	case bool(s.isDelete):
		edits = append(edits, func(c character) (character, bool) { return c, !selected(c) })
	case len(set2) > 0:
		edits = append(edits, translate(set1, set2, s.isComplement))
	}
	switch {
	case !bool(s.isSqueeze):
		return edits
	case len(set2) > 0:
		return append(edits, squeeze(set2.contains(TrNoComplement)))
	}
	return append(edits, squeeze(selected))
}

// translate returns the edit that replaces the characters of set1, or of its
// complement, with the characters of set2.
func translate(set1, set2 characters, isComplement trComplementFlag) edit {
	selected := set1.contains(isComplement)
	last := set2[len(set2)-1]
	if isComplement {
		set1 = first(set2, selected)
	}
	table := make(map[character]character, len(set1))
	for i, c := range set1 {
		table[c] = set2[min(i, len(set2)-1)]
	}
	return func(c character) (character, bool) {
		if !selected(c) {
			return c, true
		}
		if to, isListed := table[c]; isListed {
			return to, true
		}
		return last, true
	}
}

// squeeze returns the edit that drops a selected character after the same one.
func squeeze(selected func(character) bool) edit {
	previous := character(utf8.MaxRune + 1)
	return func(c character) (character, bool) {
		isRepeated := c == previous && selected(c)
		previous = c
		return c, !isRepeated
	}
}

// editAll returns text after the edits.
func editAll(text []byte, edits []edit) []byte {
	out := make([]byte, 0, len(text))
	for len(text) > 0 {
		c, size := decode(text)
		text = text[size:]
		if edited, isKept := editOne(c, edits); isKept {
			out = encode(out, edited)
		}
	}
	return out
}

// editOne applies the edits to one character.
func editOne(c character, edits []edit) (character, bool) {
	for _, change := range edits {
		next, isKept := change(c)
		if !isKept {
			return c, false
		}
		c = next
	}
	return c, true
}

// decode returns the first character of text and its size. A byte b that is not
// valid UTF-8 is the character -1-b.
func decode(text []byte) (character, int) {
	c, size := utf8.DecodeRune(text)
	if c == utf8.RuneError && size == 1 {
		return -1 - character(text[0]), 1
	}
	return character(c), size
}

// encode appends the character c, as decode returned it.
func encode(out []byte, c character) []byte {
	if c < 0 {
		return append(out, byte(-1-c))
	}
	return utf8.AppendRune(out, rune(c))
}
