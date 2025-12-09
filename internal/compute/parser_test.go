package compute

import (
	"go.uber.org/zap"
	"inmemorydb/internal/entity"
	"inmemorydb/internal/pipeline"
	"testing"
)

func getLogger() *zap.Logger {
	logger := zap.NewNop()
	return logger
}

func TestParser_Parse_SetCommand(t *testing.T) {
	parser := NewParser(getLogger())

	tests := []struct {
		name    string
		input   string
		want    entity.CommandWithArguments
		wantErr bool
	}{
		{
			name:  "valid SET command",
			input: "SET key value",
			want: entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: stringPtr("value"),
			},
			wantErr: false,
		},
		{
			name:  "SET command with leading/trailing whitespace",
			input: "  SET key value  ",
			want: entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: stringPtr("value"),
			},
			wantErr: false,
		},
		{
			name:  "SET command with special characters in key",
			input: "SET key_123 value",
			want: entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key_123"),
				Argument2: stringPtr("value"),
			},
			wantErr: false,
		},
		{
			name:  "SET command with special characters in value",
			input: "SET key value-123",
			want: entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: stringPtr("value-123"),
			},
			wantErr: false,
		},
		{
			name:    "SET command missing value",
			input:   "SET key",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
		{
			name:  "SET command with extra spaces",
			input: "SET  key  value",
			want: entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: stringPtr("value"),
			},
			wantErr: false,
		},
		{
			name:    "SET command lowercase",
			input:   "set key value",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Type != tt.want.Type {
					t.Errorf("Parse() Type = %v, want %v", got.Type, tt.want.Type)
				}
				if got.Argument1 == nil || *got.Argument1 != *tt.want.Argument1 {
					t.Errorf("Parse() Argument1 = %v, want %v", got.Argument1, tt.want.Argument1)
				}
				if got.Argument2 == nil || *got.Argument2 != *tt.want.Argument2 {
					t.Errorf("Parse() Argument2 = %v, want %v", got.Argument2, tt.want.Argument2)
				}
			}
		})
	}
}

func TestParser_Parse_GetCommand(t *testing.T) {
	parser := NewParser(getLogger())

	tests := []struct {
		name    string
		input   string
		want    entity.CommandWithArguments
		wantErr bool
	}{
		{
			name:  "valid GET command",
			input: "GET key",
			want: entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			wantErr: false,
		},
		{
			name:  "GET command with leading/trailing whitespace",
			input: "  GET key  ",
			want: entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			wantErr: false,
		},
		{
			name:  "GET command with special characters",
			input: "GET key_123",
			want: entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: stringPtr("key_123"),
				Argument2: nil,
			},
			wantErr: false,
		},
		{
			name:    "GET command missing key",
			input:   "GET",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
		{
			name:    "GET command with extra arguments",
			input:   "GET key value",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
		{
			name:    "GET command lowercase",
			input:   "get key",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Type != tt.want.Type {
					t.Errorf("Parse() Type = %v, want %v", got.Type, tt.want.Type)
				}
				if got.Argument1 == nil || *got.Argument1 != *tt.want.Argument1 {
					t.Errorf("Parse() Argument1 = %v, want %v", got.Argument1, tt.want.Argument1)
				}
				if got.Argument2 != nil {
					t.Errorf("Parse() Argument2 = %v, want nil", got.Argument2)
				}
			}
		})
	}
}

