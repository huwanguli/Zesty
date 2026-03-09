package controller

import "zesty/model"

type _ResponseUsually struct {
	Code    ResCode `json:"code"`
	Message string  `json:"msg"`
}

type _ResponseLogin struct {
	Code    ResCode                `json:"code"`
	Message string                 `json:"msg"`
	Data    []*model.ApiUserDetail `json:"data"`
}
