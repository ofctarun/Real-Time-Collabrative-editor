package ot

import (
	"testing"
)

func TestTransform(t *testing.T) {
	tests := []struct {
		name      string
		newOp     Operation
		appliedOp Operation
		expected  Operation
	}{
		{
			name:      "Insert vs Insert (new after applied)",
			newOp:     Operation{Type: Insert, Position: 5, Text: "B"},
			appliedOp: Operation{Type: Insert, Position: 0, Text: "A"},
			expected:  Operation{Type: Insert, Position: 6, Text: "B"},
		},
		{
			name:      "Insert vs Insert (new before applied)",
			newOp:     Operation{Type: Insert, Position: 0, Text: "B"},
			appliedOp: Operation{Type: Insert, Position: 5, Text: "A"},
			expected:  Operation{Type: Insert, Position: 0, Text: "B"},
		},
		{
			name:      "Insert vs Insert (same position)",
			newOp:     Operation{Type: Insert, Position: 0, Text: "B"},
			appliedOp: Operation{Type: Insert, Position: 0, Text: "A"}, // Applied wins, B shifts?
			expected:  Operation{Type: Insert, Position: 1, Text: "B"},
		},
        // Delete vs Insert
        {
            name: "Delete vs Insert (Delete after)",
            newOp: Operation{Type: Delete, Position: 5, Length: 1},
            appliedOp: Operation{Type: Insert, Position: 0, Text: "A"},
            expected: Operation{Type: Delete, Position: 6, Length: 1},
        },
        // Insert vs Delete
        {
            name: "Insert vs Delete (Insert after)",
            newOp: Operation{Type: Insert, Position: 5, Text: "B"},
            appliedOp: Operation{Type: Delete, Position: 0, Length: 1},
            expected: Operation{Type: Insert, Position: 4, Text: "B"},
        },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Transform(tt.newOp, tt.appliedOp)
			if err != nil {
				t.Errorf("Transform() error = %v", err)
				return
			}
			if got != tt.expected {
				t.Errorf("Transform() = %v, want %v", got, tt.expected)
			}
		})
	}
}
