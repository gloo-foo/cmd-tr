// Package alias provides short names for tr command flags.
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-tr"
)

// Option is one setting of [Tr].
type Option = command.Option

// Tr edits characters: from is the first set, and to is the second set.
func Tr(from, to Set, options ...Option) gloo.Command[[]byte, []byte] {
	return command.Tr(from, to, options...)
}

// Set is a list of characters.
type Set = command.TrSet

// -d flag: delete characters
const Delete = command.TrDelete

// default: translate
const NoDelete = command.TrNoDelete

// -s flag: squeeze repeats
const Squeeze = command.TrSqueeze

// default: don't squeeze
const NoSqueeze = command.TrNoSqueeze

// -c flag: complement set
const Complement = command.TrComplement

// default: use set as-is
const NoComplement = command.TrNoComplement
