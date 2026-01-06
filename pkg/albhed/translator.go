// Package albhed exposes a simple Translate function to convert between English/Hiragana to Al Bhed and vice versa
// pkg/albhed/translator.go
package albhed

type (
	Lang      byte
	converter func(r rune, from Lang) rune
)

const (
	Albhed Lang = iota
	Eng
	Jap
)

func albhedEnglishConverter(r rune, from Lang) rune {
	ascii := (r)
	translated := r

	if ascii < asciiA || ascii > asciiz {
		return translated
	}

	if ascii > asciiZ && ascii < asciia {
		return translated
	}

	tableIndex := ascii - asciiA
	if tableIndex >= int32(len(englishToAlbhedTable)) {
		return translated
	}

	if ascii >= asciia {
		tableIndex -= (asciia - asciiA)
	}

	if from == Eng {
		translated = rune(englishToAlbhedTable[tableIndex])
	} else {
		translated = rune(albhedToEnglishTable[tableIndex])
	}

	if ascii >= asciia {
		translated = rune(int32(translated) + (asciia - asciiA))
	}

	return translated
}

func hiraganaAlbhedConverter(r rune, from Lang) rune {
	if r < unicodeHiraganaStart || r > unicodeHiraganaEnd {
		return r
	}

	tableIndex := int(r - unicodeHiraganaStart)
	if tableIndex >= len(hiraganaAlbhedTable) {
		return r
	}

	return hiraganaAlbhedTable[tableIndex]
}

func albhedHiraganaConverter(r rune, from Lang) rune {
	if r < unicodeKatakanaStart || r > unicodeKatakanaEnd {
		return r
	}

	tableIndex := int(r - unicodeKatakanaStart)
	if tableIndex >= len(katakanaAlbhedTable) {
		return r
	}

	return katakanaAlbhedTable[tableIndex]
}

func Translate(input string, from, to Lang) string {
	output := make([]rune, len(input))
	var convert converter

	switch from {
	case Eng:
		convert = albhedEnglishConverter
	case Jap:
		convert = hiraganaAlbhedConverter
	default:
		if to == Eng {
			convert = albhedEnglishConverter
		} else {
			convert = albhedHiraganaConverter
		}
	}
	i := 0
	for _, r := range input {
		output[i] = convert(r, from)
		i++
	}
	return string(output)
}