func TestParser_Parse_DelCommand(t *testing.T) {
	parser := NewParser(getLogger())

	tests := []struct {
		name    string
		input   string
		want    entity.CommandWithArguments
		wantErr bool
	}{
		{
			name:  "valid DEL command",
			input: "DEL key",
			want: entity.CommandWithArguments{
				Type:      entity.DelCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			wantErr: false,
		},
		{
			name:  "DEL command with leading/trailing whitespace",
			input: "  DEL key  ",
			want: entity.CommandWithArguments{
				Type:      entity.DelCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			wantErr: false,
		},
		{
			name:  "DEL command with special characters",
			input: "DEL key_123",
			want: entity.CommandWithArguments{
				Type:      entity.DelCommandType,
				Argument1: stringPtr("key_123"),
				Argument2: nil,
			},
			wantErr: false,
		},
		{
			name:    "DEL command missing key",
			input:   "DEL",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
		{
			name:    "DEL command with extra arguments",
			input:   "DEL key value",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
		{
			name:    "DEL command lowercase",
			input:   "del key",
			want:    entity.CommandWithArguments{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Type != tt.want.Type {
					t.Errorf("Parse() Type = %v, want %v", got.Type, tt.want.Type)
				}
				if got.Argument1 == nil || *got.Argument1 != *tt.want.Argument1 {
					t.Errorf("Parse() Argument1 = %v, want %v", got.Argument1, tt.want.Argument1)
				}
				if got.Argument2 != nil {
					t.Errorf("Parse() Argument2 = %v, want nil", got.Argument2)
				}
			}
		})
	}
}

func TestParser_Parse_InvalidCommands(t *testing.T) {
	parser := NewParser(getLogger())

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "too short command",
			input:   "SE",
			wantErr: true,
		},
		{
			name:    "single character",
			input:   "S",
			wantErr: true,
		},
		{
			name:    "unknown command",
			input:   "PUT key value",
			wantErr: true,
		},
		{
			name:    "unknown command starting with valid prefix",
			input:   "SETT key value",
			wantErr: true,
		},
		{
			name:    "only whitespace",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "command with spaces in key",
			input:   "SET key with spaces value",
			wantErr: true,
		},
		{
			name:    "command with spaces in value",
			input:   "SET key value with spaces",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParser_PipelineAction(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantErr    bool
		wantCmd    *entity.CommandWithArguments
		nextCalled bool
	}{
		{
			name:    "valid SET command",
			input:   "SET key value",
			wantErr: false,
			wantCmd: &entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: stringPtr("value"),
			},
			nextCalled: false,
		},
		{
			name:    "valid GET command",
			input:   "GET key",
			wantErr: false,
			wantCmd: &entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			nextCalled: false,
		},
		{
			name:       "invalid command",
			input:      "INVALID",
			wantErr:    true,
			wantCmd:    nil,
			nextCalled: false,
		},
		{
			name:    "valid command with next pipeline",
			input:   "DEL key",
			wantErr: false,
			wantCmd: &entity.CommandWithArguments{
				Type:      entity.DelCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			nextCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewParser(getLogger())
			ctx := &entity.Context{
				Input: tt.input,
			}

			if tt.nextCalled {
				mockNext := &mockPipeline{}
				parser.SetNext(mockNext)
				err := parser.PipelineAction(ctx)
				if (err != nil) != tt.wantErr {
					t.Errorf("PipelineAction() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if !tt.wantErr && !mockNext.called {
					t.Errorf("PipelineAction() next pipeline was not called")
				}
			} else {
				err := parser.PipelineAction(ctx)
				if (err != nil) != tt.wantErr {
					t.Errorf("PipelineAction() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
			}

			if !tt.wantErr {
				if ctx.Command == nil {
					t.Errorf("PipelineAction() Command is nil")
					return
				}
				if ctx.Command.Type != tt.wantCmd.Type {
					t.Errorf("PipelineAction() Command.Type = %v, want %v", ctx.Command.Type, tt.wantCmd.Type)
				}
				if tt.wantCmd.Argument1 != nil {
					if ctx.Command.Argument1 == nil || *ctx.Command.Argument1 != *tt.wantCmd.Argument1 {
						t.Errorf("PipelineAction() Command.Argument1 = %v, want %v", ctx.Command.Argument1, tt.wantCmd.Argument1)
					}
				}
				if tt.wantCmd.Argument2 != nil {
					if ctx.Command.Argument2 == nil || *ctx.Command.Argument2 != *tt.wantCmd.Argument2 {
						t.Errorf("PipelineAction() Command.Argument2 = %v, want %v", ctx.Command.Argument2, tt.wantCmd.Argument2)
					}
				}
			}
		})
	}
}

func TestParser_SetNext(t *testing.T) {
	parser := NewParser(getLogger())
	mockNext := &mockPipeline{}

	parser.SetNext(mockNext)

	ctx := &entity.Context{
		Input: "SET key value",
	}

	err := parser.PipelineAction(ctx)
	if err != nil {
		t.Errorf("PipelineAction() error = %v", err)
	}

	if !mockNext.called {
		t.Errorf("SetNext() next pipeline was not called")
	}
}

func stringPtr(s string) *string {
	return &s
}

type mockPipeline struct {
	called bool
}

func (m *mockPipeline) PipelineAction(ctx *entity.Context) error {
	m.called = true
	return nil
}

func (m *mockPipeline) SetNext(pipeline.Pipeline) {
}
