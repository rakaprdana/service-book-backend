package controllers

import (
	"net/http"
	commErr "service-book/common/errors"
	"service-book/common/responses"
	"service-book/domains/dto"
	"service-book/services"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type RepairJobController struct {
	service services.IServiceRegistry
}

type IRepairJobController interface {
	GetAllWithPagination(*gin.Context)
	GetAllWithoutPagination(*gin.Context)
	GetByUUID(*gin.Context)
	Create(*gin.Context)
	Update(*gin.Context)
	Delete(*gin.Context)
}

func NewRepairJobController(service services.IServiceRegistry) IRepairJobController {
	return &RepairJobController{
		service: service,
	}
}
func (r *RepairJobController) GetAllWithPagination(ctx *gin.Context) {
	var params dto.RepairJobRequestParam

	err := ctx.ShouldBindQuery(&params)
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})

		return
	}

	validate := validator.New()
	err = validate.Struct(params)
	if err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHTTPResp{
			Code:    http.StatusUnprocessableEntity,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     ctx,
		})
		return
	}
	result, err := r.service.GetRepairJob().GetAllWithPagination(ctx, &params)
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})

		return
	}

	responses.HttpResponse(responses.ParamHTTPResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  ctx,
	})
}

func (r *RepairJobController) GetAllWithoutPagination(ctx *gin.Context) {
	result, err := r.service.GetRepairJob().GetAllWithoutPagination(ctx)
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})

		return
	}

	responses.HttpResponse(responses.ParamHTTPResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  ctx,
	})
}

func (r *RepairJobController) GetByUUID(ctx *gin.Context) {
	result, err := r.service.GetRepairJob().GetByUUID(ctx, ctx.Param("uuid"))

	if err != nil {
		errMessage := http.StatusText(http.StatusNotFound)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHTTPResp{
			Code:    http.StatusNotFound,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     ctx,
		})
		return
	}
	responses.HttpResponse(responses.ParamHTTPResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  ctx,
	})
}

func (r *RepairJobController) Create(ctx *gin.Context) {
	req := &dto.RepairJobRequest{}
	err := ctx.ShouldBindWith(req, binding.FormMultipart)
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return
	}

	validate := validator.New()
	err = validate.Struct(req)
	if err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHTTPResp{
			Code:    http.StatusUnprocessableEntity,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     ctx,
		})
		return
	}

	result, err := r.service.GetRepairJob().Create(ctx, req)
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return
	}

	responses.HttpResponse(responses.ParamHTTPResp{
		Code: http.StatusOK,
		Err:  err,
		Data: result,
		Gin:  ctx,
	})
}

func (r *RepairJobController) Update(ctx *gin.Context) {
	req := &dto.UpdateRepairJobRequest{}

	err := ctx.ShouldBindWith(req, binding.FormMultipart)
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadGateway,
			Err:  err,
			Gin:  ctx,
		})
		return
	}

	req.UUID = ctx.Param("uuid")
	validate := validator.New()
	err = validate.Struct(req)
	if err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := commErr.ErrValidationResponse(err)
		responses.HttpResponse(responses.ParamHTTPResp{
			Code:    http.StatusUnprocessableEntity,
			Err:     err,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     ctx,
		})
		return
	}

	result, err := r.service.GetRepairJob().Update(ctx, ctx.Param("uuid"), req)
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})

		return
	}

	responses.HttpResponse(responses.ParamHTTPResp{
		Code: http.StatusOK,
		Data: result,
		Gin:  ctx,
	})
}

func (r *RepairJobController) Delete(ctx *gin.Context) {
	err := r.service.GetRepairJob().Delete(ctx, ctx.Param("uuid"))
	if err != nil {
		responses.HttpResponse(responses.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})

		return
	}

	responses.HttpResponse(responses.ParamHTTPResp{
		Code: http.StatusOK,
		Gin:  ctx,
	})
}
