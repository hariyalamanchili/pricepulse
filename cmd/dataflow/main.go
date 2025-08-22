package main

import (
	"context"
	"flag"

	"github.com/apache/beam/sdks/v2/go/pkg/beam"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/x/beamx"
	"github.com/sirupsen/logrus"
	"pricepulse/internal/processing"
	"pricepulse/pkg/config"
)

func main() {
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Failed to load configuration: %v", err)
	}

	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	processor := processing.NewDataflowProcessor(cfg)
	pipeline := processor.CreatePipeline()

	if err := beamx.Run(context.Background(), pipeline); err != nil {
		logrus.Fatalf("Failed to execute pipeline: %v", err)
	}

	logrus.Info("Dataflow pipeline completed successfully")
}