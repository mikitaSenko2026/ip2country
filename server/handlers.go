package server

import (
	"errors"
	"ip2country/datasource"
	"ip2country/entities"

	"github.com/gofiber/fiber/v2"
)

func FindCountryHandler(ds datasource.Ip2Country) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.Query("ip")
		if ip == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ip parameter is required"})
		}

		data, err := ds.GetData(c.Context(), ip)
		if err != nil {
			if errors.Is(err, datasource.ErrIPNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "ip not found"})
			}
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(entities.IpData{
			Country: data.Country,
			City:    data.City,
		})
	}
}
