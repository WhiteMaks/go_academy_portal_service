package microservice

import (
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/util"
)

func TestMicroservice_Start(t *testing.T) {
	ms := NewMicroservice(util.Microservice{
		Port:          0,
		TokenKey:      "start-test-key",
		TokenLifeTime: time.Minute,
	}, nil)

	done := make(chan error, 1)
	go func() { done <- ms.Start() }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Start returned error: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		// listener running (blocks until process exit)
	}
}
