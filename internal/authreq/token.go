package authreq

import (
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/authentication/internal/model"
)

type Grant struct {
	App      *model.Application
	User     *model.User
	Scopes   []string
	Audience string
	Nonce    string
	AuthTime time.Time
	// methods are how the person signed in (model.AMR), "" for none.
	Methods  []string
	Session  *uuid.UUID
	CodeID   *uuid.UUID
	Replaces *model.RefreshToken
	// again is the refresh token a retry within the grace is given back:
	// the one that already replaced `replaces`.
	Again   string
	Refusal string

	// family is the refresh family the tokens belong to: the replaced
	// token's, or a new one when this grant starts one; nil for none.
	Family *uuid.UUID
}
