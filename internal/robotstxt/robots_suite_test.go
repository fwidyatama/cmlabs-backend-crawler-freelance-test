package robotstxt_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRobots(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Robots Suite")
}
