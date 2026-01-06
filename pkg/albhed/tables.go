package albhed

const (
	englishToAlbhedTable = "YPLTAVKREZGMSHUBXNCDIJFQOW"
	albhedToEnglishTable = "EPSTIWKNUVGCLRYBXHMDOFZQAJ"
)

const (
	asciiA = ('A')
	asciiZ = ('Z')
	asciia = ('a')
	asciiz = ('z')
)

const (
	unicodeHiraganaStart = ('ぁ')
	unicodeHiraganaEnd   = ('ゟ')
	unicodeKatakanaStart = ('ァ')
	unicodeKatakanaEnd   = ('ヿ')
)

var (
	hiraganaAlbhedTable []rune = []rune("ァワィミゥフェネォトアダチジルヅテデヨゾラバキギヌブヘゲホボサガヒビッユグセベソゴハシスメオマザプリヂペクズパケゼポロドピヤイツレコャタュヲョモナニウエノゎカゐゑムンゔゕゖ゙゚゛゜ゝゞゟ")

	katakanaAlbhedTable []rune = []rune("ぁかぃみぅるぇれぉのわだしじふづへぜもどたばにぎぬぶてべとごやがきびっむぐけげおぼらりすえろなざぷちぢぽうずぱせでぴそぞぺはいをねよゃまゅつょこさひくめほヮあヰヱゆんヴヵヶヷヸヹヺ・ーヽヾヿ")
)
