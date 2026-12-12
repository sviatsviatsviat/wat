// Package a has an overview far over the limit, which the rule leaves to the
// package overview rule:
// w1 w2 w3 w4 w5 w6 w7 w8
// w9 w10 w11 w12 w13 w14 w15 w16
// w17 w18 w19 w20 w21 w22 w23 w24
// w25 w26 w27 w28 w29 w30 w31 w32
// w33 w34 w35 w36 w37 w38 w39 w40
package a

// Short is a declaration with a short comment.
func Short() {}

// w1 w2 w3 w4 w5 w6 w7 w8
// w9 w10 w11 w12 w13 w14 w15
//
// w16 w17 w18 w19 w20 w21 w22 w23
// w24 w25 w26 w27 w28 w29 w30
func Exactly() {}

// w1 w2 w3 w4 w5 w6 w7 w8 // want `comment has 31 words of prose`
// w9 w10 w11 w12 w13 w14 w15 w16
// w17 w18 w19 w20 w21 w22 w23 w24
func OneOver() {}

// w1 w2 w3 w4 w5 w6 w7 w8 // want `comment has 57 words of prose`
// w9 w10 w11 w12 w13 w14 w15 w16
// w17 w18 w19 w20 w21 w22 w23 w24
// w25
//
// w26 w27 w28 w29 w30 w31 w32 w33
// w34 w35 w36 w37 w38 w39 w40 w41
// w42 w43 w44 w45 w46 w47 w48 w49
// w50
func Paragraphs() {}

// Code has a short sentence and a long code block, which is not prose:
//
//	w1 w2 w3 w4 w5 w6 w7 w8
//	w9 w10 w11 w12 w13 w14 w15 w16
//	w17 w18 w19 w20 w21 w22 w23 w24
//	w25 w26 w27 w28 w29 w30 w31 w32
//	w33 w34 w35 w36 w37 w38 w39 w40
//	w41 w42 w43 w44 w45 w46 w47 w48
//	w49 w50
func Code() {}

// List has bullets that are not words, so it is 29 words of prose:
//
//   - w1 w2 w3 w4 w5
//   - w6 w7 w8 w9 w10
//   - w11 w12 w13 w14 w15
func List() {}

// List has bullets that are not words, but its items are 40 words // want `comment has 60 words of prose`
//
//   - w1 w2 w3 w4 w5 w6 w7 w8 w9 w10
//   - w11 w12 w13 w14 w15 w16 w17 w18 w19 w20
//   - w21 w22 w23 w24 w25 w26 w27 w28 w29 w30
//   - w31 w32 w33 w34 w35 w36 w37 w38 w39 w40
func ListOver() {}

//go:noinline
//nolint:unused // w1 w2 w3 w4 w5 w6 w7 w8 w9 w10 w11 w12 w13 w14 w15 w16 w17 w18 w19 w20 w21 w22 w23 w24 w25 w26 w27 w28 w29 w30 w31 w32 w33 w34 w35 w36 w37 w38 w39 w40
func Directives() {}

func body() {
	// A short body comment.
	_ = 1

	// w1 w2 w3 w4 w5 w6 w7 w8 // want `comment has 47 words of prose`
	// w9 w10 w11 w12 w13 w14 w15 w16
	// w17 w18 w19 w20 w21 w22 w23 w24
	// w25 w26 w27 w28 w29 w30 w31 w32
	// w33 w34 w35 w36 w37 w38 w39 w40
	_ = 0

	// w1 w2 w3 w4 w5 w6 w7 w8
	// w9 w10 w11 w12 w13 w14 w15 w16
	// w17 w18 w19 w20

	// w21 w22 w23 w24 w25 w26 w27 w28
	// w29 w30 w31 w32 w33 w34 w35 w36
	// w37 w38 w39 w40
	_ = 2
}

// nolint // w1 w2 w3 w4 w5 w6 w7 w8 w9 w10 w11 w12 w13 w14 w15 w16 w17 w18 w19 w20 w21 w22 w23 w24 w25 w26 w27 w28 w29 w30 w31 w32 w33 w34 w35 w36 w37 w38 w39 w40
func Suppressed() {}
