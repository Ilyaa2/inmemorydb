package storage

import (
	"fmt"
	"go.uber.org/zap"
	"inmemorydb/internal/entity"
	"inmemorydb/internal/pipeline"
)

// Storage describes the operations the engine depends on.
// Kept here (instead of where DBStorage is implemented) so the consumer
// controls the needed contract.
type Storage interface {
	Set(key string, value string) error
	Get(key string) (string, error)
	Delete(key string) error
}

type DBEngine struct {
	logger *zap.Logger
	store  Storage
	next   pipeline.Pipeline
}

func NewEngine(st Storage, logger *zap.Logger) *DBEngine {
	return &DBEngine{
		store:  st,
		logger: logger,
	}
}

func (e *DBEngine) PipelineAction(dataContext *entity.Context) error {
	e.logger.Info("Start processing query")
	if dataContext.Command == nil {
		err := fmt.Errorf("empty input")
		e.logger.Error("Failed to process query", zap.Error(err))
		return err
	}
	switch dataContext.Command.Type {
	case entity.UnknownCommandType:
		err := fmt.Errorf("unknown type")
		e.logger.Error("Failed to process query", zap.Error(err))
		return err
	case entity.SetCommandType:
		if dataContext.Command.Argument1 == nil || dataContext.Command.Argument2 == nil {
			err := fmt.Errorf("empty args input")
			e.logger.Error("Failed to process query", zap.Error(err))
			return err
		}
		return e.store.Set(*dataContext.Command.Argument1, *dataContext.Command.Argument2)
	case entity.GetCommandType:
		if dataContext.Command.Argument1 == nil {
			err := fmt.Errorf("empty args input")
			e.logger.Error("Failed to process query", zap.Error(err))
			return err
		}
		res, err := e.store.Get(*dataContext.Command.Argument1)
		if err != nil {
			e.logger.Error("Failed to process query", zap.Error(err))
			return err
		}
		dataContext.Result = res
		return nil
	case entity.DelCommandType:
		if dataContext.Command.Argument1 == nil {
			err := fmt.Errorf("empty args input")
			e.logger.Error("Failed to process query", zap.Error(err))
			return err
		}
		return e.store.Delete(*dataContext.Command.Argument1)
	}
	return pipeline.SafePipelineAction(e.next, dataContext)
}

func (e *DBEngine) SetNext(pip pipeline.Pipeline) {
	e.next = pip
}
