package di_test

import (
	"github.com/Anna767643/tic-tac-toe/internal/di"
	"testing"

	"go.uber.org/fx"
)

func TestDependencyInjection(t *testing.T) {
	err := fx.ValidateApp(
		fx.NopLogger,
		di.Module,
	)

	if err != nil {
		t.Fatalf("Module broke: %v", err)
	}
}
