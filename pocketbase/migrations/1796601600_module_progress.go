package migrations

import (
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

const (
	progressCollection = "module_progress"
	legacyCollection   = "modules"
	progressIndex      = "idx_module_progress_user_module"
)

func init() {
	m.Register(migrateModuleProgress, renameModuleProgressBack)
}

func migrateModuleProgress(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}

	progress, err := app.FindCollectionByNameOrId(legacyCollection)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if progress == nil || !isLegacyProgress(progress, users.Id) {
		progress = core.NewBaseCollection(progressCollection)
		progress.Fields.Add(
			&core.RelationField{
				Name:          "user_id",
				CollectionId:  users.Id,
				MaxSelect:     1,
				Required:      true,
				CascadeDelete: true,
			},
			&core.JSONField{Name: "content", Required: true},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
	} else {
		// Keep the collection ID and existing progress records.
		progress.Name = progressCollection
	}

	const signedInUser = `@request.auth.collectionName = "users" && @request.auth.id != ""`
	const ownerRule = signedInUser + ` && user_id = @request.auth.id`
	progress.ListRule = types.Pointer(ownerRule)
	progress.ViewRule = types.Pointer(ownerRule)
	progress.CreateRule = types.Pointer(signedInUser + ` && @request.body.user_id = @request.auth.id && @request.body.content.moduleId != null && @request.body.content.moduleId != ""`)
	progress.UpdateRule = types.Pointer(ownerRule + ` && @request.body.user_id:changed = false && (@request.body.content:isset = false || @request.body.content.moduleId = content.moduleId)`)
	progress.DeleteRule = nil
	progress.AddIndex(progressIndex, true, `user_id, json_extract(content, '$.moduleId')`, "")
	return app.Save(progress)
}

func isLegacyProgress(collection *core.Collection, usersID string) bool {
	owner, hasOwner := collection.Fields.GetByName("user_id").(*core.RelationField)
	_, hasContent := collection.Fields.GetByName("content").(*core.JSONField)
	return collection.IsBase() && hasOwner && owner.CollectionId == usersID && owner.MaxSelect <= 1 && hasContent
}

func renameModuleProgressBack(app core.App) error {
	progress, err := app.FindCollectionByNameOrId(progressCollection)
	if err != nil {
		return err
	}
	progress.RemoveIndex(progressIndex)
	progress.Name = legacyCollection
	return app.Save(progress)
}
