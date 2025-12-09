package compute

import (
	"fmt"
	"go.uber.org/zap"
	"inmemorydb/internal/entity"
	"inmemorydb/internal/pipeline"
	"regexp"
	"strings"
)

type IParser interface {
	Parse(s string) (entity.CommandWithArguments, error)
	pipeline.Pipeline
}

type Parser struct {
	next   pipeline.Pipeline
	logger *zap.Logger
}

func NewParser(logger *zap.Logger) IParser {
	return &Parser{logger: logger}
}

var (
	setRegex = regexp.MustCompile(`^SET\s+(\S+)\s+(\S+)$`)
	getRegex = regexp.MustCompile(`^GET\s+(\S+)$`)
	delRegex = regexp.MustCompile(`^DEL\s+(\S+)$`)
)

func (p *Parser) Parse(s string) (entity.CommandWithArguments, error) {
	p.logger.Info("Start parsing query", zap.String("query", s))
	s = strings.TrimSpace(s)
	if len(s) < 3 {
		err := fmt.Errorf("incorrect lenght of command")
		p.logger.Error("Failed to parse query", zap.Error(err))
		return entity.CommandWithArguments{}, err
	}

	var result entity.CommandWithArguments
	var isCorrectCommand bool
	switch s[:3] {
	case "DEL":
		result, isCorrectCommand = parseDelCommand(s)
	case "SET":
		result, isCorrectCommand = parseSetCommand(s)
	case "GET":
		result, isCorrectCommand = parseGetCommand(s)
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

func (p *Parser) PipelineAction(dataContext *entity.Context) error {
	result, err := p.Parse(dataContext.Input)
	if err != nil {
		p.logger.Error("Failed to parse query", zap.Error(err))
		return err
	}
	dataContext.Command = &result
	return pipeline.SafePipelineAction(p.next, dataContext)
}

func (p *Parser) SetNext(pip pipeline.Pipeline) {
	p.next = pip
}

func parseSetCommand(cmd string) (entity.CommandWithArguments, bool) {
	matches := setRegex.FindStringSubmatch(cmd)
	if matches == nil {
		return entity.CommandWithArguments{}, false
	}
	return entity.CommandWithArguments{
		Type:      entity.SetCommandType,
		Argument1: &matches[1],
		Argument2: &matches[2],
	}, true
}

func parseGetCommand(cmd string) (entity.CommandWithArguments, bool) {
	matches := getRegex.FindStringSubmatch(cmd)
	if matches == nil {
		return entity.CommandWithArguments{}, false
	}
	return entity.CommandWithArguments{
		Type:      entity.GetCommandType,
		Argument1: &matches[1],
	}, true
}

func parseDelCommand(cmd string) (entity.CommandWithArguments, bool) {
	matches := delRegex.FindStringSubmatch(cmd)
	if matches == nil {
		return entity.CommandWithArguments{}, false
	}
	return entity.CommandWithArguments{
		Type:      entity.DelCommandType,
		Argument1: &matches[1],
	}, true
}
