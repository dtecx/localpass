package autotype

import (
	"slices"
	"testing"
	"unsafe"
)

func TestInputs(t *testing.T) {
	press := func(char uint16) input { return input{kind: 1, char: char, flags: 4} }
	release := func(char uint16) input { return input{kind: 1, char: char, flags: 4 | 2} }
	want := []input{
		press('a'), release('a'),
		press('ż'), release('ż'),
		{kind: 1, key: 9}, {kind: 1, key: 9, flags: 2}, // Tab is a key and not a character
		press(0xD83D), release(0xD83D), // an emoji takes two units of UTF-16
		press(0xDE00), release(0xDE00),
	}

	if got := inputs("aż\t😀"); !slices.Equal(got, want) {
		t.Errorf("inputs = %+v\n  want %+v", got, want)
	}
}

func TestInputHasTheSizeThatWindowsExpects(t *testing.T) {
	if size := unsafe.Sizeof(input{}); size != 40 {
		t.Errorf("size = %d, and SendInput accepts only 40", size)
	}
}
