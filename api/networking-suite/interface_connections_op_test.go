package networkingsuite_test

import (
	"net/http"
	"testing"

	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewInterfaceConnectionOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := networkingsuite.NewInterfaceConnectionOp(c)
	require.NotNil(t, op)
}

func interfaceConnectionOp(t *testing.T, v any, s ...int) networkingsuite.InterfaceConnectionAPI {
	return networkingsuite.NewInterfaceConnectionOp(MockedClient(t, &v, s...))
}

func fakeInterfaceConnection() *v1.ReadInterfaceConnection {
	var item v1.ReadInterfaceConnection
	item.SetFake()
	return &item
}

func fakeInterfaceConnectionSRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1c:sakura.networking-suite.interface-connection:4567890123")
}

func fakeInterfaceSRN() srn.SRN {
	return srn.MustParse("srnv1:sakura-is1c:sakura.iaas.interface:5678901234")
}

func TestInterfaceConnectionCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var resBody v1.CreatedInterfaceConnectionResponse
		resBody.SetFake()
		resBody.InterfaceConnection = *fakeInterfaceConnection()
		expected := jsonify(t, resBody.InterfaceConnection)

		ip := "192.168.0.10"
		params := networkingsuite.CreateInterfaceConnectionParams{
			InterfaceSRN: fakeInterfaceSRN(),
			SubnetSRN:    fakeSubnetSRN(),
			IPAddress:    &ip,
		}

		res, err := interfaceConnectionOp(t, &resBody, http.StatusCreated).Create(t.Context(), params)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, expected, *res)
	})

	t.Run("400", func(t *testing.T) {
		ip := "192.168.0.10"
		params := networkingsuite.CreateInterfaceConnectionParams{
			InterfaceSRN: fakeInterfaceSRN(),
			SubnetSRN:    fakeSubnetSRN(),
			IPAddress:    &ip,
		}

		_, err := interfaceConnectionOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), params)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestInterfaceConnectionDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := interfaceConnectionOp(t, nil, http.StatusNoContent).Delete(t.Context(), fakeInterfaceConnectionSRN())

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := interfaceConnectionOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), fakeInterfaceConnectionSRN())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}
