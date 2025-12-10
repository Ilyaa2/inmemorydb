package entity

type CommandType int

const (
	UnknownCommandType CommandType = iota
	SetCommandType
	GetCommandType
	DelCommandType
)

type CommandWithArguments struct {
	Type      CommandType
	Argument1 *string
	Argument2 *string
}

func (c CommandType) String() string {
	switch c {
	case UnknownCommandType:
		return "unknown"
	case SetCommandType:
		return "set"
	case GetCommandType:
		return "get"
	case DelCommandType:
		return "delete"
	default:
		return ""
	}
}
