package postgres

import (
	"errors"
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func TestUniqueViolationConstraint(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		wantConstraint string
		wantOK         bool
	}{
		{
			name:           "unique violation on email",
			err:            &pq.Error{Code: "23505", Constraint: "users_email_key"},
			wantConstraint: "users_email_key",
			wantOK:         true,
		},
		{
			name:           "unique violation on username",
			err:            &pq.Error{Code: "23505", Constraint: "users_username_key"},
			wantConstraint: "users_username_key",
			wantOK:         true,
		},
		{
			name:           "generic non-pq error",
			err:            errors.New("db down"),
			wantConstraint: "",
			wantOK:         false,
		},
		{
			name:           "different pq error code (foreign key violation)",
			err:            &pq.Error{Code: "23503", Constraint: "some_fk"},
			wantConstraint: "",
			wantOK:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			constraint, ok := uniqueViolationConstraint(tt.err)
			assert.Equal(t, tt.wantConstraint, constraint)
			assert.Equal(t, tt.wantOK, ok)
		})
	}
}
