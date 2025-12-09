package deps

import (
	"go.uber.org/zap"
	"inmemorydb/internal/compute"
	"inmemorydb/internal/pipeline"
	"inmemorydb/internal/storage"
)

func InitDependencies(log *zap.Logger) pipeline.Pipeline {
	p := compute.NewParser(log)
	st := storage.New(log)
	engine := storage.NewEngine(st, log)
	p.SetNext(engine)

	return p
}
