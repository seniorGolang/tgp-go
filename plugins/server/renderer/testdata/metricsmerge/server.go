package metricsmerge

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
)

type Server struct {
	srvMetrics *fiber.App
	metrics    *Metrics
}

func ExitOnError(log *slog.Logger, err error, msg string) {

	if err != nil {
		panic(err)
	}
}

const VersionASTg = "test"
