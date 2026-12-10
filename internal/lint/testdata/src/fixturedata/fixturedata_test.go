package fixturedata

import (
	"encoding/json"
	"strings"
)

var nineLines = `[
1,
2,
3,
4,
5,
6,
7
]`

// want +1 "move large inline JSON test data to a file in testdata and read or embed it"
const tenLines = `[
1,
2,
3,
4,
5,
6,
7,
8
]`

var references = []string{tenLines, tenLines, (tenLines), string(tenLines), string((tenLines))}

var minimumReference = min(tenLines, tenLines)

var maximumReference = string((max(tenLines, tenLines)))

var minimumLiteral = min("", "[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]") // want "move large inline JSON test data"

var maximumLiteral = string(max("x", "[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]")) // want "move large inline JSON test data"

var paddedSmall = `

{"name": "example"}







`

// want +1 "move large inline JSON test data"
var object = `{
"name": "example",
"values": [
1,
2,
3,
4,
5
]
}`

var escaped = "[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]" // want "move large inline JSON test data"

var concatenated = "[\n1,\n2,\n3,\n4," + // want "move large inline JSON test data"
	"\n5,\n6,\n7,\n8\n]"

var parenthesized = ("[\n1,\n2,\n3,\n4," + // want "move large inline JSON test data"
	"\n5,\n6,\n7,\n8\n]")

type document string

var converted = document("[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]") // want "move large inline JSON test data"

var convertedReference = document(tenLines)

var rawMessage = json.RawMessage("[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]") // want "move large inline JSON test data"

var bytes = []byte("[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]") // want "move large inline JSON test data"

var readerLength = strings.NewReader("[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]").Len() // want "move large inline JSON test data"

var invalidJSON = `[
1,
2,
3,
4,
5,
6,
7,
8,
]`

var invalidWhitespace = "\v[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]"

var invalidTrailingWhitespace = "[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]\u00a0"

var jsonWhitespace = " \t\r\n[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]\n\r\t " // want "move large inline JSON test data"

var plainText = `one
two
three
four
five
six
seven
eight
nine
ten`

var template = "prefix " + "[\n1,\n2,\n3,\n4,\n5,\n6,\n7,\n8\n]"

const digits = "0123456789012345678901234567890123456789012345678901234567890123"

const body = digits + digits + digits + digits + digits +
	digits + digits + digits + digits + digits +
	digits + digits + digits + digits + digits

var belowByteLimit = `["` + body + "01234567890123456789012345678901234567890123456789012345678" + `"]`

var atByteLimit = `["` + body + "012345678901234567890123456789012345678901234567890123456789" + `"]` // want "move large inline JSON test data"

var scalar = `"` + body + digits + `"`

func dynamic(input string) string {
	return "[" + input + "]"
}
