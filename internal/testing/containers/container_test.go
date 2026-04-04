package containers

import (
	"fmt"
	"testing"
)

func TestClean(t *testing.T) {
	t.Cleanup(func() {
		fmt.Println("Shutting down... cleaning up")
		// container.Terminate(context.Background())
	})

}
