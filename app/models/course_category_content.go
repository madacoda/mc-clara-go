package models

import (
	"github.com/goravel/framework/database/orm"
)

type CourseCategoryContent struct {
	orm.Model
	CourseCategoryId uint   `gorm:"column:course_category_id" json:"course_category_id"`
	Key              string `gorm:"column:key" json:"key"`
	Value            string `gorm:"column:value" json:"value"`
}

func (r *CourseCategoryContent) TableName() string {
	return "course_category_contents"
}
