package manager

import (
	"fmt"
	blue_admin "github.com/bushubdegefu/blue-bundle/blue-admin/models"
	blue_erp "github.com/bushubdegefu/blue-bundle/blue-erp/models"
	blue_inventory "github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	blue_oms "github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/logs"
	"github.com/spf13/cobra"
	"go.uber.org/dig"
)

var (
	blue_adminmigrate = &cobra.Command{
		Use:   "migrate",
		Short: "Run Database Migration for found in init migration Models",
		Long:  "Migrate to init database",
		Run: func(cmd *cobra.Command, args []string) {
			// Check for the type flag
			migrateType, _ := cmd.Flags().GetString("type")
			appName, _ := cmd.Flags().GetString("app")

			env, _ := cmd.Flags().GetString("env")

			// if enviroment variable not provided setting default to dev
			container := buildMigrationContainer()

			err := container.Invoke(func(cfg *configs.EnvConfig, logger *logs.Logger) {
				cfg.SetEnv(env)
				switch migrateType {
				case "create":
					init_migrate(appName, cfg, logger)
				default:
					populate_migrate(appName, cfg, logger)
				}
			})
			if err != nil {
				fmt.Println(err)
			}
		},
	}

	blue_adminclean = &cobra.Command{
		Use:   "clean",
		Short: "Drop Database Models for found in init migration Models",
		Long:  "Drop Models found in the models definition",
		Run: func(cmd *cobra.Command, args []string) {
			appName, _ := cmd.Flags().GetString("app")
			env, _ := cmd.Flags().GetString("env")
			// if enviroment variable not provided setting default to dev
			container := buildContainer()

			err := container.Invoke(func(cfg *configs.EnvConfig, logger *logs.Logger) {
				cfg.SetEnv(env)
				clean_database(appName, cfg, logger)
			})
			if err != nil {
				fmt.Println(err)
			}
		},
	}

	createsuperuser = &cobra.Command{
		Use:   "superuser",
		Short: "Create super user",
		Long:  "Create super user",
		Run: func(cmd *cobra.Command, args []string) {
			container := buildContainer()
			err := container.Invoke(func(cfg *configs.EnvConfig, logger *logs.Logger) {
				blue_admin.CreateSuperUser(cfg, logger)
			})
			if err != nil {
				fmt.Println(err)
			}
			fmt.Println("Super user created successfully")
		},
	}
)

func buildMigrationContainer() *dig.Container {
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

	return container
}

func init_migrate(app_name string, cfg *configs.EnvConfig, logger *logs.Logger) {
	switch app_name {
	case "blue-admin":
		blue_admin.InitDatabase(false, cfg, logger)
		fmt.Println("Migrated blue-admin Database Models sucessfully")
	case "blue-erp":
		blue_erp.InitDatabase(false, cfg, logger)
		fmt.Println("Migrated blue-erp Database Models sucessfully")
	case "blue-inventory":
		blue_inventory.InitDatabase(false, cfg, logger)
		fmt.Println("Migrated blue-inventory Database Models sucessfully")
	case "blue-oms":
		blue_oms.InitDatabase(false, cfg, logger)
		fmt.Println("Migrated blue-oms Database Models sucessfully")
	default:
		fmt.Println("No App provided, please provide existing app name")
	}
}

func populate_migrate(app_name string, cfg *configs.EnvConfig, logger *logs.Logger) {
	switch app_name {
	case "blue-admin":
		blue_admin.ResourceMigration(cfg, logger)
		fmt.Println("blue-admin Resources Created Successfully. Database Models populated successfully.")
	case "blue-erp":
		blue_erp.ResourceMigration(cfg, logger)
		fmt.Println("blue-erp Resources Created Successfully. Database Models populated successfully.")
	case "blue-inventory":
		blue_inventory.ResourceMigration(cfg, logger)
		fmt.Println("blue-inventory Resources Created Successfully. Database Models populated successfully.")
	case "blue-oms":
		blue_oms.ResourceMigration(cfg, logger)
		fmt.Println("blue-oms Resources Created Successfully. Database Models populated successfully.")
	default:
		fmt.Println("No App provided, please provide existing app name")
	}

}

func clean_database(app_name string, cfg *configs.EnvConfig, logger *logs.Logger) {
	switch app_name {
	case "blue-admin":
		blue_admin.CleanDatabase(false, cfg, logger)
		fmt.Println("Dropped Tables sucessfully")
	case "blue-erp":
		blue_erp.CleanDatabase(false, cfg, logger)
		fmt.Println("Dropped Tables sucessfully")
	case "blue-inventory":
		blue_inventory.CleanDatabase(false, cfg, logger)
		fmt.Println("Dropped Tables sucessfully")
	case "blue-oms":
		blue_oms.CleanDatabase(false, cfg, logger)
		fmt.Println("Dropped Tables sucessfully")
	default:
		fmt.Println("No App provided, please provide existing app name")
	}
}

func init() {
	blue_adminmigrate.Flags().StringP("type", "t", "", "Specify create to \"create\" the models to database, and \"populate\" to populate default permissions and content types")
	blue_adminmigrate.Flags().StringP("app", "a", "", "Specify for which app to migrate app meta data to sso app")
	blue_adminclean.Flags().StringP("app", "a", "", "Specify for which app to migrate app meta data to sso app")
	blue_adminmigrate.Flags().StringP("env", "e", "", "Specify which config .env file to load from \"dev\",\"prod\", ...")
	goFrame.AddCommand(blue_adminmigrate)
	goFrame.AddCommand(blue_adminclean)
	goFrame.AddCommand(createsuperuser)
}
