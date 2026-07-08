package transaction

import "testing"

func TestValidate_Valid(t *testing.T) {
	tx := New("alice", "bob", 10)
	if err := tx.Validate(); err != nil {
		t.Fatalf("expected valid transaction, got error: %v", err)
	}
}

func TestValidate_NonPositiveAmount(t *testing.T) {
	cases := []float64{0, -1, -100}
	for _, amount := range cases {
		tx := New("alice", "bob", amount)
		if err := tx.Validate(); err == nil {
			t.Errorf("amount %.2f: expected validation error, got nil", amount)
		}
	}
}

func TestValidate_EmptySenderOrRecipient(t *testing.T) {
	if err := New("", "bob", 10).Validate(); err == nil {
		t.Error("expected error for empty sender")
	}
	if err := New("alice", "", 10).Validate(); err == nil {
		t.Error("expected error for empty recipient")
	}
}

func TestValidate_SelfTransfer(t *testing.T) {
	if err := New("alice", "alice", 10).Validate(); err == nil {
		t.Error("expected error when sender equals recipient")
	}
}