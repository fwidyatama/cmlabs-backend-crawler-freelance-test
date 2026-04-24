package goquery_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGoqueryExtractor(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Goquery Extractor Suite")
}
