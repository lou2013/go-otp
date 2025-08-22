package cmd

import (
	"context"
	"fmt"

	auth_handler "go-otp/api/handler/auth"
	user_handler "go-otp/api/handler/user"
	"go-otp/config"
	"go-otp/internal/otp"
	"go-otp/internal/server"
	"go-otp/internal/token"
	"go-otp/internal/user"
	"go-otp/internal/validator"
	"go-otp/pkg/helpers"
	"log/slog"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @title           Go OTP API
// @version         1.0
// @description     This is a sample server for OTP-based authentication.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description "Type 'Bearer ' followed by a space and the JWT token."
var runCMD = &cobra.Command{
	Use:     "run",
	Short:   "run project",
	Aliases: []string{"r"},
	RunE: func(cmd *cobra.Command, args []string) error {

		ctx := context.Background()

		client, err := mongo.
			Connect(ctx, options.Client().
				ApplyURI(fmt.Sprintf("%s:%s", config.Env.DB.Host, config.Env.DB.Port)).
				SetAuth(
					options.Credential{
						Password: config.Env.DB.Password,
						Username: config.Env.DB.User,
					}),
			)
		vlidt := helpers.CreateGoValidate()
		validationService, err := validator.NewValidation(validator.WithValidator(vlidt))
		if err != nil {
			slog.Error("failed to create validationService", "error", err)
			return err
		}
		defer client.Disconnect(ctx)
		if err != nil {
			slog.Error("Failed to connect to MongoDB", "error", err)
			return err
		}
		slog.Info("Successfully connected to mongodb")

		db := client.Database(config.Env.DB.Name)

		rdb := redis.NewClient(&redis.Options{
			Addr: config.Env.Redis.Addr,
			DB:   0,
		})

		if _, err := rdb.Ping(context.Background()).Result(); err != nil {
			slog.Error("Failed to connect to Redis", "error", err)
			return err
		}

		slog.Info("Successfully connected to Redis")
		userRepo, err := user.NewUserRepository(
			user.WithCollection(db.Collection("users")),
		)

		if err != nil {
			slog.Error("failed to create user repo", "error", err)
			return err
		}

		userService, err := user.NewUserService(
			user.WithUserRepository(userRepo),
		)

		if err != nil {
			slog.Error("failed to create user service", "error", err)
			return err
		}

		otpService, err := otp.NewOTPService(otp.WithRedisClient(rdb))
		if err != nil {
			slog.Error("failed to create otp service", "error", err)
			return err
		}
		tokenService, err := token.NewTokenService()
		if err != nil {
			slog.Error("failed to create token service", "error", err)
			return err
		}

		userHandler, err := user_handler.NewUserHandler(
			user_handler.WithService(userService),
			user_handler.WithValidation(validationService),
		)
		if err != nil {
			slog.Error("failed to create user handler", "error", err)
			return err
		}
		authHandler, err := auth_handler.NewAuthHandler(
			auth_handler.WithOtpService(otpService),
			auth_handler.WithTokenService(tokenService),
			auth_handler.WithValidation(validationService),
			auth_handler.WithUserService(userService),
		)

		if err != nil {
			slog.Error("failed to create auth handler", "error", err)
			return err
		}

		server, err := server.NewHTTPServer(
			server.WithAuthRoutes(authHandler),
			server.WithUserRoutes(userHandler),
		)
		if err != nil {
			slog.Error("failed to start http server", "error", err)
			return err
		}

		slog.Info("Staring server", "Address", config.Env.Server.Port)
		err = server.Run()
		if err != nil {
			return err
		}
		return nil
	},
}
