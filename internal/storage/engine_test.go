package storage

import (
	"errors"
	"go.uber.org/zap"
	"inmemorydb/internal/entity"
	"inmemorydb/internal/pipeline"
	"testing"
)

func getLogger() *zap.Logger {
	logger := zap.NewNop()
	return logger
}

func TestEngine_PipelineAction_SetCommand(t *testing.T) {
	tests := []struct {
		name    string
		command *entity.CommandWithArguments
		wantErr bool
	}{
		{
			name: "valid SET command",
			command: &entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: stringPtr("value"),
			},
			wantErr: false,
		},
		{
			name: "SET command with empty key",
			command: &entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr(""),
				Argument2: stringPtr("value"),
			},
			wantErr: false,
		},
		{
			name: "SET command with empty value",
			command: &entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: stringPtr(""),
			},
			wantErr: false,
		},
		{
			name: "SET command missing Argument1",
			command: &entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: nil,
				Argument2: stringPtr("value"),
			},
			wantErr: true,
		},
		{
			name: "SET command missing Argument2",
			command: &entity.CommandWithArguments{
				Type:      entity.SetCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := &mockStorage{
				store: make(map[string]string),
			}
			engine := NewEngine(mockStorage, getLogger())

			ctx := &entity.Context{
				Command: tt.command,
			}

			err := engine.PipelineAction(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("PipelineAction() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if !mockStorage.setCalled {
					t.Errorf("PipelineAction() Set was not called")
				}
				if tt.command.Argument1 != nil && tt.command.Argument2 != nil {
					val, ok := mockStorage.store[*tt.command.Argument1]
					if !ok {
						t.Errorf("PipelineAction() key was not set in storage")
					}
					if val != *tt.command.Argument2 {
						t.Errorf("PipelineAction() stored value = %v, want %v", val, *tt.command.Argument2)
					}
				}
			}
		})
	}
}

func TestEngine_PipelineAction_GetCommand(t *testing.T) {
	tests := []struct {
		name         string
		command      *entity.CommandWithArguments
		storageValue string
		storageErr   error
		wantErr      bool
		wantResult   string
	}{
		{
			name: "valid GET command",
			command: &entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			storageValue: "value",
			storageErr:   nil,
			wantErr:      false,
			wantResult:   "value",
		},
		{
			name: "GET command with missing key",
			command: &entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: stringPtr("nonexistent"),
				Argument2: nil,
			},
			storageValue: "",
			storageErr:   errors.New("key not found"),
			wantErr:      true,
			wantResult:   "",
		},
		{
			name: "GET command missing Argument1",
			command: &entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: nil,
				Argument2: nil,
			},
			storageValue: "",
			storageErr:   nil,
			wantErr:      true,
			wantResult:   "",
		},
		{
			name: "GET command with empty key",
			command: &entity.CommandWithArguments{
				Type:      entity.GetCommandType,
				Argument1: stringPtr(""),
				Argument2: nil,
			},
			storageValue: "",
			storageErr:   errors.New("key not found"),
			wantErr:      true,
			wantResult:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := &mockStorage{
				store:    make(map[string]string),
				getValue: tt.storageValue,
				getError: tt.storageErr,
			}
			if tt.storageValue != "" && tt.storageErr == nil {
				mockStorage.store[*tt.command.Argument1] = tt.storageValue
			}
			engine := NewEngine(mockStorage, getLogger())

			ctx := &entity.Context{
				Command: tt.command,
			}

			err := engine.PipelineAction(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("PipelineAction() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if !mockStorage.getCalled {
					t.Errorf("PipelineAction() Get was not called")
				}
				if ctx.Result != tt.wantResult {
					t.Errorf("PipelineAction() Result = %v, want %v", ctx.Result, tt.wantResult)
				}
			}
		})
	}
}

func TestEngine_PipelineAction_DelCommand(t *testing.T) {
	tests := []struct {
		name    string
		command *entity.CommandWithArguments
		wantErr bool
	}{
		{
			name: "valid DEL command",
			command: &entity.CommandWithArguments{
				Type:      entity.DelCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			wantErr: false,
		},
		{
			name: "DEL command missing Argument1",
			command: &entity.CommandWithArguments{
				Type:      entity.DelCommandType,
				Argument1: nil,
				Argument2: nil,
			},
			wantErr: true,
		},
		{
			name: "DEL command with empty key",
			command: &entity.CommandWithArguments{
				Type:      entity.DelCommandType,
				Argument1: stringPtr(""),
				Argument2: nil,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := &mockStorage{
				store: make(map[string]string),
			}
			if tt.command.Argument1 != nil {
				mockStorage.store[*tt.command.Argument1] = "value"
			}
			engine := NewEngine(mockStorage, getLogger())

			ctx := &entity.Context{
				Command: tt.command,
			}

			err := engine.PipelineAction(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("PipelineAction() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if !mockStorage.deleteCalled {
					t.Errorf("PipelineAction() Delete was not called")
				}
			}
		})
	}
}

func TestEngine_PipelineAction_InvalidCommands(t *testing.T) {
	tests := []struct {
		name    string
		command *entity.CommandWithArguments
		wantErr bool
	}{
		{
			name:    "nil command",
			command: nil,
			wantErr: true,
		},
		{
			name: "unknown command type",
			command: &entity.CommandWithArguments{
				Type:      entity.UnknownCommandType,
				Argument1: stringPtr("key"),
				Argument2: nil,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := &mockStorage{
				store: make(map[string]string),
			}
			engine := NewEngine(mockStorage, getLogger())

			ctx := &entity.Context{
				Command: tt.command,
			}

			err := engine.PipelineAction(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("PipelineAction() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEngine_PipelineAction_WithNextPipeline(t *testing.T) {
	mockStorage := &mockStorage{
		store: make(map[string]string),
	}
	engine := NewEngine(mockStorage, getLogger())
	mockNext := &mockPipeline{}
	engine.SetNext(mockNext)

	ctx := &entity.Context{
		Command: &entity.CommandWithArguments{
			Type:      entity.SetCommandType,
			Argument1: stringPtr("key"),
			Argument2: stringPtr("value"),
		},
	}

	err := engine.PipelineAction(ctx)
	if err != nil {
		t.Errorf("PipelineAction() error = %v", err)
	}
}

func TestEngine_SetNext(t *testing.T) {
	engine := NewEngine(&mockStorage{store: make(map[string]string)}, getLogger())
	mockNext := &mockPipeline{}

	engine.SetNext(mockNext)

	if engine.next == nil {
		t.Errorf("SetNext() next pipeline was not set")
	}
}

func stringPtr(s string) *string {
	return &s
}

type mockStorage struct {
	store        map[string]string
	setCalled    bool
	getCalled    bool
	deleteCalled bool
	getValue     string
	getError     error
}

func (m *mockStorage) Set(key string, value string) error {
	m.setCalled = true
	m.store[key] = value
	return nil
}

func (m *mockStorage) Get(key string) (string, error) {
	m.getCalled = true
	if m.getError != nil {
		return "", m.getError
	}
	if m.getValue != "" {
		val, ok := m.store[key]
		if !ok && m.getError == nil {
			return "", errors.New("key not found")
		}
		return val, nil
	}
	val, ok := m.store[key]
	if !ok {
		return "", errors.New("key not found")
	}
	return val, nil
}

func (m *mockStorage) Delete(key string) error {
	m.deleteCalled = true
	delete(m.store, key)
	return nil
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
