package tests

import (
	"os"
	"testing"

	"github.com/Shiyas9961/product-service-go/internal/logger"
)

func TestMain(m *testing.M) {
	// ✅ Initialize logger once for all tests
	logger.InitDefault()

	code := m.Run()
	os.Exit(code)
}
