package command_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-tr"
)

func TestTr(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		from    command.TrSet
		to      command.TrSet
		input   run.Input
		want    string
		options []command.Option
	}{
		{name: "T1 the same place", from: "lo", to: "01", input: "hello World 12\n\n\taab-z\n", want: "he001 W1r0d 12\n\n\taab-z\n"},
		{name: "T1 the last character serves the rest", from: "helo", to: "xy", input: "hello World 12\n\n\taab-z\n", want: "xyyyy Wyryd 12\n\n\taab-z\n"},
		{name: "T1 a longer second set", from: "l", to: "xyz", input: "hello World 12\n\n\taab-z\n", want: "hexxo Worxd 12\n\n\taab-z\n"},
		{name: "T1 a character twice", from: "ll", to: "xy", input: "hello World 12\n\n\taab-z\n", want: "heyyo Woryd 12\n\n\taab-z\n"},
		{name: "T2 delete", from: "lo", options: []command.Option{command.TrDelete}, input: "hello World 12\n\n\taab-z\n", want: "he Wrd 12\n\n\taab-z\n"},
		{name: "T2 delete nothing", from: "", options: []command.Option{command.TrDelete}, input: "hello World 12\n\n\taab-z\n", want: "hello World 12\n\n\taab-z\n"},
		{name: "T3 squeeze", from: "la", options: []command.Option{command.TrSqueeze}, input: "hello World 12\n\n\taab-z\n", want: "helo World 12\n\n\tab-z\n"},
		{name: "T3 squeeze keeps other runs", from: "a", options: []command.Option{command.TrSqueeze}, input: "hello World 12\n\n\taab-z\n", want: "hello World 12\n\n\tab-z\n"},
		{name: "T3 squeeze after the translation", from: "el", to: "ll", options: []command.Option{command.TrSqueeze}, input: "hello World 12\n\n\taab-z\n", want: "hlo World 12\n\n\taab-z\n"},
		{name: "T3 squeeze only the second set", from: "h", to: "a", options: []command.Option{command.TrSqueeze}, input: "hello World 12\n\n\taab-z\n", want: "aello World 12\n\n\tab-z\n"},
		{name: "T3 squeeze after the deletion", from: "e", to: "l", options: []command.Option{command.TrDelete, command.TrSqueeze}, input: "aelel\n", want: "al\n"},
		{name: "T4 delete the complement", from: "a-z\\n", options: []command.Option{command.TrComplement, command.TrDelete}, input: "hello World 12\n\n\taab-z\n", want: "helloorld\n\naabz\n"},
		{name: "T4 translate the complement", from: "a-z\\n", to: "_", options: []command.Option{command.TrComplement}, input: "hello World 12\n\n\taab-z\n", want: "hello__orld___\n\n_aab_z\n"},
		{name: "T4 the order of the complement", from: "\\003-\\177", to: "XYZ", options: []command.Option{command.TrComplement}, input: "\x00\x01\x02a\n", want: "XYZa\n"},
		{name: "T4 the last character serves the complement", from: "a-z", to: "XY", options: []command.Option{command.TrComplement}, input: "hello World 12\n\n\taab-z\n", want: "helloYYorldYYYYYYaabYzY\n"},
		{name: "T4 squeeze the complement", from: "a-z", options: []command.Option{command.TrComplement, command.TrSqueeze}, input: "aa  11\n\n\n", want: "aa 1\n"},
		{name: "T4 squeeze the translated complement", from: "a-z", to: "\\n", options: []command.Option{command.TrComplement, command.TrSqueeze}, input: "hello World 12\n\n\taab-z\n", want: "hello\norld\naab\nz\n"},
		{name: "T4 the squeezed set has no complement", from: "a-z", to: "b", options: []command.Option{command.TrComplement, command.TrDelete, command.TrSqueeze}, input: "aa-bb-b\n", want: "aab\n"},
		{name: "T5 newlines become spaces", from: "\\n", to: " ", input: "hello World 12\n\n\taab-z\n", want: "hello World 12  \taab-z \n"},
		{name: "T5 delete newlines", from: "\\n", options: []command.Option{command.TrDelete}, input: "hello World 12\n\n\taab-z\n", want: "hello World 12\taab-z\n"},
		{name: "T5 squeeze newlines", from: "\\n", options: []command.Option{command.TrSqueeze}, input: "a\n\n\nb\n", want: "a\nb\n"},
		{name: "T5 a new newline", from: " ", to: "\\n", input: "hello World 12\n\n\taab-z\n", want: "hello\nWorld\n12\n\n\taab-z\n"},
		{name: "T6 a range", from: "a-y", to: "b-z", input: "hello World 12\n\n\taab-z\n", want: "ifmmp Wpsme 12\n\n\tbbc-z\n"},
		{name: "T6 a dash at the end", from: "a-", to: "xy", input: "hello World 12\n\n\taab-z\n", want: "hello World 12\n\n\txxbyz\n"},
		{name: "T6 a dash at the start", from: "-a", to: "xy", input: "hello World 12\n\n\taab-z\n", want: "hello World 12\n\n\tyybxz\n"},
		{name: "T6 a range of one", from: "a-a", to: "x", input: "hello World 12\n\n\taab-z\n", want: "hello World 12\n\n\txxb-z\n"},
		{name: "T6 a range and a dash", from: "a-c-e", to: "x", input: "abcde-\n", want: "xxxdxx\n"},
		{name: "T6 an escaped dash", from: "a\\-z", to: "xyw", input: "hello World 12\n\n\taab-z\n", want: "hello World 12\n\n\txxbyw\n"},
		{name: "T6 a range of escapes", from: "\\000-\\037", to: ".", input: "hello World 12\n\n\taab-z\n", want: "hello World 12...aab-z.\n"},
		{name: "T6 escapes", from: "\\a\\b\\f\\n\\r\\t\\v\\\\", to: "1-8", input: "\x07\x08\x0c\n\r\t\x0b\\\n", want: "123456784\n"},
		{name: "T6 other escapes", from: "\\h\\[", to: "xy", input: "h[\n", want: "xy\n"},
		{name: "T6 a backslash at the end", from: "a\\", to: "xy", input: "a\\\n", want: "xy\n"},
		{name: "T6 octal numbers", from: "\\141\\60\\0600", to: "wxyz", input: "a00\x00\n", want: "wzz\x00\n"},
		{name: "T6 a digit after an octal number", from: "\\18", to: "xy", input: "\x0118\n", want: "x1y\n"},
		{name: "T6 a digit after three octal digits", from: "\\0123", to: "xy", input: "3\n", want: "yx\n"},
		{name: "T6 an octal number that stops", from: "\\400", to: "xy", input: " 0\n", want: "xy\n"},
		{name: "T6 to upper case", from: "[:lower:]", to: "[:upper:]", input: "hello World 12\n\n\taab-z\n", want: "HELLO WORLD 12\n\n\tAAB-Z\n"},
		{name: "T6 to lower case", from: "[:upper:]", to: "[:lower:]", input: "hello World 12\n\n\taab-z\n", want: "hello world 12\n\n\taab-z\n"},
		{name: "T6 an equal character", from: "[=l=]x", to: "yz", input: "hello World 12\n\n\taab-z\n", want: "heyyo Woryd 12\n\n\taab-z\n"},
		{name: "T6 an equal sign", from: "[===]", to: "y", input: "a=b\n", want: "ayb\n"},
		{name: "T6 brackets", from: "[a-z]", to: "{b-y}!", input: "[az]\n", want: "{b!!\n"},
		{name: "T6 an open class", from: "[:a", to: "123", input: "[:a\n", want: "123\n"},
		{name: "T6 a long open class", from: "[:ab", to: "123", input: "[:a\n", want: "123\n"},
		{name: "T6 a star", from: "[*", to: "12", input: "[*]\n", want: "12]\n"},
		{name: "T6 an escaped bracket", from: "\\[:a:]", to: "1234", input: "[:a]\n", want: "1434\n"},
		{name: "T6 a star at the end", from: "[a*1", to: "1234", input: "[a*1]\n", want: "1234]\n"},
		{name: "T6 two bytes of UTF-8", from: "é-ë", to: "e", input: "\xc3\xa9\xc3\xaa\xc3\xabz\n", want: "eeez\n"},
		{name: "T6 the class alnum", from: "[:alnum:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\n0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz\n"},
		{name: "T6 the class alpha", from: "[:alpha:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\nABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz\n"},
		{name: "T6 the class blank", from: "[:blank:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\t\n \n"},
		{name: "T6 the class cntrl", from: "[:cntrl:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f\x7f\n"},
		{name: "T6 the class digit", from: "[:digit:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\n0123456789\n"},
		{name: "T6 the class graph", from: "[:graph:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\n!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\n"},
		{name: "T6 the class lower", from: "[:lower:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\nabcdefghijklmnopqrstuvwxyz\n"},
		{name: "T6 the class print", from: "[:print:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\n !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\n"},
		{name: "T6 the class punct", from: "[:punct:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\n!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~\n"},
		{name: "T6 the class space", from: "[:space:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\t\n\x0b\x0c\r \n"},
		{name: "T6 the class upper", from: "[:upper:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\nABCDEFGHIJKLMNOPQRSTUVWXYZ\n"},
		{name: "T6 the class xdigit", from: "[:xdigit:]\\n", options: []command.Option{command.TrDelete, command.TrComplement}, input: "\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b\x0c\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~\x7f\n", want: "\n0123456789ABCDEFabcdef\n"},
		{name: "T7 an unknown class", from: "[:foo:]", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 an empty class name", from: "[::]", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 two equal characters", from: "[=ab=]", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 no equal character", from: "[==]", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 a decreasing range", from: "z-a", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 a wrong repeat", from: "[a*b]", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 a repeat", from: "ab", to: "[x*]", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 a counted repeat", from: "ab", to: "[x*2]", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 a number above \\177", from: "\\200", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 the number \\377", from: "\\377", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 an invalid second set", from: "a", to: "z-a", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T7 invalid UTF-8", from: "\xff", to: "x", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrSet},
		{name: "T8 no second set", from: "a", input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrOperand},
		{name: "T8 a second set for delete", from: "a", to: "b", options: []command.Option{command.TrDelete}, input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrOperand},
		{name: "T8 delete and squeeze without a second set", from: "a", options: []command.Option{command.TrDelete, command.TrSqueeze}, input: "hello World 12\n\n\taab-z\n", wantErr: command.ErrOperand},
		{name: "T8 the default options", from: "a", to: "b", options: []command.Option{command.TrDelete, command.TrSqueeze, command.TrComplement, command.TrNoDelete, command.TrNoSqueeze, command.TrNoComplement}, input: "hello World 12\n\n\taab-z\n", want: "hello World 12\n\n\tbbb-z\n"},
		{name: "T9 keep invalid bytes", from: "a", to: "b", input: "a\xff\xc3\n", want: "b\xff\xc3\n"},
		{name: "T9 delete invalid bytes", from: "a\\n", options: []command.Option{command.TrComplement, command.TrDelete}, input: "a\xff\xc3\n", want: "a\n"},
		{name: "T9 squeeze equal invalid bytes", from: "a", options: []command.Option{command.TrComplement, command.TrSqueeze}, input: "\xff\xff\xfe\n", want: "\xff\xfe\n"},
		{name: "T9 a replacement character is not invalid", from: "a", options: []command.Option{command.TrComplement, command.TrSqueeze}, input: "\xef\xbf\xbd\xef\xbf\xbd\n", want: "\xef\xbf\xbd\n"},
		{name: "no input", from: "a", to: "b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Tr(tt.from, tt.to, tt.options...), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestTrStartsAgainForEachRun(t *testing.T) {
	squeezed := command.Tr("\\n", "", command.TrSqueeze)
	for range 2 {
		if got, err := testable.Test(squeezed, "\n\na\n"); err != nil || got != "\na\n" {
			t.Errorf("got %q, %v", got, err)
		}
	}
}

func FuzzTr(f *testing.F) {
	f.Add("a-z[:digit:]\\n", "a1\n")
	f.Fuzz(func(t *testing.T, set, text string) {
		same := command.Tr(command.TrSet(set), command.TrSet(set))
		if got, err := testable.Test(same, run.Input(text+"\n")); err == nil && got != text+"\n" {
			t.Errorf("the set %q changes %q to %q", set, text, got)
		}
	})
}
