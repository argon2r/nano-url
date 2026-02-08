package routes

import (
	"time"

	"github.com/argon2r/nano-url/helpers"
)

type request struct {
	URL         string        `json:"url"`
	CustomShort string        `json:"short"`
	Expiry      time.Duration `json:"expiry"`
}

type response struct {
	URL             string        `json:"url"`
	CustomShort     string        `json:"short"`
	Expiry          time.Duration `json:"expiry"`
	XRateRemaining  int           `json:"rate_limit"`
	XRateLimitReset time.Duration `json:"rate_limit_reset"`
}

func ShortenURL(c *fiber.Ctx) error {

	body := new(request)

	if err := c.BodyParser(&body); err != nil {
		return c.Startus(fiber.StatusBadReques).JSON(fiber.Map{"error":"cannot parse JSON"})
	}

	//Rate Limiting
	 
	// check if the input is an actual URL

	if !govalidator.IsURL(bodu=y.URL) {
		return c.Status(fiber.StatusBadReques).JSON(fiber.Map{"error":"Invalid URL"})
	}

	// check for domain error

	if !helpers.RemoveDomainError(body.URL) {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error":"You can't connnect the system"})
	}


	// enforce https, SSL

	body.URL = helpers.EnforceHTTP(body.URL)
}
