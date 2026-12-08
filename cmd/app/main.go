package main

import (
	"github.com/Anna767643/tic-tac-toe/internal/di"

	"go.uber.org/fx"
)

func main() {
	fx.New(di.Module).Run()
}
