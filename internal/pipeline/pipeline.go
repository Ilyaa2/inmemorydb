package pipeline

import "inmemorydb/internal/entity"

type Pipeline interface {
	PipelineAction(*entity.Context) error
	SetNext(Pipeline)
}

func SafePipelineAction(p Pipeline, ctx *entity.Context) error {
	if p != nil {
		return p.PipelineAction(ctx)
	}
	return nil
}
