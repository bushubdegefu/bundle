package manager

import (
	"context"
	"fmt"
	blue_admin "github.com/bushubdegefu/blue-bundle/blue-admin"
	blue_admin_ctrl "github.com/bushubdegefu/blue-bundle/blue-admin/controllers"
	blue_admin_repo "github.com/bushubdegefu/blue-bundle/blue-admin/repository"
	blue_admin_svc "github.com/bushubdegefu/blue-bundle/blue-admin/services"
	blue_erp "github.com/bushubdegefu/blue-bundle/blue-erp"
	blue_erp_ctrl "github.com/bushubdegefu/blue-bundle/blue-erp/controllers"
	blue_erp_repo "github.com/bushubdegefu/blue-bundle/blue-erp/repository"
	blue_erp_svc "github.com/bushubdegefu/blue-bundle/blue-erp/services"
	blue_inventory "github.com/bushubdegefu/blue-bundle/blue-inventory"
	blue_inventory_ctrl "github.com/bushubdegefu/blue-bundle/blue-inventory/controllers"
	blue_inventory_repo "github.com/bushubdegefu/blue-bundle/blue-inventory/repository"
	blue_inventory_svc "github.com/bushubdegefu/blue-bundle/blue-inventory/services"
	blue_oms "github.com/bushubdegefu/blue-bundle/blue-oms"
	blue_oms_ctrl "github.com/bushubdegefu/blue-bundle/blue-oms/controllers"
	blue_oms_repo "github.com/bushubdegefu/blue-bundle/blue-oms/repository"
	blue_oms_svc "github.com/bushubdegefu/blue-bundle/blue-oms/services"
	"log"
	"net/http"
	_ "net/http/pprof"
	"strconv"
	"time"

	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/crons"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
	"github.com/bushubdegefu/blue-bundle/observe"

	"github.com/Flussen/swagger-fiber-v3"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/idempotency"
	//"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/pprof"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/robfig/cron/v3"
	"github.com/spf13/cobra"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.uber.org/dig"
)

var (
	app_otel string
	app_tls  string

	echocli = &cobra.Command{
		Use:   "run",
		Short: "Run Development server",
		Long:  "Run development server",
		Run: func(cmd *cobra.Command, args []string) {
			container := buildContainer()
			err := container.Invoke(func(deps struct {
				dig.In
				App               *fiber.App
				Cfg               *configs.EnvConfig
				Logger            *logs.Logger
				BlueAdminCtrl     *blue_admin_ctrl.BlueAdminController         `name:"blue_admin_controller"`
				BlueErpCtrl       *blue_erp_ctrl.BlueErpController             `name:"blue_erp_controller"`
				BlueInventoryCtrl *blue_inventory_ctrl.BlueInventoryController `name:"blue_inventory_controller"`
				BlueOmsCtrl       *blue_oms_ctrl.BlueOmsController             `name:"blue_oms_controller"`
				Scheduler         *crons.ScheduledService
			}) {
				// Register routes with their respective controllers
				blue_admin.SetupRoutes(deps.App, deps.BlueAdminCtrl)
				blue_erp.SetupRoutes(deps.App, deps.BlueErpCtrl)
				blue_inventory.SetupRoutes(deps.App, deps.BlueInventoryCtrl)
				blue_oms.SetupRoutes(deps.App, deps.BlueOmsCtrl)

				/// starting shceduled tasks
				if !fiber.IsChild() {
					go func() {
						log.Println(http.ListenAndServe("localhost:6060", nil))
					}()
					deps.Scheduler.Start()
				}

				// starting server
				go startServer(deps.App, deps.Cfg, deps.Logger)

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				waitForShutdown(deps.App, ctx, deps.Logger)

				defer deps.Logger.Sync()
			})
			if err != nil {
				fmt.Printf("Error starting application: %v", err)
			}
		},
	}
)

