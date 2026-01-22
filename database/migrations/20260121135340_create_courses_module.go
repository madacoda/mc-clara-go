package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type M20260121135340CreateCoursesModule struct{}

// Signature The unique signature for the migration.
func (r *M20260121135340CreateCoursesModule) Signature() string {
	return "20260121135340_create_courses_module"
}

// Up Run the migrations.
func (r *M20260121135340CreateCoursesModule) Up() error {
	if !facades.Schema().HasTable("course_categories") {
		facades.Schema().Create("course_categories", func(table schema.Blueprint) {
			table.ID()
			table.Uuid("uuid")
			table.Integer("order_weight").Default(1)
			table.TimestampsTz()
			table.SoftDeletesTz()

			table.Index("order_weight")
		})
	}

	if !facades.Schema().HasTable("course_category_contents") {
		facades.Schema().Create("course_category_contents", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("course_category_id")
			table.String("key")
			table.LongText("value")
			table.TimestampsTz()

			table.Index("course_category_id")
		})
	}

	if !facades.Schema().HasTable("course_tags") {
		facades.Schema().Create("course_tags", func(table schema.Blueprint) {
			table.ID()
			table.Uuid("uuid")
			table.Integer("order_weight").Default(1)
			table.TimestampsTz()
			table.SoftDeletesTz()

			table.Index("order_weight")
		})
	}

	if !facades.Schema().HasTable("course_tag_contents") {
		facades.Schema().Create("course_tag_contents", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("course_tag_id")
			table.String("key")
			table.LongText("value")
			table.TimestampsTz()
			table.SoftDeletesTz()

			table.Index("course_tag_id")
		})
	}

	if !facades.Schema().HasTable("courses") {
		facades.Schema().Create("courses", func(table schema.Blueprint) {
			table.ID()
			table.Uuid("uuid")
			table.UnsignedBigInteger("author_id")
			table.UnsignedBigInteger("course_category_id")
			table.Integer("order_weight").Default(1)
			table.String("status").Default("draft")
			table.TimestampTz("published_at").Nullable()
			table.TimestampsTz()
			table.SoftDeletesTz()

			table.Index("author_id")
			table.Index("course_category_id")
			table.Index("order_weight")
		})
	}

	if !facades.Schema().HasTable("course_contents") {
		facades.Schema().Create("course_contents", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("course_id")
			table.String("key")
			table.LongText("value")
			table.TimestampsTz()

			table.Index("course_id")
		})
	}

	if !facades.Schema().HasTable("course_tags") {
		facades.Schema().Create("course_tags", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("course_id")
			table.UnsignedBigInteger("course_tag_id")
			table.TimestampsTz()

			table.Index("course_id")
			table.Index("course_tag_id")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260121135340CreateCoursesModule) Down() error {
	facades.Schema().DropIfExists("course_tags")
	facades.Schema().DropIfExists("course_tag_contents")
	facades.Schema().DropIfExists("courses")
	facades.Schema().DropIfExists("course_contents")
	facades.Schema().DropIfExists("course_category_contents")
	facades.Schema().DropIfExists("course_categories")
	return nil
}
