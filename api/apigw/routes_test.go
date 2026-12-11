// routes_test.go
package apigw_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/google/uuid"
	apigw "github.com/sacloud/sacloud-sdk-go/api/apigw"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apigw/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRouteOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewRouteOp(c, uuid.New())
	require.NotNil(t, op)
}

func routeOp(t *testing.T, v any, s ...int) apigw.RouteAPI {
	return apigw.NewRouteOp(MockedClient(t, &v, s...), uuid.New())
}

func fakeRouteDetail() *v1.RouteDetail {
	var item v1.RouteDetail
	item.SetFake()
	item.Name = v1.NewOptName("test-route")
	item.Tags = v1.Tags{"tag1", "tag2"}
	item.Path = v1.NewOptString("/test")
	item.Host = v1.NewOptString("example.com")
	item.Hosts = []string{"example.com"}
	item.Methods = []v1.HTTPMethod{v1.HTTPMethodGET, v1.HTTPMethodPOST}
	item.IpRestrictionConfig = v1.NewOptIpRestrictionConfig(v1.IpRestrictionConfig{
		Protocols:    v1.IpRestrictionConfigProtocolsHTTPS,
		RestrictedBy: v1.IpRestrictionConfigRestrictedByAllowIps,
		Ips:          []string{"192.0.2.1"},
	})
	return &item
}

