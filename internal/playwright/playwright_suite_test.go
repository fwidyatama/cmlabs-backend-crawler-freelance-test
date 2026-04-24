//go:build integration

package playwright_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPlaywright(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Playwright Renderer Suite")
}
