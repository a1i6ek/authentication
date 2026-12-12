package users

import (
	"context"
	"net/http"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/a1i6ek/id/internal/http/respond"
	"github.com/a1i6ek/id/internal/http/validate"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/store"
)

var (
	identityAbsent         = respond.Define(http.StatusNotFound, "user_social_account_not_found", respond.Admin)
	noRoles                = respond.Define(http.StatusBadRequest, "user_roles_missing", respond.Admin)
	roleUnknown            = respond.Define(http.StatusBadRequest, "user_role_unknown", respond.Admin)
	roleNotHeld            = respond.Define(http.StatusNotFound, "user_role_not_held", respond.Admin)
	emailTaken             = respond.Define(http.StatusConflict, "user_email_taken", respond.Admin)
	passwordRequired       = respond.Define(http.StatusBadRequest, "user_password_required", respond.Admin)
	passwordTooShort       = respond.Define(http.StatusBadRequest, "user_password_too_short", respond.Admin)
	passwordTooLong        = respond.Define(http.StatusBadRequest, "user_password_too_long", respond.Admin)
	passwordBreached       = respond.Define(http.StatusBadRequest, "user_password_breached", respond.Admin)
	temporaryNeedsPassword = respond.Define(http.StatusBadRequest, "user_password_temporary_without_password", respond.Admin)
	fieldValueTaken        = respond.Define(http.StatusConflict, "user_field_value_taken", respond.Admin)
	contactRequired        = respond.Define(http.StatusBadRequest, "user_contact_required", respond.Admin)
	onlyWayIn              = respond.Define(http.StatusConflict, "user_social_account_only_way_in", respond.Admin)
	phoneInvalid           = respond.Define(http.StatusBadRequest, "user_phone_invalid", respond.Admin)
	phoneTaken             = respond.Define(http.StatusConflict, "user_phone_taken", respond.Admin)
	passwordNeedsEmail     = respond.Define(http.StatusBadRequest, "user_password_needs_email", respond.Admin)
	usernameInvalid        = respond.Define(http.StatusBadRequest, "user_username_invalid", respond.Admin)
	usernameTaken          = respond.Define(http.StatusConflict, "user_username_taken", respond.Admin)
)

const minPasswordLength = model.MinUserPasswordLength

func (r *userRequest) validate(creating bool) error {
	r.clean()

	if err := validate.Struct(r); err != nil {
		return err
	}

	if r.Username != "" {
		name, err := model.NormalizeUsername(r.Username)
		if err != nil {
			return usernameInvalid.With()
		}
		r.Username = name
	}

	if r.Phone != "" {
		phone, err := model.NormalizePhone(r.Phone)
		if err != nil {
			return phoneInvalid.With()
		}
		r.Phone = phone
	}

	// An account without an address signs in by a code sent to its number;
	// a password is only ever typed beside an address. One with neither
	// signs in through a social provider, which a new one cannot have yet
	// (build checks an existing one's).
	switch {
	case r.Email == "" && r.Phone == "" && creating:
		return contactRequired.With()
	case r.Email == "" && r.Password != "":
		return passwordNeedsEmail.With()
	case r.Password == "" && creating && r.Email != "":
		return passwordRequired.With()
	case r.Password != "" && utf8.RuneCountInString(r.Password) < minPasswordLength:
		return passwordTooShort.With("min", minPasswordLength)
	}

	return nil
}

func normalize(
	ctx context.Context,
	st *store.Store,
	fields []model.UserField,
	values map[string]any,
	self uuid.UUID,
) (map[string]any, error) {
	data := make(map[string]any, len(fields))

	for _, field := range fields {
		value, err := field.Normalize(values[field.Name])
		if err != nil {
			return nil, respond.Invalid(err.Error())
		}

		if value == nil {
			continue
		}

		if field.IsUnique {
			taken, err := st.FieldValueTaken(ctx, field.Name, value, self)
			if err != nil {
				return nil, err
			}

			if taken {
				return nil, fieldValueTaken.With("field", field.Name)
			}
		}

		data[field.Name] = value
	}

	return data, nil
}
