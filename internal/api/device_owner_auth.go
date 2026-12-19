package api

import (
	"errors"
	"fmt"

	"github.com/DIMO-Network/vehicle-signal-decoding/internal/gateways"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog"
)

const ethereumAddressClaim = "ethereum_address"

// NewDeviceOwnerMiddleware lets a request through only when the wallet in the caller's JWT owns the aftermarket device
// named by the :ethAddr route parameter, or owns the vehicle that device is paired with. It must run after the JWT
// middleware. Any valid DIMO JWT used to be enough to write another user's device config status.
func NewDeviceOwnerMiddleware(identityAPI gateways.IdentityAPI, logger *zerolog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ethAddr := c.Params("ethAddr")
		if !common.IsHexAddress(ethAddr) {
			return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid ethereum address: %s", ethAddr))
		}
		device := common.HexToAddress(ethAddr)

		caller, err := jwtEthereumAddress(c)
		if err != nil {
			return err
		}

		owners, err := identityAPI.GetDeviceOwners(device)
		if err != nil {
			if errors.Is(err, gateways.ErrNotFound) {
				return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("no aftermarket device with address %s", device.Hex()))
			}
			logger.Err(err).Str("device", device.Hex()).Msg("failed to look up device owners")
			return fiber.NewError(fiber.StatusBadGateway, "could not verify device ownership")
		}

		if caller == owners.DeviceOwner || (owners.VehicleOwner != nil && caller == *owners.VehicleOwner) {
			return c.Next()
		}

		logger.Warn().Str("device", device.Hex()).Str("caller", caller.Hex()).Str("path", c.Path()).
			Msg("caller does not own the device or its vehicle")
		return fiber.NewError(fiber.StatusForbidden, "caller does not own this device or its vehicle")
	}
}

// jwtEthereumAddress reads the ethereum_address claim from the token the JWT middleware stored in Locals("user").
func jwtEthereumAddress(c *fiber.Ctx) (common.Address, error) {
	token, ok := c.Locals("user").(*jwt.Token)
	if !ok {
		return common.Address{}, fiber.NewError(fiber.StatusUnauthorized, "missing JWT")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return common.Address{}, fiber.NewError(fiber.StatusUnauthorized, "unexpected JWT claims")
	}
	addr, ok := claims[ethereumAddressClaim].(string)
	if !ok || !common.IsHexAddress(addr) {
		return common.Address{}, fiber.NewError(fiber.StatusUnauthorized, fmt.Sprintf("JWT has no valid %s claim", ethereumAddressClaim))
	}
	return common.HexToAddress(addr), nil
}