// ----------------- Fiber App Setup -----------------
func NewFiberApp(cfg *configs.EnvConfig, logger *logs.Logger, appTracer oteltrace.Tracer, prom *prometheus.Registry) *fiber.App {
	// App config for throughput: body limit and read buffer from env (values in KB if < 4096)
	bodyLimit := 4 * 1024 * 1024 // 4MB default
	if v, err := strconv.Atoi(cfg.GetOrDefault("BODY_LIMIT", "0")); err == nil && v > 0 {
		if v < 4096 {
			bodyLimit = v * 1024
		} else {
			bodyLimit = v
		}
	}
	readBufferSize := 4096
	if v, err := strconv.Atoi(cfg.GetOrDefault("READ_BUFFER_SIZE", "0")); err == nil && v > 0 {
		if v < 4096 {
			readBufferSize = v * 1024
		} else {
			readBufferSize = v
		}
	}
	writeBufferSize := 4096
	if v, err := strconv.Atoi(cfg.GetOrDefault("WRITE_BUFFER_SIZE", "0")); err == nil && v > 0 {
		if v < 4096 {
			writeBufferSize = v * 1024
		} else {
			writeBufferSize = v
		}
	}
	app := fiber.New(fiber.Config{
		BodyLimit:       bodyLimit,
		ReadBufferSize:  readBufferSize,
		WriteBufferSize: writeBufferSize,
	})

	// pprof: disable (PPROF_ENABLED=false) for max throughput when benchmarking 150K+ RPS
	if cfg.GetOrDefault("PPROF_ENABLED", "true") == "true" {
		app.Use(pprof.New())
	}

	// Recovery middleware to catch panics
	app.Use(recover.New())
	app.Use(FullChainMiddleware(appTracer))
	app.Use(FiberZapLogger(logger))

	// adaptive Rate limiter(tweak your app based on your db pooling and server setting to find you sweet spot)
	limiter := NewAdaptiveLimiter(5, 23, 5000*time.Microsecond, false)
	app.Use(limiter.Handle)

	// idempotency middleware
	app.Use(idempotency.New())

	//If fiber default Rate limiting(uncomment the below and comment the above)
	//rateLimit, _ := strconv.ParseFloat(cfg.GetOrDefault("RATE_LIMIT_PER_SECOND", "50000"), 64)
	//app.Use(limiter.New(limiter.Config{
	//	Max:        int(rateLimit),
	//	Expiration: time.Second,
	//}))

	// Prometheus metrics
	observe.InitProm(prom, cfg)
	app.Use(observe.HTTPMetricsMiddleware(cfg))

	// Open API Documentation
	//  blue-admin Swagger Docs
	app.Get("/blue_admin/docs/doc.json", static.New("./blue-admin/docs/swagger.json"))
	// Serve blue_admin docs
	app.Get("/blue_admin/docs/*", swagger.New(swagger.Config{
		URL: "/blue_admin/docs/doc.json", // Match the served JSON file
		// Optional: UI Customizations
		DeepLinking:  false,
		DocExpansion: "none",
	}))
	//  blue-erp Swagger Docs
	app.Get("/blue_erp/docs/doc.json", static.New("./blue-erp/docs/swagger.json"))
	// Serve blue_erp docs
	app.Get("/blue_erp/docs/*", swagger.New(swagger.Config{
		URL: "/blue_erp/docs/doc.json", // Match the served JSON file
		// Optional: UI Customizations
		DeepLinking:  false,
		DocExpansion: "none",
	}))
	//  blue-inventory Swagger Docs
	app.Get("/blue_inventory/docs/doc.json", static.New("./blue-inventory/docs/swagger.json"))
	// Serve blue_inventory docs
	app.Get("/blue_inventory/docs/*", swagger.New(swagger.Config{
		URL: "/blue_inventory/docs/doc.json", // Match the served JSON file
		// Optional: UI Customizations
		DeepLinking:  false,
		DocExpansion: "none",
	}))
	//  blue-oms Swagger Docs
	app.Get("/blue_oms/docs/doc.json", static.New("./blue-oms/docs/swagger.json"))
	// Serve blue_oms docs
	app.Get("/blue_oms/docs/*", swagger.New(swagger.Config{
		URL: "/blue_oms/docs/doc.json", // Match the served JSON file
		// Optional: UI Customizations
		DeepLinking:  false,
		DocExpansion: "none",
	}))
	app.Get("/adm/*", static.New("./dist/sso_admin_ui"))

	app.Get("/admin/*", func(ctx fiber.Ctx) error {
		return ctx.SendFile("./dist/sso_admin_ui/index.html")
	}).Name("Admin_UI")

	app.Get("/health", func(c fiber.Ctx) error {
		c.Set("X-Service", "api")
		return c.SendString("OK")
	})

	//// fiber native monitoring metrics endpoint
	//app.Get("/lmetrics", monitor.New(monitor.Config{Title: "goBlue Metrics Page"})).Name("custom_metrics_route")

	return app
}

