M1: Tokenizer
The problem

The documents are loaded, but they're just long strings. A search engine can't look up a string. It looks up terms, the individual words. The tokenizer turns text into a clean list of terms:

"Go is FAST, and Go is fun!" -> ["go", "is", "fast", "and", "go", "is", "fun"]
Why GoSearch needs it

Without cleaning, Go, go, and Go! would count as three different words. A search for "go" would miss two of the three. The same tokenizer must also run on the user's query in M3, so that "GO" matches "go". Whatever rules you pick here apply to both sides.

M1 has three steps
Split and lowercase. Do this first.
Stop words. Drop very common words like "the" and "is".
Stemming. Reduce "running" and "runs" to "run".

Do only step 1 today. Steps 2 and 3 come after it works and is tested.

The Go pieces you need

strings.FieldsFunc(s, f) splits a string wherever f returns true for a character, and it treats runs of separators as one. So no empty strings come back.

go
// splits on every comma and space, so "a, b" becomes ["a", "b"]
strings.FieldsFunc("a, b", func(r rune) bool { return r == ',' || r == ' ' })

f takes a rune. A rune is one Unicode character (not one byte), which is why é and 日 count as one.

unicode.IsLetter(r) and unicode.IsDigit(r) report whether a rune is a letter or digit in any language.

strings.ToLower(s) lowercases a whole string, including non-English letters.

Read the doc pages for these three on pkg.go.dev, especially what FieldsFunc returns for an empty string.

Your task
Create internal/tokenizer/tokenizer.go with package tokenizer.
Write a function that takes a string and returns a []string of lowercase terms. A term is a run of letters and digits, and anything else is a separator.
Name it so the call site reads well. tokenizer.Tokenize(...) repeats the word, so consider whether a shorter name fits better.
Add a doc comment and write no fmt.Print or log calls inside it.
Decisions you have to make

Write each answer down. I'll ask about them in the review.

Lowercase before or after splitting? Does it change the result, and which is cheaper?
What happens to don't? With your rule it becomes don and t. Is that acceptable? What would you need to change to keep it as one token, and what would that break?
What about well-known and C++? Same question.
Non-English text. 日本語 has no spaces. What does your rule do with it? It's fine to accept the limitation, but know it's there.
Empty input. Do you return nil or an empty slice? Does it matter to a caller?
Test first

Write this one before the function, since a tokenizer is the perfect case for a table-driven test. Use testify, as you did for Load. The rows I'd start with:

Case Input Expected
plain "hello world" ["hello", "world"]
uppercase "Go GO go" ["go", "go", "go"]
punctuation "fast, fun!" ["fast", "fun"]
digits "go1 2026" ["go1", "2026"]
extra spaces and newlines "a b\n\nc" ["a", "b", "c"]
empty "" decide
only punctuation "!!! ???" decide
accented "Café NAÏVE" ["café", "naïve"]

Add rows for the apostrophe and hyphen decisions once you've made them.

Reading, only as needed
Krylysov's article, the tokenization section. Read it after you've written your own, so you can compare rather than copy.
IR book, section 2.2.1 (tokenization). It covers exactly the apostrophe and hyphen problems above.
