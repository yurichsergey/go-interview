package exercise

import "testing"

func TestByteCountsEmpty(t *testing.T) {
	var want [256]int
	if got := ByteCounts(""); got != want {
		t.Errorf("ByteCounts(\"\") has non-zero counts, want all zero")
	}
}

func TestByteCountsASCII(t *testing.T) {
	var want [256]int
	want['a'] = 2
	want['b'] = 1
	if got := ByteCounts("aab"); got != want {
		t.Errorf("ByteCounts(\"aab\") = a:%d b:%d, want a:2 b:1 and nothing else",
			got['a'], got['b'])
	}
}

func TestByteCountsCountsBytesNotRunes(t *testing.T) {
	// "é" is two bytes in UTF-8: 0xC3 and 0xA9.
	var want [256]int
	want[0xC3] = 1
	want[0xA9] = 1
	if got := ByteCounts("é"); got != want {
		t.Errorf("ByteCounts(\"é\") = %v..., want bytes 0xC3 and 0xA9 once each", got[0xC3:0xC4])
	}
}
