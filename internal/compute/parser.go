package compute

import (
	"fmt"
	"go.uber.org/zap"
	"inmemorydb/internal/deps"
	"inmemorydb/internal/entity"
	"inmemorydb/internal/pipeline"
	"strings"
)

type CommandParser struct {
	next   pipeline.Pipeline
	logger *zap.Logger
}

func NewParser(logger *zap.Logger) deps.Parser {
	return &CommandParser{logger: logger}
}

func (p *CommandParser) Parse(s string) (entity.CommandWithArguments, error) {
	p.logger.Info("Start parsing query", zap.String("query", s))
	s = strings.TrimSpace(s)
	parts := strings.Fields(s)
	if len(parts) == 0 {
		err := fmt.Errorf("incorrect lenght of command")
		p.logger.Error("Failed to parse query", zap.Error(err))
		return entity.CommandWithArguments{}, err
	}

	command := parts[0]
	var result entity.CommandWithArguments
	var isCorrectCommand bool
	switch command {
	case "DEL":
		result, isCorrectCommand = parseDelCommand(parts)
	case "SET":
		result, isCorrectCommand = parseSetCommand(parts)
	case "GET":
		result, isCorrectCommand = parseGetCommand(parts)
	default:
		err := fmt.Errorf("incorrect command, there's got to be: SET, DEL, GET")
		p.logger.Error("Failed to parse query", zap.Error(err))
		return entity.CommandWithArguments{}, err
	}
	if !isCorrectCommand {
		err := fmt.Errorf("incorrect command")
		p.logger.Error("Failed to parse query", zap.Error(err))
		return entity.CommandWithArguments{}, err
	}
	p.logger.Info("Parsing result: ", zap.String("query type", result.Type.String()))
	return result, nil
}

func (p *CommandParser) PipelineAction(dataContext *entity.Context) error {
	result, err := p.Parse(dataContext.Input)
	if err != nil {
		p.logger.Error("Failed to parse query", zap.Error(err))
		return err
	}
	dataContext.Command = &result
	return pipeline.SafePipelineAction(p.next, dataContext)
}

func (p *CommandParser) SetNext(pip pipeline.Pipeline) {
	p.next = pip
}

func parseSetCommand(parts []string) (entity.CommandWithArguments, bool) {
	if len(parts) != 3 || parts[0] != "SET" {
		return entity.CommandWithArguments{}, false
	}
	return entity.CommandWithArguments{
		Type:      entity.SetCommandType,
		Argument1: &parts[1],
		Argument2: &parts[2],
	}, true
}

func parseGetCommand(parts []string) (entity.CommandWithArguments, bool) {
	if len(parts) != 2 || parts[0] != "GET" {
		return entity.CommandWithArguments{}, false
	}
	return entity.CommandWithArguments{
		Type:      entity.GetCommandType,
		Argument1: &parts[1],
	}, true
}

func parseDelCommand(parts []string) (entity.CommandWithArguments, bool) {
	if len(parts) != 2 || parts[0] != "DEL" {
		return entity.CommandWithArguments{}, false
	}
	return entity.CommandWithArguments{
		Type:      entity.DelCommandType,
		Argument1: &parts[1],
	}, true
}
