package models

import (
	"github.com/goravel/framework/database/orm"
)

type CourseCategory struct {
	orm.Model
	orm.SoftDeletes
	Uuid        string                   `gorm:"column:uuid" json:"uuid"`
	OrderWeight int                      `gorm:"column:order_weight" json:"order_weight"`
	Contents    []*CourseCategoryContent `gorm:"foreignKey:CourseCategoryId" json:"contents"`
}

func (r *CourseCategory) TableName() string {
	return "course_categories"
}