func waitForShutdown(app *fiber.App, ctx context.Context, logger *logs.Logger) {
	<-ctx.Done()
	logger.Info("Gracefully shutting down...")
	if err := app.Shutdown(); err != nil {
		logger.Error("Error during server shutdown:", err)
	}
	logger.Info("Shutdown complete.")
}

func startServer(app *fiber.App, cfg *configs.EnvConfig, logger *logs.Logger) {
	addr := ":" + cfg.Get("HTTP_PORT")
	enablePrefork := cfg.GetOrDefault("PREFORK", "false") == "true"
	if enablePrefork {
		logger.Info("Prefork enabled for high RPS")
	}
	if cfg.GetOrDefault("APP_TLS", "off") == "on" {
		logger.Fatal("TLS start not implemented")
	} else {
		logger.Info("Starting server on", "addr", addr)
		if err := app.Listen(addr, fiber.ListenConfig{
			EnablePrefork: enablePrefork,
		}); err != nil {
			logger.Fatal("Server failed:", err)
		}
	}
}

// ---- Dependency Injection Container ----

func buildContainer() *dig.Container {
	container := dig.New()

	mustProvide := func(err error) {
		if err != nil {
			panic(fmt.Errorf("dig provide failed: %w", err))
		}
	}

	// Provide configuration
	mustProvide(container.Provide(configs.NewEnvConfig))

	// zap Logger
	mustProvide(container.Provide(logs.NewZapLogger))

	// Provide Cron engine
	container.Provide(func() *cron.Cron {
		return cron.New()
	})

	// Initialize otel Tracer
	mustProvide(container.Provide(observe.NewAppTracer))

	// Provide cache
	mustProvide(container.Provide(cache.NewCacheService))

	// Provide Prometheus Registry
	mustProvide(container.Provide(func() *prometheus.Registry {
		return prometheus.NewRegistry()
	}))

	// Provide named DBs
	mustProvide(container.Provide(func(cfg *configs.EnvConfig, logger *logs.Logger) (*database.DBBundle, error) {
		return database.ReturnSession("blue_admin", cfg, logger)
	}, dig.Name("blue_admin_db")))
	// Provide named DBs
	mustProvide(container.Provide(func(cfg *configs.EnvConfig, logger *logs.Logger) (*database.DBBundle, error) {
		return database.ReturnSession("blue_erp", cfg, logger)
	}, dig.Name("blue_erp_db")))
	// Provide named DBs
	mustProvide(container.Provide(func(cfg *configs.EnvConfig, logger *logs.Logger) (*database.DBBundle, error) {
		return database.ReturnSession("blue_inventory", cfg, logger)
	}, dig.Name("blue_inventory_db")))
	// Provide named DBs
	mustProvide(container.Provide(func(cfg *configs.EnvConfig, logger *logs.Logger) (*database.DBBundle, error) {
		return database.ReturnSession("blue_oms", cfg, logger)
	}, dig.Name("blue_oms_db")))

	// Provide blue_admin repository
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_admin_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
	}) *blue_admin_repo.BlueAdminRepository {
		return blue_admin_repo.InitRepository(in.DB, in.Cache, in.Cfg)
	}, dig.Name("blue_admin_repo")))

	// Provide blue_erp repository
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_erp_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
	}) *blue_erp_repo.BlueErpRepository {
		return blue_erp_repo.InitRepository(in.DB, in.Cache, in.Cfg)
	}, dig.Name("blue_erp_repo")))

	// Provide blue_inventory repository
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_inventory_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
	}) *blue_inventory_repo.BlueInventoryRepository {
		return blue_inventory_repo.InitRepository(in.DB, in.Cache, in.Cfg)
	}, dig.Name("blue_inventory_repo")))

	// Provide blue_oms repository
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_oms_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
	}) *blue_oms_repo.BlueOmsRepository {
		return blue_oms_repo.InitRepository(in.DB, in.Cache, in.Cfg)
	}, dig.Name("blue_oms_repo")))

	// Provide blue_admin service
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_admin_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
		Repo  *blue_admin_repo.BlueAdminRepository `name:"blue_admin_repo"`
	}) *blue_admin_svc.BlueAdminService {
		return blue_admin_svc.InitService(in.DB, in.Cache, in.Cfg, in.Repo)
	}, dig.Name("blue_admin_svc")))

	// Provide blue_erp service
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_erp_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
		Repo  *blue_erp_repo.BlueErpRepository `name:"blue_erp_repo"`
	}) *blue_erp_svc.BlueErpService {
		return blue_erp_svc.InitService(in.DB, in.Cache, in.Cfg, in.Repo)
	}, dig.Name("blue_erp_svc")))

	// Provide blue_inventory service
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_inventory_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
		Repo  *blue_inventory_repo.BlueInventoryRepository `name:"blue_inventory_repo"`
	}) *blue_inventory_svc.BlueInventoryService {
		return blue_inventory_svc.InitService(in.DB, in.Cache, in.Cfg, in.Repo)
	}, dig.Name("blue_inventory_svc")))

	// Provide blue_oms service
	mustProvide(container.Provide(func(in struct {
		dig.In
		DB    *database.DBBundle `name:"blue_oms_db"`
		Cache *cache.CacheService
		Cfg   *configs.EnvConfig
		Repo  *blue_oms_repo.BlueOmsRepository `name:"blue_oms_repo"`
	}) *blue_oms_svc.BlueOmsService {
		return blue_oms_svc.InitService(in.DB, in.Cache, in.Cfg, in.Repo)
	}, dig.Name("blue_oms_svc")))

	// Provide controllers
	mustProvide(container.Provide(func(in struct {
		dig.In
		Svc *blue_admin_svc.BlueAdminService `name:"blue_admin_svc"`
	}) *blue_admin_ctrl.BlueAdminController {
		return blue_admin_ctrl.NewBlueAdminController(in.Svc)
	}, dig.Name("blue_admin_controller")))

	// Provide controllers
	mustProvide(container.Provide(func(in struct {
		dig.In
		Svc *blue_erp_svc.BlueErpService `name:"blue_erp_svc"`
	}) *blue_erp_ctrl.BlueErpController {
		return blue_erp_ctrl.NewBlueErpController(in.Svc)
	}, dig.Name("blue_erp_controller")))

	// Provide controllers
	mustProvide(container.Provide(func(in struct {
		dig.In
		Svc *blue_inventory_svc.BlueInventoryService `name:"blue_inventory_svc"`
	}) *blue_inventory_ctrl.BlueInventoryController {
		return blue_inventory_ctrl.NewBlueInventoryController(in.Svc)
	}, dig.Name("blue_inventory_controller")))

	// Provide controllers
	mustProvide(container.Provide(func(in struct {
		dig.In
		Svc *blue_oms_svc.BlueOmsService `name:"blue_oms_svc"`
	}) *blue_oms_ctrl.BlueOmsController {
		return blue_oms_ctrl.NewBlueOmsController(in.Svc)
	}, dig.Name("blue_oms_controller")))

	//  Intitialize chron service
	mustProvide(container.Provide(func(in struct {
		dig.In
		Crn               *cron.Cron
		Cfg               *configs.EnvConfig
		BlueAdminRepo     *blue_admin_repo.BlueAdminRepository         `name:"blue_admin_repo"`
		BlueErpRepo       *blue_erp_repo.BlueErpRepository             `name:"blue_erp_repo"`
		BlueInventoryRepo *blue_inventory_repo.BlueInventoryRepository `name:"blue_inventory_repo"`
		BlueOmsRepo       *blue_oms_repo.BlueOmsRepository             `name:"blue_oms_repo"`
	}) *crons.ScheduledService {
		return crons.NewScheduledService(in.Crn, in.Cfg,
			in.BlueAdminRepo,
			in.BlueErpRepo,
			in.BlueInventoryRepo,
			in.BlueOmsRepo,
		)
	}))

	// Provide Echo app
	mustProvide(container.Provide(func(cfg *configs.EnvConfig, appTracer oteltrace.Tracer, prom *prometheus.Registry, logger *logs.Logger) *fiber.App {
		return NewFiberApp(cfg, logger, appTracer, prom)
	}))

	return container
}

// ---- CLI Flags ----

func init() {
	echocli.Flags().StringVar(&app_otel, "otel", "off", "Enable OpenTelemetry tracing (on/off)")
	echocli.Flags().StringVar(&app_tls, "tls", "off", "Enable TLS (on/off)")
	goFrame.AddCommand(echocli)
}
