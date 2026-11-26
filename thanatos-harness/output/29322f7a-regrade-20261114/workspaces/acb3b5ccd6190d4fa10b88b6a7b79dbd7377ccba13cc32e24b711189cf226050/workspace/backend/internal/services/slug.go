// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"chhoto-url/internal/config"
)

// genLink produces a random shortlink: a random identifier for the UID style,
// an adjective-noun pair for the Pair style, and a suffix when the collision of
// a generated slug is retried with a longer one.
func (s *Server) genLink(tryLonger bool) string {
	if s.Conf.SlugStyle == config.UIDSlug {
		length := s.Conf.SlugLength
		if tryLonger {
			length += 4
		}
		if s.Conf.AllowCapitalLetters {
			return randomString(length, uidCapitalChars)
		}
		return randomString(length, uidSmallChars)
	}
	adjective := adjectives[randomBelow(len(adjectives))]
	name := names[randomBelow(len(names))]
	if tryLonger {
		return fmt.Sprintf("%s-%s-%04d", adjective, name, randomBelow(10000))
	}
	return adjective + "-" + name
}

// uidSmallChars are the characters a lower case slug may consist of.
var uidSmallChars = []byte("abcdefghijklmnopqrstuvwxyz0123456789")

// uidCapitalChars add the capitals, leaving out the ambiguous ones.
var uidCapitalChars = []byte("ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz123456789")

// randomString picks length characters from the alphabet.
func randomString(length int, alphabet []byte) string {
	out := make([]byte, length)
	for i := range out {
		out[i] = alphabet[randomBelow(len(alphabet))]
	}
	return string(out)
}

// randomBelow returns a random number below n.
func randomBelow(n int) int {
	if n <= 0 {
		return 0
	}
	limit := big.NewInt(int64(n))
	v, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

var adjectives = []string{
	"admiring", "adoring", "affectionate", "agitated", "amazing", "angry",
	"awesome", "beautiful", "blissful", "bold", "boring", "brave",
	"busy", "charming", "clever", "compassionate", "competent", "condescending",
	"confident", "cool", "cranky", "crazy", "dazzling", "determined",
	"distracted", "dreamy", "eager", "ecstatic", "elastic", "elated",
	"elegant", "eloquent", "epic", "exciting", "fervent", "festive",
	"flamboyant", "focused", "friendly", "frosty", "funny", "gallant",
	"gifted", "goofy", "gracious", "great", "happy", "hardcore",
	"heuristic", "hopeful", "hungry", "infallible", "inspiring", "intelligent",
	"interesting", "jolly", "jovial", "keen", "kind", "laughing",
	"loving", "lucid", "magical", "modest", "musing", "mystifying",
	"naughty", "nervous", "nice", "nifty", "nostalgic", "objective",
	"optimistic", "peaceful", "pedantic", "pensive", "practical", "priceless",
	"quirky", "quizzical", "recursing", "relaxed", "reverent", "romantic",
	"sad", "serene", "sharp", "silly", "sleepy", "stoic",
	"strange", "stupefied", "suspicious", "sweet", "tender", "thirsty",
	"trusting", "unruffled", "upbeat", "vibrant", "vigilant", "vigorous",
	"wizardly", "wonderful", "xenodochial", "youthful", "zealous", "zen",
}

var names = []string{
	"agnesi", "albattani", "allen", "almeida", "antonelli", "archimedes",
	"ardinghelli", "aryabhata", "austin", "babbage", "banach", "banzai",
	"bardeen", "bartik", "bassi", "beaver", "bell", "benz",
	"bhabha", "bhaskara", "black", "blackburn", "blackwell", "bohr",
	"booth", "borg", "bose", "bouman", "boyd", "brahmagupta",
	"brattain", "brown", "buck", "burnell", "cannon", "carson",
	"cartwright", "carver", "cauchy", "cerf", "chandrasekhar", "chaplygin",
	"chatelet", "chatterjee", "chaum", "chebyshev", "clarke", "cohen",
	"colden", "cori", "cray", "curie", "curran", "darwin",
	"davinci", "dewdney", "dhawan", "diffie", "dijkstra", "dirac",
	"driscoll", "dubinsky", "easley", "edison", "einstein", "elbakyan",
	"elgamal", "elion", "ellis", "engelbart", "euclid", "euler",
	"faraday", "feistel", "fermat", "fermi", "feynman", "franklin",
	"gagarin", "galileo", "galois", "ganguly", "gates", "gauss",
	"germain", "goldberg", "goldstine", "goldwasser", "golick", "goodall",
	"gould", "greider", "grothendieck", "haibt", "hamilton", "hardy",
	"haslett", "hawking", "heisenberg", "hellman", "hermann", "herschel",
	"hertz", "heyrovsky", "hodgkin", "hofstadter", "hoover", "hopper",
	"hugle", "hypatia", "ishizaka", "jackson", "jang", "jemison",
	"jennings", "jepsen", "johnson", "joliot", "jones", "kalam",
	"kapitsa", "kare", "keldysh", "keller", "kepler", "khayyam",
	"khorana", "kilby", "kirch", "knuth", "kowalevski", "lalande",
	"lamarr", "lamport", "leakey", "leavitt", "lederberg", "lehmann",
	"lewin", "lichterman", "liskov", "lovelace", "lumiere", "mahavira",
	"margulis", "matsumoto", "maxwell", "mayer", "mccarthy", "mcclintock",
	"mclaren", "mclean", "mcnulty", "meitner", "mendel", "mendeleev",
	"meninsky", "merkle", "mestorf", "mirzakhani", "montalcini", "moore",
	"morse", "moser", "murdock", "napier", "nash", "neumann",
	"newton", "nightingale", "nobel", "noether", "northcutt", "noyce",
	"panini", "pare", "pascal", "pasteur", "payne", "perlman",
	"pike", "poincare", "poitras", "proskuriakova", "ptolemy", "raman",
	"ramanujan", "rhodes", "ride", "riemann", "ritchie", "robinson",
	"roentgen", "rosalind", "rubin", "saha", "sammet", "sanderson",
	"satoshi", "shamir", "shannon", "shaw", "shirley", "shockley",
	"shtern", "sinoussi", "snyder", "solomon", "spence", "stonebraker",
	"sutherland", "swanson", "swartz", "swirles", "taussig", "tesla",
	"tharp", "thompson", "torvalds", "tu", "turing", "varahamihira",
	"vaughan", "vaughn", "villani", "visvesvaraya", "volhard", "wescoff",
	"weierstrass", "wilbur", "wiles", "williams", "williamson", "wilson",
	"wing", "wozniak", "wright", "wu", "yalow", "yonath",
	"zhukovsky",
}
