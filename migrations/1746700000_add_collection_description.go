package migrations

import (
	"github.com/pocketbase/pocketbase/core"
)

func init() {
	core.SystemMigrations.Register(func(txApp core.App) error {
		_, err := txApp.DB().NewQuery(`
			ALTER TABLE {{_collections}} ADD COLUMN [[description]] TEXT DEFAULT '';
		`).Execute()

		return err
	}, func(txApp core.App) error {
		_, err := txApp.DB().NewQuery(`
			ALTER TABLE {{_collections}} DROP COLUMN [[description]];
		`).Execute()

		return err
	})
}
