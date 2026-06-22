package main

import (
	"log"
	"os"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/apidoc"
)

func main() {
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	if err := apidoc.WriteArtifacts(wd); err != nil {
		log.Fatalf("failed to write api docs: %v", err)
	}
}
