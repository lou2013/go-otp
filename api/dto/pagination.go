package dto

type PaginationRequest struct {
	Page   int64  `form:"page,default=1" validate:"gte=1"`
	Limit  int64  `form:"limit,default=10" validate:"gte=1,lte=100"`
	Search string `form:"q" validate:"lte=100"`
}
