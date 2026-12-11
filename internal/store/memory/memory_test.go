package memory

import (
	"testing"

	"github.com/neurorune/trypost-go/internal/store/storetest"
)

func TestMemoryContract(t *testing.T) {
	storetest.Run(t, New())
}
