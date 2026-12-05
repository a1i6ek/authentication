package store

import (
	"context"
	"testing"

	"github.com/a1i6ek/authentication/internal/database/databasetest"
	"github.com/a1i6ek/authentication/internal/model"
)

// The organisation and the mail server follow the configuration at every
// start until an administrator saves them in the panel; seeding never counts
// as that save, and after it the panel's values stand.
func TestLiveConfigurationDecidesSettingsUntilThePanelSavesThem(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := New(db)
	ctx := context.Background()

	named := func(name string) func(*model.Organization) error {
		return func(organization *model.Organization) error {
			organization.Name = name
			return nil
		}
	}
	hosted := func(host string) func(*model.MailSettings) error {
		return func(settings *model.MailSettings) error {
			settings.IsEnabled = true
			settings.Host = host
			return nil
		}
	}

	tests := []struct {
		name   string
		seed   func(value string) (bool, error)
		panel  func(value string) error
		stored func() (string, model.Base)
	}{
		{
			name: "the organization",
			seed: func(value string) (bool, error) { return st.SeedOrganization(ctx, named(value)) },
			panel: func(value string) error {
				_, err := st.UpdateOrganization(ctx, func(organization *model.Organization) (bool, error) {
					return true, named(value)(organization)
				})
				return err
			},
			stored: func() (string, model.Base) {
				organization, err := st.Organization(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return organization.Name, organization.Base
			},
		},
		{
			name: "the mail settings",
			seed: func(value string) (bool, error) { return st.SeedMailSettings(ctx, hosted(value)) },
			panel: func(value string) error {
				_, err := st.UpdateMailSettings(ctx, func(settings *model.MailSettings) (bool, error) {
					return true, hosted(value)(settings)
				})
				return err
			},
			stored: func() (string, model.Base) {
				settings, err := st.MailSettings(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return settings.Host, settings.Base
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, value := range []string{"first.example", "second.example"} {
				decides, err := tt.seed(value)
				if err != nil {
					t.Fatal(err)
				}
				got, base := tt.stored()
				if !decides || got != value {
					t.Errorf("seeding %q while unsaved: decides %v, stored %q", value, decides, got)
				}
				if base.Saved() {
					t.Errorf("seeding %q marked the row saved, so the next start would ignore the configuration", value)
				}
			}

			if err := tt.panel("panel.example"); err != nil {
				t.Fatal(err)
			}
			if _, base := tt.stored(); !base.Saved() {
				t.Fatal("a save in the panel did not mark the row saved")
			}

			decides, err := tt.seed("third.example")
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := tt.stored(); decides || got != "panel.example" {
				t.Errorf("seeding after a save in the panel: decides %v, stored %q, want the panel's", decides, got)
			}
		})
	}
}
