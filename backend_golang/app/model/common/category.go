package common

import "beesoft.ink/application/charge/app/model"

type Category struct {
	model.Model
	Type   uint   `json:"type"`
	Number uint   `json:"number"`
	Title  string `json:"title"`
	Remark string `json:"remark"`
}
type CategoryListReq struct {
	model.Pagination
	model.Sorting
	Type int `json:"type" query:"type" default:"1"`
}
