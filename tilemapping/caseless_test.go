package tilemapping

import (
	"strings"
	"testing"

	"github.com/matryer/is"
)

// A distribution of digits and operators, like OMGNums': no letter has a
// lowercase, and two letters are only played on the board, from the ±
// tile.
const numbersDist = `?,4,0,0,
0,5,1,0,
1,6,1,0,
2,6,1,0,
5,4,2,0,
[13],1,6,0,
+,4,2,0,
−,4,2,0,
=,11,1,0,
±,5,1,0,
⊕,0,1,0,±
⊖,0,1,0,±
`

const casedDist = `?,2,0,0
A,9,1,1
B,2,3,0
`

func numbers(t *testing.T) *LetterDistribution {
	ld, err := ScanLetterDistribution(strings.NewReader(numbersDist))
	if err != nil {
		t.Fatal(err)
	}
	return ld
}

func TestCaselessBlank(t *testing.T) {
	is := is.New(t)
	tm := numbers(t).TileMapping()
	five, err := tm.Val("5")
	is.NoErr(err)
	thirteen, err := tm.Val("[13]")
	is.NoErr(err)
	is.Equal(tm.Letter(five.Blank()), "?5")
	is.Equal(tm.Letter(thirteen.Blank()), "?[13]")
	v, err := tm.Val("?5")
	is.NoErr(err)
	is.Equal(v, five.Blank())

	// In a play, ? before a letter designates it.
	mls, err := ToMachineLetters("1+?[13]=?5", tm)
	is.NoErr(err)
	is.Equal(MachineWord(mls).UserVisible(tm), "1+?[13]=?5")
	is.Equal(mls[2], thirteen.Blank())
	is.Equal(mls[4], five.Blank())
	// A blank token before nothing it can designate is a blank.
	mls, err = ToMachineLetters("??", tm)
	is.NoErr(err)
	is.Equal(mls, []MachineLetter{0, 0})

	// On a rack it is always a blank.
	mls, err = ToRackLetters("?5?[13]", tm)
	is.NoErr(err)
	is.Equal(mls, []MachineLetter{0, five, 0, thirteen})
	r := RackFromString("?5?", tm)
	is.Equal(r.NumTiles(), uint8(3))
	is.Equal(r.CountOf(0), 2)
}

func TestCasedBlankUnchanged(t *testing.T) {
	is := is.New(t)
	ld, err := ScanLetterDistribution(strings.NewReader(casedDist))
	is.NoErr(err)
	tm := ld.TileMapping()
	mls, err := ToMachineLetters("?Ab", tm)
	is.NoErr(err)
	is.Equal(mls, []MachineLetter{0, 1, 2 | BlankMask})
	is.Equal(tm.Letter(2|BlankMask), "b")
	is.Equal(tm.RackLetter(2), MachineLetter(2))
	is.Equal(tm.RackLetter(2|BlankMask), MachineLetter(0))
}

func TestRackLetters(t *testing.T) {
	is := is.New(t)
	ld := numbers(t)
	tm := ld.TileMapping()
	pm, _ := tm.Val("±")
	plus, _ := tm.Val("⊕")
	minus, _ := tm.Val("⊖")
	one, _ := tm.Val("1")
	is.Equal(tm.RackLetter(plus), pm)
	is.Equal(tm.RackLetter(minus), pm)
	is.Equal(tm.RackLetter(one), one)
	is.Equal(ld.Distribution()[plus], uint8(0))
	is.Equal(ld.Score(plus), 1)

	// A play of 1⊕1 takes the ± off the rack.
	rack, err := ToRackLetters("1±1?", tm)
	is.NoErr(err)
	left, err := tm.Leave(rack, MachineWord{one, plus, one}, true)
	is.NoErr(err)
	is.Equal(left, MachineWord{0})
	// Without the alphabet, the ⊕ isn't on the rack.
	_, err = Leave(rack, MachineWord{one, plus, one}, true)
	is.True(err != nil)
}

func TestRackLetterUnknown(t *testing.T) {
	is := is.New(t)
	_, err := ScanLetterDistribution(strings.NewReader("?,2,0,0,\nA,9,1,1,\nÀ,0,1,1,Á\n"))
	is.True(err != nil)
}
