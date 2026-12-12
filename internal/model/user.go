package model

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type User struct {
	Base

	// Email and Phone are the ways the account signs in. Each is unique among
	// the accounts that have one. An account made by a social provider that
	// proved neither has none, and signs in through that provider alone
	// (SignsInOnlyThroughProviders).
	Email           string `gorm:"uniqueIndex:idx_users_email,where:email <> '';size:255;not null;default:'';check:chk_users_email_lower,email = lower(email)" json:"email"`
	IsEmailVerified bool   `gorm:"not null;default:false" json:"is_email_verified"`
	// Phone is in E.164 form (NormalizePhone), "" for none. A code sent to
	// it by Telegram or WhatsApp signs the account in.
	Phone           string `gorm:"uniqueIndex:idx_users_phone,where:phone <> '';size:20;not null;default:'';check:chk_users_phone_e164,phone = '' OR phone ~ '^\\+[1-9][0-9]{6,14}$'" json:"phone"`
	IsPhoneVerified bool   `gorm:"not null;default:false" json:"is_phone_verified"`
	// Username is a unique handle, shown and never signed in with. Every
	// account has one: store.CreateUser makes it from the address
	// (UsernameBase) where none is given.
	Username  string `gorm:"uniqueIndex:idx_users_username,where:username <> '';size:32;not null;default:'';check:chk_users_username,username ~ '^[a-z0-9][a-z0-9_.]{2,31}$'" json:"username"`
	FirstName string `gorm:"size:100;not null;default:''" json:"first_name"`
	LastName  string `gorm:"size:100;not null;default:''" json:"last_name"`
	IsActive  bool   `gorm:"not null" json:"is_active"`
	// IsBlocked freezes the account: an administrator blocked the user, who
	// cannot sign in, act or change anything until they are unblocked. Only
	// store.SetUserBlocked writes it.
	IsBlocked bool `gorm:"not null;default:false" json:"is_blocked"`

	PasswordHash string `gorm:"size:255;not null;default:''" json:"-"`
	// IsPasswordTemporary marks a password an administrator chose for the
	// user, which the user is expected to replace the next time they sign in.
	IsPasswordTemporary bool `gorm:"not null;default:false" json:"is_password_temporary"`
	// HasPassword tells the panel whether a password is set, without telling
	// it anything about the password.
	HasPassword bool `gorm:"-" json:"has_password"`

	// TwoStepEnabled tells the panel the user turned on two-step
	// verification, so an administrator can reset it for someone who lost
	// every factor.
	TwoStepEnabled bool `gorm:"-" json:"two_step_enabled"`

	// SocialAccounts are the providers this user signs in with, loaded from
	// social_identities.
	SocialAccounts []SocialAccount `gorm:"-" json:"social_accounts"`

	// LastLoginAt is when the user last signed in to an application.
	LastLoginAt *time.Time `json:"last_login_at"`

	// AgreementsAcceptedAt is when the user last accepted the organization's
	// terms and privacy policy, on the Agreements step.
	AgreementsAcceptedAt *time.Time `json:"agreements_accepted_at"`

	Data map[string]any `gorm:"type:jsonb;serializer:json" json:"data"`

	// Roles are the roles given to this user directly. What they add up to,
	// inheritance included, is RoleGraph.Effective.
	Roles []UserRole `gorm:"many2many:user_role_members;constraint:OnDelete:CASCADE" json:"roles"`
}

func (User) TableName() string {
	return "users"
}

// NormalizeEmail trims and lower-cases an address, so the unique index on
// users.email both finds users and stops "Ada@x" duplicating "ada@x".
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (u *User) BeforeSave(*gorm.DB) error {
	u.Email = NormalizeEmail(u.Email)
	return nil
}

// Identifier is what the account is known by in the activity log and on
// the panel: its address, its number when it has none, or its @username
// when it has neither.
func (u User) Identifier() string {
	switch {
	case u.Email != "":
		return u.Email
	case u.Phone != "":
		return u.Phone
	case u.Username != "":
		return "@" + u.Username
	default:
		return u.ID.String()
	}
}

// SignsInOnlyThroughProviders says the account has neither an address nor a
// number: it was made by a social provider that proved neither, and its
// connections to providers are its only ways in.
func (u User) SignsInOnlyThroughProviders() bool {
	return u.Email == "" && u.Phone == ""
}

// ContactProved says the account's way in has been proved by its owner: its
// address when it has one, otherwise its number. An account with neither
// has nothing anybody else could have typed for it: the provider it signs in
// through proves who it is each time. A login flow that requires a verified
// address is met only then.
func (u User) ContactProved() bool {
	switch {
	case u.Email != "":
		return u.IsEmailVerified
	case u.Phone != "":
		return u.IsPhoneVerified
	default:
		return true
	}
}

func (u *User) AfterFind(*gorm.DB) error {
	u.HasPassword = u.PasswordHash != ""
	return nil
}

func (u *User) SetPassword(password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	u.PasswordHash = hash
	u.HasPassword = true

	return nil
}

// CanSignIn says whether the user may sign in, and whether anything issued
// to them still speaks for them. Check this, never IsActive or IsBlocked
// alone.
func (u User) CanSignIn() bool {
	return u.Refusal() == ""
}

// Refusal is why the user may not sign in, for the activity log, or "".
func (u User) Refusal() string {
	switch {
	case u.IsBlocked:
		return "blocked"
	case !u.IsActive:
		return "inactive"
	default:
		return ""
	}
}

func (u User) FullName() string {
	switch {
	case u.FirstName != "" && u.LastName != "":
		return u.FirstName + " " + u.LastName
	case u.FirstName != "":
		return u.FirstName
	case u.LastName != "":
		return u.LastName
	default:
		return u.Identifier()
	}
}
