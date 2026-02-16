package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-inventory/concurrency"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/services"
)

type BlueInventoryController struct {
	Svc      *services.BlueInventoryService
	Executor *concurrency.Executor
}

func NewBlueInventoryController(svc *services.BlueInventoryService) *BlueInventoryController {
	return &BlueInventoryController{
		Svc:      svc,
		Executor: concurrency.NewExecutor(100),
	}
}
