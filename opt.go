package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Tr]. The options are [TrDelete], [TrSqueeze] and
// [TrComplement].
type Option = gloo.Option[Settings]

// TrSet is a list of characters. See [Tr] for its form.
type TrSet string

type trDeleteFlag bool

const (
	// TrDelete deletes characters (-d).
	TrDelete trDeleteFlag = true
	// TrNoDelete is the default: delete no characters.
	TrNoDelete trDeleteFlag = false
)

type trSqueezeFlag bool

const (
	// TrSqueeze outputs a run of one character as that character once (-s).
	TrSqueeze trSqueezeFlag = true
	// TrNoSqueeze is the default: output each character of a run.
	TrNoSqueeze trSqueezeFlag = false
)

type trComplementFlag bool

const (
	// TrComplement uses the characters that are not in the first set (-c).
	TrComplement trComplementFlag = true
	// TrNoComplement is the default: use the characters of the first set.
	TrNoComplement trComplementFlag = false
)

// Settings is what the options of one [Tr] call select.
type Settings struct {
	isDelete     trDeleteFlag
	isSqueeze    trSqueezeFlag
	isComplement trComplementFlag
}

// Configure selects whether characters are deleted.
func (v trDeleteFlag) Configure(s Settings) Settings { s.isDelete = v; return s }

// Configure selects whether runs are squeezed.
func (v trSqueezeFlag) Configure(s Settings) Settings { s.isSqueeze = v; return s }

// Configure selects the first set or its complement.
func (v trComplementFlag) Configure(s Settings) Settings { s.isComplement = v; return s }
