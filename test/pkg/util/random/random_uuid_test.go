package test

import (
	"fmt"
	"testing"

	"github.com/kickastone/gochat/pkg/util/random"
)

func TestGetUUID(t *testing.T) {
	for i := 0; i < 10; i++ {
		uuid := random.GetUUID()
		fmt.Println(uuid)
	}
	t.Log("test end")
}
