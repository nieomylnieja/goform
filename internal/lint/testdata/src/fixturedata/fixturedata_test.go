package fixturedata

import "strings"

var nineLines = `one
two
three
four
five
six
seven
eight
nine`

// want +1 "move large inline test data to a file in testdata and read or embed it"
const tenLines = `one
two
three
four
five
six
seven
eight
nine
ten`

var references = []string{tenLines, tenLines, (tenLines), string(tenLines), string((tenLines))}

var minimumReference = min(tenLines, tenLines)

var maximumReference = string((max(tenLines, tenLines)))

var minimumLiteral = min("", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten") // want "move large inline test data"

var maximumLiteral = string(max("x", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten")) // want "move large inline test data"

var small = "small example"

var escaped = "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten" // want "move large inline test data"

var nineTerminatedLines = "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\n"

var tenTerminatedLines = "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n" // want "move large inline test data"

var nineBlankLines = "\n\n\n\n\n\n\n\n\n"

var tenBlankLines = "\n\n\n\n\n\n\n\n\n\n" // want "move large inline test data"

var concatenated = "one\ntwo\nthree\nfour\nfive" + // want "move large inline test data"
	"\nsix\nseven\neight\nnine\nten"

var parenthesized = ("one\ntwo\nthree\nfour\nfive" + // want "move large inline test data"
	"\nsix\nseven\neight\nnine\nten")

type document string

var converted = document("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten") // want "move large inline test data"

var convertedReference = document(tenLines)

var bytes = []byte("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten") // want "move large inline test data"

var readerLength = strings.NewReader("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten").Len() // want "move large inline test data"

// want +1 "move large inline test data"
var yaml = `name: example
values:
  - one
  - two
  - three
  - four
  - five
  - six
  - seven
  - eight`

// want +1 "move large inline test data"
var csv = `id,name
1,one
2,two
3,three
4,four
5,five
6,six
7,seven
8,eight
9,nine`

const digits = "0123456789012345678901234567890123456789012345678901234567890123"

const body = digits + digits + digits + digits + digits +
	digits + digits + digits + digits + digits +
	digits + digits + digits + digits + digits

var belowByteLimit = body + "012345678901234567890123456789012345678901234567890123456789012"

var atByteLimit = body + digits // want "move large inline test data"

var trailingWhitespace = body + "012345678901234567890123456789012345678901234567890123456789012 " // want "move large inline test data"

func dynamic(input string) string {
	return "prefix " + input
}