func TestRouteList(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var route v1.Route
		route.SetFake()
		route.Tags = v1.Tags{"tag1", "tag2"}
		route.Path = v1.NewOptString("/test")
		route.Host = v1.NewOptString("example.com")
		route.Hosts = []string{"example.com"}
		route.Methods = []v1.HTTPMethod{v1.HTTPMethodGET, v1.HTTPMethodPOST}
		resBody := v1.GetServiceRoutesOK{Apigw: v1.GetServiceRoutesOKApigw{Routes: []v1.Route{route}}}
		expected := jsonify(t, resBody.Apigw.Routes)

		res, err := routeOp(t, &resBody).List(t.Context())

		require.NoError(t, err)
		require.NotEmpty(t, res)
		assert.Equal(t, expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routeOp(t, fakeBadRequest(), http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteCreate(t *testing.T) {
	t.Run("201", func(t *testing.T) {
		var route v1.RouteDetail
		route = *fakeRouteDetail()
		resBody := v1.AddRouteCreated{Apigw: v1.AddRouteCreatedApigw{Route: v1.NewOptRouteDetail(route)}}
		expected := jsonify(t, resBody.Apigw.Route.Value)

		actual, err := routeOp(t, &resBody, http.StatusCreated).Create(t.Context(), fakeRouteDetail())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := routeOp(t, fakeBadRequest(), http.StatusBadRequest).Create(t.Context(), fakeRouteDetail())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteRead(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var route v1.RouteDetail
		route = *fakeRouteDetail()
		resBody := v1.GetRouteOK{Apigw: v1.GetRouteOKApigw{Route: v1.NewOptRouteDetail(route)}}
		expected := jsonify(t, resBody.Apigw.Route.Value)

		actual, err := routeOp(t, &resBody).Read(t.Context(), uuid.New())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := routeOp(t, fakeBadRequest(), http.StatusNotFound).Read(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteUpdate(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := routeOp(t, nil, http.StatusNoContent).Update(t.Context(), fakeRouteDetail(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("404", func(t *testing.T) {
		err := routeOp(t, fakeBadRequest(), http.StatusNotFound).Update(t.Context(), fakeRouteDetail(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteDelete(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := routeOp(t, nil, http.StatusNoContent).Delete(t.Context(), uuid.New())

		require.NoError(t, err)
	})

	t.Run("404", func(t *testing.T) {
		err := routeOp(t, fakeBadRequest(), http.StatusNotFound).Delete(t.Context(), uuid.New())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestNewRouteExtraOp(t *testing.T) {
	c := MockedClient(t, nil)
	op := apigw.NewRouteExtraOp(c, uuid.New(), uuid.New())
	require.NotNil(t, op)
}

func routeExtraOp(t *testing.T, v any, s ...int) apigw.RouteExtraAPI {
	return apigw.NewRouteExtraOp(MockedClient(t, &v, s...), uuid.New(), uuid.New())
}

func TestRouteExtraReadAuthorization(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetRouteAuthorizationOK
		resBody.SetFake()
		expected := jsonify(t, resBody.Apigw.RouteAuthorization.Value)

		actual, err := routeExtraOp(t, &resBody).ReadAuthorization(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("isACLEnabled = false", func(t *testing.T) {
		var resBody v1.GetRouteAuthorizationOK
		var ra v1.RouteAuthorizationDetailResponse
		var g []v1.RouteAuthorization
		g = make([]v1.RouteAuthorization, 1)
		g[0].SetFake()
		ra.SetIsACLEnabled(false)
		ra.SetGroups(g)
		resBody.SetFake()
		resBody.Apigw.SetRouteAuthorization(v1.NewOptRouteAuthorizationDetailResponse(ra))

		actual, err := routeExtraOp(t, &resBody).ReadAuthorization(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.False(t, actual.IsACLEnabled)
		assert.Len(t, actual.Groups, 1)
	})

	t.Run("404", func(t *testing.T) {
		_, err := routeExtraOp(t, fakeBadRequest(), http.StatusNotFound).ReadAuthorization(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteExtraEnableAuthorization(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		var group v1.RouteAuthorization
		group.SetFake()

		err := routeExtraOp(t, nil, http.StatusNoContent).EnableAuthorization(t.Context(), []v1.RouteAuthorization{group})

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		var group v1.RouteAuthorization
		group.SetFake()

		err := routeExtraOp(t, fakeBadRequest(), http.StatusBadRequest).EnableAuthorization(t.Context(), []v1.RouteAuthorization{group})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteExtraDisableAuthorization(t *testing.T) {
	t.Run("204", func(t *testing.T) {
		err := routeExtraOp(t, nil, http.StatusNoContent).DisableAuthorization(t.Context())

		require.NoError(t, err)
	})

	t.Run("404", func(t *testing.T) {
		err := routeExtraOp(t, fakeBadRequest(), http.StatusNotFound).DisableAuthorization(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteExtraReadRequestTransformation(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetRequestTransformationOK
		resBody.SetFake()
		expected := jsonify(t, resBody.Apigw.RequestTransformation.Value)

		actual, err := routeExtraOp(t, &resBody).ReadRequestTransformation(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := routeExtraOp(t, fakeBadRequest(), http.StatusNotFound).ReadRequestTransformation(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteExtraUpdateRequestTransformation(t *testing.T) {
	reqTrans := v1.RequestTransformation{
		HttpMethod: v1.NewOptHTTPMethod("GET"),
		Add: v1.NewOptRequestModificationDetail(v1.RequestModificationDetail{
			Headers: []v1.RequestModificationDetailHeadersItem{{
				Key:   v1.NewOptRequestHeaderKey("SDK-Test-Header"),
				Value: v1.NewOptRequestHeaderValue("APIGW-foo"),
			}},
		}),
	}

	t.Run("204", func(t *testing.T) {
		err := routeExtraOp(t, nil, http.StatusNoContent).UpdateRequestTransformation(t.Context(), &reqTrans)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := routeExtraOp(t, fakeBadRequest(), http.StatusBadRequest).UpdateRequestTransformation(t.Context(), &reqTrans)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteExtraReadResponseTransformation(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var resBody v1.GetResponseTransformationOK
		resBody.SetFake()
		expected := jsonify(t, resBody.Apigw.ResponseTransformation.Value)

		actual, err := routeExtraOp(t, &resBody).ReadResponseTransformation(t.Context())

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("404", func(t *testing.T) {
		_, err := routeExtraOp(t, fakeBadRequest(), http.StatusNotFound).ReadResponseTransformation(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteExtraUpdateResponseTransformation(t *testing.T) {
	resTrans := v1.ResponseTransformation{
		Allow: v1.NewOptResponseAllowDetail(v1.ResponseAllowDetail{JsonKeys: []v1.JSONKey{"test", "num"}}),
		Rename: v1.NewOptResponseRenameDetail(v1.ResponseRenameDetail{
			IfStatusCode: []int{200},
			Headers: []v1.ResponseRenameDetailHeadersItem{{
				From: v1.NewOptResponseHeaderKey("SDK-From-Key"),
				To:   v1.NewOptResponseHeaderKey("SDK-To-Key"),
			}},
		}),
		Add: v1.NewOptResponseModificationDetail(v1.ResponseModificationDetail{
			IfStatusCode: []int{200, 201, 403},
			JSON: []v1.ResponseModificationDetailJSONItem{{
				Key:   v1.NewOptJSONKey("newKey"),
				Value: v1.NewOptString("newValue"),
			}},
		}),
	}

	t.Run("204", func(t *testing.T) {
		err := routeExtraOp(t, nil, http.StatusNoContent).UpdateResponseTransformation(t.Context(), &resTrans)

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := routeExtraOp(t, fakeBadRequest(), http.StatusBadRequest).UpdateResponseTransformation(t.Context(), &resTrans)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "bad request")
	})
}

func TestRouteAPI(t *testing.T) {
	client := IntegratedClient(t)
	subReq, err := getSvcSubRequest()
	require.NoError(t, err)

	ctx := t.Context()
	serviceOp := apigw.NewServiceOp(client)

	service, err := serviceOp.Create(ctx, &v1.ServiceDetailRequest{
		Name:         "test-service",
		Host:         os.Getenv("SAKURA_TEST_HOST"),
		Port:         v1.NewOptInt(80),
		Protocol:     "http",
		Subscription: subReq,
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = serviceOp.Delete(ctx, service.ID.Value)
		assert.NoError(t, err)
	})

	routeOp := apigw.NewRouteOp(client, service.ID.Value)

	routeReq := v1.RouteDetail{
		Name:      v1.NewOptName("test-route"),
		Methods:   []v1.HTTPMethod{v1.HTTPMethodGET, v1.HTTPMethodPOST},
		Hosts:     []string{service.RouteHost.Value},
		Protocols: v1.NewOptRouteDetailProtocols(v1.RouteDetailProtocolsHTTPS),
		Tags:      []string{"Test"},
	}
	createdRoute, err := routeOp.Create(ctx, &routeReq)
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = routeOp.Delete(ctx, createdRoute.ID.Value)
		assert.NoError(t, err)
	})

	routes, err := routeOp.List(ctx)
	assert.NoError(t, err)
	assert.Greater(t, len(routes), 0)

	readRoute, err := routeOp.Read(ctx, createdRoute.ID.Value)
	assert.NoError(t, err)
	assert.Equal(t, createdRoute.ID.Value, readRoute.ID.Value)

	routeReq.Path = v1.NewOptString("/test-updated")
	err = routeOp.Update(ctx, &routeReq, createdRoute.ID.Value)
	assert.NoError(t, err)
}

func TestRouteExtraAPI(t *testing.T) {
	client := IntegratedClient(t)
	subReq, err := getSvcSubRequest()
	require.NoError(t, err)

	ctx := t.Context()
	serviceOp := apigw.NewServiceOp(client)
	service, err := serviceOp.Create(ctx, &v1.ServiceDetailRequest{
		Name:         "test-service",
		Host:         os.Getenv("SAKURA_TEST_HOST"),
		Port:         v1.NewOptInt(80),
		Protocol:     "http",
		Subscription: subReq,
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = serviceOp.Delete(ctx, service.ID.Value)
		assert.NoError(t, err)
	})

	routeOp := apigw.NewRouteOp(client, service.ID.Value)
	route, err := routeOp.Create(ctx, &v1.RouteDetail{
		Name:      v1.NewOptName("test-route"),
		Methods:   []v1.HTTPMethod{v1.HTTPMethodGET, v1.HTTPMethodPOST},
		Hosts:     []string{service.RouteHost.Value},
		Protocols: v1.NewOptRouteDetailProtocols(v1.RouteDetailProtocolsHTTPS),
		Tags:      []string{"Test"},
	})
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = routeOp.Delete(ctx, route.ID.Value)
		assert.NoError(t, err)
	})

	groupOp := apigw.NewGroupOp(client)
	group, err := groupOp.Create(ctx, &v1.Group{Name: v1.Name("test-group"), Tags: []string{"Test"}})
	require.NoError(t, err)
	testutil.Cleanup(t, func(ctx context.Context) {
		err = groupOp.Delete(ctx, group.ID.Value)
		assert.NoError(t, err)
	})

	routeExtraOp := apigw.NewRouteExtraOp(client, service.ID.Value, route.ID.Value)

	err = routeExtraOp.EnableAuthorization(ctx, []v1.RouteAuthorization{{
		ID:      group.ID,
		Name:    v1.NewOptName(group.Name),
		Enabled: v1.NewOptBool(true),
	}})
	assert.NoError(t, err)

	auth, err := routeExtraOp.ReadAuthorization(ctx)
	assert.NoError(t, err)
	assert.True(t, auth.IsACLEnabled)
	assert.Greater(t, len(auth.Groups), 0)

	err = routeExtraOp.DisableAuthorization(ctx)
	assert.NoError(t, err)

	auth2, err := routeExtraOp.ReadAuthorization(ctx)
	if err != nil {
		t.Error(err.Error())
	}
	assert.NoError(t, err)
	assert.False(t, auth2.IsACLEnabled)
	assert.Greater(t, len(auth2.Groups), 0)

	reqTrans := v1.RequestTransformation{
		HttpMethod: v1.NewOptHTTPMethod("GET"),
		Add: v1.NewOptRequestModificationDetail(v1.RequestModificationDetail{
			Headers: []v1.RequestModificationDetailHeadersItem{{
				Key:   v1.NewOptRequestHeaderKey("SDK-Test-Header"),
				Value: v1.NewOptRequestHeaderValue("APIGW-foo"),
			}},
		}),
	}
	err = routeExtraOp.UpdateRequestTransformation(ctx, &reqTrans)
	assert.NoError(t, err)

	resReqTrans, err := routeExtraOp.ReadRequestTransformation(ctx)
	assert.NoError(t, err)
	assert.Equal(t, reqTrans.Add.Value.Headers, resReqTrans.Add.Value.Headers)

	resTrans := v1.ResponseTransformation{
		Allow: v1.NewOptResponseAllowDetail(v1.ResponseAllowDetail{JsonKeys: []v1.JSONKey{"test", "num"}}),
		Rename: v1.NewOptResponseRenameDetail(v1.ResponseRenameDetail{
			IfStatusCode: []int{200},
			Headers: []v1.ResponseRenameDetailHeadersItem{{
				From: v1.NewOptResponseHeaderKey("SDK-From-Key"),
				To:   v1.NewOptResponseHeaderKey("SDK-To-Key"),
			}},
		}),
		Add: v1.NewOptResponseModificationDetail(v1.ResponseModificationDetail{
			IfStatusCode: []int{200, 201, 403},
			JSON: []v1.ResponseModificationDetailJSONItem{{
				Key:   v1.NewOptJSONKey("newKey"),
				Value: v1.NewOptString("newValue"),
			}},
		}),
	}
	err = routeExtraOp.UpdateResponseTransformation(ctx, &resTrans)
	assert.NoError(t, err)

	resResTrans, err := routeExtraOp.ReadResponseTransformation(ctx)
	assert.NoError(t, err)
	assert.Equal(t, resTrans.Allow, resResTrans.Allow)
	assert.Equal(t, resTrans.Rename.Value.Headers, resResTrans.Rename.Value.Headers)
	assert.Equal(t, resTrans.Add.Value.JSON, resResTrans.Add.Value.JSON)
}
