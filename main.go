package main

import (
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/NightFuryX0/gosearch/internal/documents"
)

func main() {
	docs, err := documents.Load("documents")

	fmt.Printf("Starting GO Search...")
	if err != nil {
		log.Fatalf("load document/s: %v", err)
	}

	fmt.Printf("Found document/s: %d", len(docs))

	for _, doc := range docs {
		fmt.Printf("\n==Document: %s==\nWords: %d\nSize: %d\n", doc.Path, len(strings.Fields(doc.Text)), utf8.RuneCountInString(doc.Text))
	}

	fmt.Printf("\nDocument ingestion complete...")
}
