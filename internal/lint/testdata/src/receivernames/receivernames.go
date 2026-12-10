package receivernames

// cspell:ignore Écrite ℂache cacheǅep

type ResponseWriter struct{}

func (r ResponseWriter) FirstWord()        {}
func (w ResponseWriter) LastWord()         {}
func (re ResponseWriter) AdjacentLetters() {}
func (rw *ResponseWriter) WordInitials()   {}
func (wr ResponseWriter) LastWordLetters() {}
func (ResponseWriter) Unnamed()            {}

func (_ ResponseWriter) Blank()            {} // want `receiver name "_" must be a one- or two-letter lowercase abbreviation of ResponseWriter`
func (response ResponseWriter) Long()      {} // want `receiver name "response" must be a one- or two-letter lowercase abbreviation of ResponseWriter`
func (e ResponseWriter) InsideWord()       {} // want `receiver name "e" must be a one- or two-letter lowercase abbreviation of ResponseWriter`
func (ri ResponseWriter) SkippedLetter()   {} // want `receiver name "ri" must be a one- or two-letter lowercase abbreviation of ResponseWriter`
func (rr ResponseWriter) RepeatedInitial() {} // want `receiver name "rr" must be a one- or two-letter lowercase abbreviation of ResponseWriter`
func (R ResponseWriter) Uppercase()        {} // want `receiver name "R" must be a one- or two-letter lowercase abbreviation of ResponseWriter`
func (rW ResponseWriter) MixedCase()       {} // want `receiver name "rW" must be a one- or two-letter lowercase abbreviation of ResponseWriter`
func (wz *ResponseWriter) WrongLastWord()  {} // want `receiver name "wz" must be a one- or two-letter lowercase abbreviation of ResponseWriter`

type API struct{}

func (a API) Initial()   {}
func (ap API) Adjacent() {}
func (p API) Inside()    {} // want `receiver name "p" must be a one- or two-letter lowercase abbreviation of API`
func (i API) Last()      {} // want `receiver name "i" must be a one- or two-letter lowercase abbreviation of API`
func (ai API) Skipped()  {} // want `receiver name "ai" must be a one- or two-letter lowercase abbreviation of API`

type HTTPResponseWriter struct{}

func (h HTTPResponseWriter) Initialism()       {}
func (ht HTTPResponseWriter) Adjacent()        {}
func (hr HTTPResponseWriter) NextWord()        {}
func (r HTTPResponseWriter) MiddleWord()       {}
func (rw HTTPResponseWriter) MiddleInitials()  {}
func (w HTTPResponseWriter) LastWord()         {}
func (wr HTTPResponseWriter) LastWordLetters() {}

func (t HTTPResponseWriter) InsideInitialism() {} // want `receiver name "t" must be a one- or two-letter lowercase abbreviation of HTTPResponseWriter`
func (hw HTTPResponseWriter) SkippedWord()     {} // want `receiver name "hw" must be a one- or two-letter lowercase abbreviation of HTTPResponseWriter`

type responseWriter struct{}

func (r responseWriter) FirstWord() {}
func (w *responseWriter) LastWord() {}
func (re responseWriter) Adjacent() {}
func (rw responseWriter) Initials() {}

func (e responseWriter) Inside() {} // want `receiver name "e" must be a one- or two-letter lowercase abbreviation of responseWriter`

type responseWriterAlias = ResponseWriter

func (rw responseWriterAlias) AliasInitials() {}
func (a responseWriterAlias) AliasLastWord()  {}
func (r responseWriterAlias) AliasFirstWord() {}

func (x responseWriterAlias) AliasInvalid() {} // want `receiver name "x" must be a one- or two-letter lowercase abbreviation of responseWriterAlias`

type Buffer[T any] struct{ Value T }

func (b Buffer[T]) ValueReceiver()     {}
func (bu *Buffer[T]) PointerReceiver() {}

func (v Buffer[T]) Invalid() {} // want `receiver name "v" must be a one- or two-letter lowercase abbreviation of Buffer`

type KeyValue[K comparable, V any] map[K]V

func (kv KeyValue[K, V]) Initials() {}
func (v *KeyValue[K, V]) LastWord() {}

func (kz KeyValue[K, V]) Invalid() {} // want `receiver name "kz" must be a one- or two-letter lowercase abbreviation of KeyValue`

type x int

func (x x) SingleLetter() {}
func (xx x) Repeated()    {} // want `receiver name "xx" must be a one- or two-letter lowercase abbreviation of x`

type HTTP2Client struct{}

func (hc HTTP2Client) Initials() {}
func (c HTTP2Client) LastWord()  {}

type ÉtudeÉcrite struct{}

func (é ÉtudeÉcrite) Initial()   {}
func (ét ÉtudeÉcrite) Adjacent() {}
func (éé ÉtudeÉcrite) Initials() {}

func (étu ÉtudeÉcrite) Long() {} // want `receiver name "étu" must be a one- or two-letter lowercase abbreviation of ÉtudeÉcrite`

type ℂache struct{}

func (ℂ ℂache) UppercaseWithoutLowercaseMapping() {} // want `receiver name "ℂ" must be a one- or two-letter lowercase abbreviation of ℂache`

type cacheǅep struct{}

func (ǆ cacheǅep) TitlecaseWord() {}

func ordinaryFunction(responseWriter ResponseWriter) {}

type Writer interface{ Write() }

var function = func(responseWriter ResponseWriter) {}
