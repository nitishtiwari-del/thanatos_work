// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package handler

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/SinTan1729/chhoto-url/backend/internal/config"
)

// The list of adjectives and names is a modified version of the one used by
// docker for its random container names.
var adjectives = [108]string{
	"admiring", "adoring", "affectionate", "agitated", "amazing", "angry", "awesome", "beautiful",
	"blissful", "bold", "boring", "brave", "busy", "charming", "clever", "compassionate",
	"competent", "condescending", "confident", "cool", "cranky", "crazy", "dazzling",
	"determined", "distracted", "dreamy", "eager", "ecstatic", "elastic", "elated", "elegant",
	"eloquent", "epic", "exciting", "fervent", "festive", "flamboyant", "focused", "friendly",
	"frosty", "funny", "gallant", "gifted", "goofy", "gracious", "great", "happy", "hardcore",
	"heuristic", "hopeful", "hungry", "infallible", "inspiring", "intelligent", "interesting",
	"jolly", "jovial", "keen", "kind", "laughing", "loving", "lucid", "magical", "modest",
	"musing", "mystifying", "naughty", "nervous", "nice", "nifty", "nostalgic", "objective",
	"optimistic", "peaceful", "pedantic", "pensive", "practical", "priceless", "quirky",
	"quizzical", "recursing", "relaxed", "reverent", "romantic", "sad", "serene", "sharp",
	"silly", "sleepy", "stoic", "strange", "stupefied", "suspicious", "sweet", "tender",
	"thirsty", "trusting", "unruffled", "upbeat", "vibrant", "vigilant", "vigorous", "wizardly",
	"wonderful", "xenodochial", "youthful", "zealous", "zen",
}

var names = [241]string{
	"agnesi", "albattani", "allen", "almeida", "antonelli", "archimedes", "ardinghelli",
	"aryabhata", "austin", "babbage", "banach", "banzai", "bardeen", "bartik", "bassi",
	"beaver", "bell", "benz", "bhabha", "bhaskara", "black", "blackburn", "blackwell", "bohr",
	"booth", "borg", "bose", "bouman", "boyd", "brahmagupta", "brattain", "brown", "buck",
	"burnell", "cannon", "carson", "cartwright", "carver", "cauchy", "cerf", "chandrasekhar",
	"chaplygin", "chatelet", "chatterjee", "chaum", "chebyshev", "clarke", "cohen", "colden",
	"cori", "cray", "curie", "curran", "darwin", "davinci", "dewdney", "dhawan", "diffie",
	"dijkstra", "dirac", "driscoll", "dubinsky", "easley", "edison", "einstein", "elbakyan",
	"elgamal", "elion", "ellis", "engelbart", "euclid", "euler", "faraday", "feistel", "fermat",
	"fermi", "feynman", "franklin", "gagarin", "galileo", "galois", "ganguly", "gates", "gauss",
	"germain", "goldberg", "goldstine", "goldwasser", "golick", "goodall", "gould", "greider",
	"grothendieck", "haibt", "hamilton", "hardy", "haslett", "hawking", "heisenberg", "hellman",
	"hermann", "herschel", "hertz", "heyrovsky", "hodgkin", "hofstadter", "hoover", "hopper",
	"hugle", "hypatia", "ishizaka", "jackson", "jang", "jemison", "jennings", "jepsen",
	"johnson", "joliot", "jones", "kalam", "kapitsa", "kare", "keldysh", "keller", "kepler",
	"khayyam", "khorana", "kilby", "kirch", "knuth", "kowalevski", "lalande", "lamarr",
	"lamport", "leakey", "leavitt", "lederberg", "lehmann", "lewin", "lichterman", "liskov",
	"lovelace", "lumiere", "mahavira", "margulis", "matsumoto", "maxwell", "mayer", "mccarthy",
	"mcclintock", "mclaren", "mclean", "mcnulty", "meitner", "mendel", "mendeleev", "meninsky",
	"merkle", "mestorf", "mirzakhani", "montalcini", "moore", "morse", "moser", "murdock",
	"napier", "nash", "neumann", "newton", "nightingale", "nobel", "noether", "northcutt",
	"noyce", "panini", "pare", "pascal", "pasteur", "payne", "perlman", "pike", "poincare",
	"poitras", "proskuriakova", "ptolemy", "raman", "ramanujan", "rhodes", "ride", "riemann",
	"ritchie", "robinson", "roentgen", "rosalind", "rubin", "saha", "sammet", "sanderson",
	"satoshi", "shamir", "shannon", "shaw", "shirley", "shockley", "shtern", "sinoussi",
	"snyder", "solomon", "spence", "stonebraker", "sutherland", "swanson", "swartz", "swirles",
	"taussig", "tesla", "tharp", "thompson", "torvalds", "tu", "turing", "varahamihira",
	"vaughan", "vaughn", "villani", "visvesvaraya", "volhard", "wescoff", "weierstrass",
	"wilbur", "wiles", "williams", "williamson", "wilson", "wing", "wozniak", "wright", "wu",
	"yalow", "yonath", "zhukovsky",
}

// charsSmall is the alphabet of lowercase UID slugs.
const charsSmall = "abcdefghijklmnopqrstuvwxyz0123456789"

// charsCapital is the alphabet of mixed case UID slugs, without the ambiguous
// characters.
const charsCapital = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz123456789"

// randomIndex returns a random number below n.
func randomIndex(n int) int {
	value, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic("Error choosing random value: " + err.Error())
	}
	return int(value.Int64())
}

// genLink generates a random shortlink, either as an adjective-name pair
// (default) or as a slug of random characters.
func genLink(style config.SlugStyle, length int, allowCapitalLetters, tryLongerSlug bool) string {
	switch style {
	case config.SlugUID:
		slugLen := length
		if tryLongerSlug {
			slugLen = length + 4
		}
		alphabet := charsSmall
		if allowCapitalLetters {
			alphabet = charsCapital
		}
		slug := make([]byte, slugLen)
		for i := range slug {
			slug[i] = alphabet[randomIndex(len(alphabet))]
		}
		return string(slug)
	default:
		adjective := adjectives[randomIndex(len(adjectives))]
		name := names[randomIndex(len(names))]
		if tryLongerSlug {
			return fmt.Sprintf("%s-%s-%04d", adjective, name, randomIndex(10000))
		}
		return adjective + "-" + name
	}
}
