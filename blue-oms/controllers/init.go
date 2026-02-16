package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/concurrency"
	"github.com/bushubdegefu/blue-bundle/blue-oms/services"
)

type BlueOmsController struct {
	Svc      *services.BlueOmsService
	Executor *concurrency.Executor
}

func NewBlueOmsController(svc *services.BlueOmsService) *BlueOmsController {
	return &BlueOmsController{
		Svc:      svc,
		Executor: concurrency.NewExecutor(100),
	}
}
