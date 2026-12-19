package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DIMO-Network/vehicle-signal-decoding/internal/gateways"
	mock_gateways "github.com/DIMO-Network/vehicle-signal-decoding/internal/gateways/mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

const (
	testDevice  = "0x5BBd48308002404dF491f37Db12594B78CBd6c69"
	deviceOwner = "0x1111111111111111111111111111111111111111"
	carOwner    = "0x2222222222222222222222222222222222222222"
	stranger    = "0x4FD6b0c0e029Ff9f006E982344595f8D72EA4c44"
)

// newOwnerApp stands in for the JWT middleware by putting a token with the given claims in Locals("user").
func newOwnerApp(identityAPI gateways.IdentityAPI, claims jwt.MapClaims) *fiber.App {
	logger := zerolog.Nop()
	app := fiber.New()
	app.Patch("/device-config/eth-addr/:ethAddr/status",
		func(c *fiber.Ctx) error {
			if claims != nil {
				c.Locals("user", &jwt.Token{Claims: claims})
			}
			return c.Next()
		},
		NewDeviceOwnerMiddleware(identityAPI, &logger),
		func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) },
	)
	return app
}

func patchStatus(t *testing.T, app *fiber.App, addr string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPatch, "/device-config/eth-addr/"+addr+"/status", nil)
	res, err := app.Test(req)
	require.NoError(t, err)
	return res.StatusCode
}

func TestDeviceOwnerMiddleware(t *testing.T) {
	carOwnerAddr := common.HexToAddress(carOwner)
	paired := &gateways.DeviceOwners{DeviceOwner: common.HexToAddress(deviceOwner), VehicleOwner: &carOwnerAddr}

	cases := []struct {
		name     string
		claims   jwt.MapClaims
		addr     string
		owners   *gateways.DeviceOwners
		lookErr  error
		noLookup bool
		want     int
	}{
		{name: "device owner", claims: jwt.MapClaims{"ethereum_address": deviceOwner}, owners: paired, want: fiber.StatusOK},
		{name: "vehicle owner", claims: jwt.MapClaims{"ethereum_address": carOwner}, owners: paired, want: fiber.StatusOK},
		{name: "owner, lowercase claim", claims: jwt.MapClaims{"ethereum_address": "0x1111111111111111111111111111111111111111"}, owners: paired, want: fiber.StatusOK},
		{name: "someone else", claims: jwt.MapClaims{"ethereum_address": stranger}, owners: paired, want: fiber.StatusForbidden},
		{name: "unpaired device, vehicle owner claim", claims: jwt.MapClaims{"ethereum_address": carOwner},
			owners: &gateways.DeviceOwners{DeviceOwner: common.HexToAddress(deviceOwner)}, want: fiber.StatusForbidden},
		{name: "no ethereum_address claim", claims: jwt.MapClaims{"sub": "x"}, noLookup: true, want: fiber.StatusUnauthorized},
		{name: "no token", claims: nil, noLookup: true, want: fiber.StatusUnauthorized},
		{name: "bad path address", claims: jwt.MapClaims{"ethereum_address": deviceOwner}, addr: "0x1234", noLookup: true, want: fiber.StatusBadRequest},
		{name: "unknown device", claims: jwt.MapClaims{"ethereum_address": deviceOwner}, lookErr: gateways.ErrNotFound, want: fiber.StatusNotFound},
		{name: "identity down", claims: jwt.MapClaims{"ethereum_address": deviceOwner}, lookErr: errors.New("boom"), want: fiber.StatusBadGateway},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			identityAPI := mock_gateways.NewMockIdentityAPI(ctrl)
			addr := tc.addr
			if addr == "" {
				addr = testDevice
			}
			if !tc.noLookup {
				identityAPI.EXPECT().GetDeviceOwners(common.HexToAddress(testDevice)).Return(tc.owners, tc.lookErr)
			}
			assert.Equal(t, tc.want, patchStatus(t, newOwnerApp(identityAPI, tc.claims), addr))
		})
	}
}
