// Package a has an overview far over the limit, which the rule leaves to the package overview rule: w1 w2 w3 w4 w5 w6 w7 w8 w9 w10 w11 w12 w13 w14 w15 w16 w17 w18 w19 w20 w21 w22 w23 w24 w25 w26 w27 w28 w29 w30 w31 w32 w33 w34 w35 w36 w37 w38 w39 w40 w41 w42 w43 w44 w45 w46 w47 w48 w49 w50 w51 w52 w53 w54 w55 w56 w57 w58 w59 w60 w61 w62 w63 w64 w65 w66 w67 w68 w69 w70 w71 w72 w73 w74 w75 w76 w77 w78 w79 w80.
package a

// Short is a declaration with a short comment.
func Short() {}

// w1 w2 w3 w4 w5 w6 w7 w8
// w9 w10 w11 w12 w13 w14 w15 w16
// w17 w18 w19 w20 w21 w22 w23 w24
// w25 w26 w27 w28 w29 w30
//
// w31 w32 w33 w34 w35 w36 w37 w38
// w39 w40 w41 w42 w43 w44 w45 w46
// w47 w48 w49 w50 w51 w52 w53 w54
// w55 w56 w57 w58 w59 w60
func Exactly() {}

// w1 w2 w3 w4 w5 w6 w7 w8 // want `comment has 61 words of prose`
// w9 w10 w11 w12 w13 w14 w15 w16
// w17 w18 w19 w20 w21 w22 w23 w24
// w25 w26 w27 w28 w29 w30 w31 w32
// w33 w34 w35 w36 w37 w38 w39 w40
// w41 w42 w43 w44 w45 w46 w47 w48
// w49 w50 w51 w52 w53 w54
func OneOver() {}

// w1 w2 w3 w4 w5 w6 w7 w8 // want `comment has 107 words of prose`
// w9 w10 w11 w12 w13 w14 w15 w16
// w17 w18 w19 w20 w21 w22 w23 w24
// w25 w26 w27 w28 w29 w30 w31 w32
// w33 w34 w35 w36 w37 w38 w39 w40
// w41 w42 w43 w44 w45 w46 w47 w48
// w49 w50
//
// w51 w52 w53 w54 w55 w56 w57 w58
// w59 w60 w61 w62 w63 w64 w65 w66
// w67 w68 w69 w70 w71 w72 w73 w74
// w75 w76 w77 w78 w79 w80 w81 w82
// w83 w84 w85 w86 w87 w88 w89 w90
// w91 w92 w93 w94 w95 w96 w97 w98
// w99 w100
func Paragraphs() {}

// Code has a short sentence and a long code block, which is not prose:
//
//	w1 w2 w3 w4 w5 w6 w7 w8
//	w9 w10 w11 w12 w13 w14 w15 w16
//	w17 w18 w19 w20 w21 w22 w23 w24
//	w25 w26 w27 w28 w29 w30 w31 w32
//	w33 w34 w35 w36 w37 w38 w39 w40
//	w41 w42 w43 w44 w45 w46 w47 w48
//	w49 w50 w51 w52 w53 w54 w55 w56
//	w57 w58 w59 w60 w61 w62 w63 w64
//	w65 w66 w67 w68 w69 w70 w71 w72
//	w73 w74 w75 w76 w77 w78 w79 w80
//	w81 w82 w83 w84 w85 w86 w87 w88
//	w89 w90
func Code() {}

// List has bullets that are not words, so it is 59 words of prose:
//
//   - w1 w2 w3 w4 w5 w6 w7 w8 w9 w10 w11 w12 w13 w14 w15
//   - w16 w17 w18 w19 w20 w21 w22 w23 w24 w25 w26 w27 w28 w29 w30
//   - w31 w32 w33 w34 w35 w36 w37 w38 w39 w40 w41 w42 w43 w44 w45
func List() {}

// List has bullets that are not words, but its items are 80 words // want `comment has 100 words of prose`
//
//   - w1 w2 w3 w4 w5 w6 w7 w8 w9 w10 w11 w12 w13 w14 w15 w16 w17 w18 w19 w20
//   - w21 w22 w23 w24 w25 w26 w27 w28 w29 w30 w31 w32 w33 w34 w35 w36 w37 w38 w39 w40
//   - w41 w42 w43 w44 w45 w46 w47 w48 w49 w50 w51 w52 w53 w54 w55 w56 w57 w58 w59 w60
//   - w61 w62 w63 w64 w65 w66 w67 w68 w69 w70 w71 w72 w73 w74 w75 w76 w77 w78 w79 w80
func ListOver() {}

//go:noinline
//nolint:unused // w1 w2 w3 w4 w5 w6 w7 w8 w9 w10 w11 w12 w13 w14 w15 w16 w17 w18 w19 w20 w21 w22 w23 w24 w25 w26 w27 w28 w29 w30 w31 w32 w33 w34 w35 w36 w37 w38 w39 w40 w41 w42 w43 w44 w45 w46 w47 w48 w49 w50 w51 w52 w53 w54 w55 w56 w57 w58 w59 w60 w61 w62 w63 w64 w65 w66 w67 w68 w69 w70 w71 w72 w73 w74 w75 w76 w77 w78 w79 w80
func Directives() {}

func body() {
	// A short body comment.
	_ = 1

	// w1 w2 w3 w4 w5 w6 w7 w8 // want `comment has 77 words of prose`
	// w9 w10 w11 w12 w13 w14 w15 w16
	// w17 w18 w19 w20 w21 w22 w23 w24
	// w25 w26 w27 w28 w29 w30 w31 w32
	// w33 w34 w35 w36 w37 w38 w39 w40
	// w41 w42 w43 w44 w45 w46 w47 w48
	// w49 w50 w51 w52 w53 w54 w55 w56
	// w57 w58 w59 w60 w61 w62 w63 w64
	// w65 w66 w67 w68 w69 w70
	_ = 0

	// w1 w2 w3 w4 w5 w6 w7 w8
	// w9 w10 w11 w12 w13 w14 w15 w16
	// w17 w18 w19 w20 w21 w22 w23 w24
	// w25 w26 w27 w28 w29 w30

	// w31 w32 w33 w34 w35 w36 w37 w38
	// w39 w40 w41 w42 w43 w44 w45 w46
	// w47 w48 w49 w50 w51 w52 w53 w54
	// w55 w56 w57 w58 w59 w60
	_ = 2
}
