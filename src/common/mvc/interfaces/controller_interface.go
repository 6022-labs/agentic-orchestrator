package interfaces

import "github.com/gofiber/fiber/v3"

// ControllerInterface is a runtime controller, provided into the "controllers" dig group.
type ControllerInterface interface {
	InitRoutes(router fiber.Router)
}
