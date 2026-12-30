package postgres

import (
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database/schema"
	"github.com/gonotelm-lab/gonotelm/pkg/uuid"
	. "github.com/smartystreets/goconvey/convey"
)

func TestSourceSearchStoreCRUD(t *testing.T) {
	Convey("SourceSearchStore create get update delete", t, func() {
		store := testSourceSearchStore
		ctx := t.Context()
		userId := valobj.NewUid()
		notebookId := database.Id(uuid.NewV7())
		t.Cleanup(func() {
			_ = store.Delete(ctx, userId, notebookId)
		})

		now := nowMilli()
		So(store.Create(ctx, &schema.SourceSearch{
			UserId:     userId,
			NotebookId: notebookId,
			SourceType: "web",
			Kind:       "fast",
			Query:      "golang gorm",
			Result:     []byte(`{"items":["a"]}`),
			Status:     "success",
			CreatedAt:  now,
			UpdatedAt:  now,
		}), ShouldBeNil)

		got, err := store.Get(ctx, userId, notebookId)
		So(err, ShouldBeNil)
		So(got.SourceType, ShouldEqual, "web")
		So(got.Kind, ShouldEqual, "fast")
		So(got.Query, ShouldEqual, "golang gorm")
		So(string(got.Result), ShouldEqual, `{"items":["a"]}`)
		So(got.Status, ShouldEqual, "success")
		So(got.CreatedAt, ShouldEqual, now)
		So(got.UpdatedAt, ShouldEqual, now)

		So(store.Update(ctx, &schema.SourceSearch{
			UserId:     userId,
			NotebookId: notebookId,
			SourceType: "docs",
			Kind:       "deep",
			Query:      "golang gorm query",
			Result:     []byte(`{"items":["b"]}`),
			Status:     "failed",
			UpdatedAt:  now + 1000,
		}), ShouldBeNil)

		got, err = store.Get(ctx, userId, notebookId)
		So(err, ShouldBeNil)
		So(got.SourceType, ShouldEqual, "docs")
		So(got.Kind, ShouldEqual, "deep")
		So(got.Query, ShouldEqual, "golang gorm query")
		So(string(got.Result), ShouldEqual, `{"items":["b"]}`)
		So(got.Status, ShouldEqual, "failed")
		So(got.CreatedAt, ShouldEqual, now)
		So(got.UpdatedAt, ShouldEqual, now+1000)

		So(store.Delete(ctx, userId, notebookId), ShouldBeNil)
		So(store.Delete(ctx, userId, notebookId), ShouldBeNil) // idempotent

		_, err = store.Get(ctx, userId, notebookId)
		So(err, ShouldNotBeNil)
	})
}
