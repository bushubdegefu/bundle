package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/concurrency"
	"github.com/bushubdegefu/blue-bundle/blue-admin/services"
)

type BlueAdminController struct {
	Svc      *services.BlueAdminService
	Executor *concurrency.Executor
}

func NewBlueAdminController(svc *services.BlueAdminService) *BlueAdminController {
	return &BlueAdminController{
		Svc:      svc,
		Executor: concurrency.NewExecutor(100),
	}
}
