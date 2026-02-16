package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-erp/concurrency"
	"github.com/bushubdegefu/blue-bundle/blue-erp/services"
)

type BlueErpController struct {
	Svc      *services.BlueErpService
	Executor *concurrency.Executor
}

func NewBlueErpController(svc *services.BlueErpService) *BlueErpController {
	return &BlueErpController{
		Svc:      svc,
		Executor: concurrency.NewExecutor(100),
	}
}
