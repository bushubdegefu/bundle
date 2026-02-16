package crons

import (
	blue_admin_repo "github.com/bushubdegefu/blue-bundle/blue-admin/repository"
	blue_admin_sch "github.com/bushubdegefu/blue-bundle/blue-admin/scheduler"
	blue_erp_repo "github.com/bushubdegefu/blue-bundle/blue-erp/repository"
	blue_erp_sch "github.com/bushubdegefu/blue-bundle/blue-erp/scheduler"
	blue_inventory_repo "github.com/bushubdegefu/blue-bundle/blue-inventory/repository"
	blue_inventory_sch "github.com/bushubdegefu/blue-bundle/blue-inventory/scheduler"
	blue_oms_repo "github.com/bushubdegefu/blue-bundle/blue-oms/repository"
	blue_oms_sch "github.com/bushubdegefu/blue-bundle/blue-oms/scheduler"
	"github.com/bushubdegefu/blue-bundle/configs"

	"github.com/robfig/cron/v3"
)

type ScheduledService struct {
	Cron                    *cron.Cron
	Cfg                     *configs.EnvConfig
	BlueAdminRepository     *blue_admin_repo.BlueAdminRepository
	BlueErpRepository       *blue_erp_repo.BlueErpRepository
	BlueInventoryRepository *blue_inventory_repo.BlueInventoryRepository
	BlueOmsRepository       *blue_oms_repo.BlueOmsRepository
}

func NewScheduledService(cron *cron.Cron, cfg *configs.EnvConfig,
	ba *blue_admin_repo.BlueAdminRepository,
	be *blue_erp_repo.BlueErpRepository,
	bi *blue_inventory_repo.BlueInventoryRepository,
	bo *blue_oms_repo.BlueOmsRepository,
) *ScheduledService {
	return &ScheduledService{
		Cron:                    cron,
		Cfg:                     cfg,
		BlueAdminRepository:     ba,
		BlueErpRepository:       be,
		BlueInventoryRepository: bi,
		BlueOmsRepository:       bo,
	}
}

func (s *ScheduledService) Start() {
	// Schedule BlueAdminTasks to run every minute
	_, err := s.Cron.AddFunc("@every 720m", s.BlueAdminTasks)
	if err != nil {
		panic("Failed to schedule BlueAdminTasks: " + err.Error())
	}
	// Schedule BlueErpTasks to run every minute
	_, err = s.Cron.AddFunc("@every 720m", s.BlueErpTasks)
	if err != nil {
		panic("Failed to schedule BlueErpTasks: " + err.Error())
	}
	// Schedule BlueInventoryTasks to run every minute
	_, err = s.Cron.AddFunc("@every 720m", s.BlueInventoryTasks)
	if err != nil {
		panic("Failed to schedule BlueInventoryTasks: " + err.Error())
	}
	// Schedule BlueOmsTasks to run every minute
	_, err = s.Cron.AddFunc("@every 720m", s.BlueOmsTasks)
	if err != nil {
		panic("Failed to schedule BlueOmsTasks: " + err.Error())
	}

	// Start the cron scheduler
	s.Cron.Start()
}
func (s *ScheduledService) BlueAdminTasks() {
	blue_admin_sch.BlueAdminLogClear()
}
func (s *ScheduledService) BlueErpTasks() {
	blue_erp_sch.BlueErpLogClear()
}
func (s *ScheduledService) BlueInventoryTasks() {
	blue_inventory_sch.BlueInventoryLogClear()
}
func (s *ScheduledService) BlueOmsTasks() {
	blue_oms_sch.BlueOmsLogClear()
}
