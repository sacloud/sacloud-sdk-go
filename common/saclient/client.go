// Copyright 2025- The sacloud/saclient-go Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package saclient

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"maps"
	"net/http"
	"time"

	old "github.com/sacloud/sacloud-sdk-go/internal/api-client"
)

// The API
type ClientAPI interface {
	// Populate settings from environment variables and flags
	//
	// Note that once populated, the settings gets immutable.
	// Also note that first call to [Do] implicityly implies population,
	// means you cannot change settings afterwards.
	Populate() error

	// A copy without population.  You can modify settings and repopulate.
	Dup() ClientAPI

	// ```golang
	//
	//	import (
	//		"os"
	//
	//		"github.com/sacloud/sacloud-sdk-go/common/saclient"
	//	)
	//
	//	var client saclient.Client
	//
	//	func main() {
	//		client.SetEnviron(os.Environ())
	//		client.Populate()
	//		// ...
	//	}
	// ```
	SetEnviron(env []string) error

	// ```golang
	//
	//	import (
	//		"context"
	//		"os"
	//
	//		"github.com/hashicorp/terraform-plugin-framework/provider"
	//		"github.com/sacloud/sacloud-sdk-go/common/saclient"
	//	)
	//
	//	type providerModel struct {
	//		// ...
	//	}
	//
	//	var _ saclient.TerraformProviderInterface = (*providerModel)(nil)
	//
	//	func (p *provider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	//		var config providerModel
	//		var client saclient.Client
	//		diags := req.Config.Get(ctx, &config)
	//		resp.Diagnostics.Append(diags...)
	//		if resp.Diagnostics.HasError() {
	//			return
	//		}
	//
	//		client.SetEnviron(os.Environ())
	//		client.SettingsFromTerraformProvider(&config)
	//		client.Populate()
	//	}
	// ```
	SettingsFromTerraformProvider(config TerraformProviderInterface) error

	// Deprecated: This method does not cover all settings.
	//
	// ```golang
	//
	//	import (
	//		old "github.com/sacloud/sacloud-sdk-go/internal/api-client"
	//		current "github.com/sacloud/sacloud-sdk-go/common/saclient"
	//	)
	//
	//	var client current.Client
	//
	//	func main() {
	//		client.CompatSettingsFromAPIClientParams(
	//			"https://secure.sakura.ad.jp/...",
	//			old.WithApiKeys("your-token", "your-secret"),
	//			// ...
	//		)
	//		client.Populate()
	//		// ...
	//	}
	// ```
	CompatSettingsFromAPIClientParams(url string, params ...old.ClientParam) error

	// Deprecated: This method does not cover all settings.
	//
	// ```golang
	//
	//	import (
	//		old "github.com/sacloud/sacloud-sdk-go/internal/api-client"
	//		current "github.com/sacloud/sacloud-sdk-go/common/saclient"
	//	)
	//
	//	var client current.Client
	//
	//	func main() {
	//		client.CompatSettingsFromAPIClientOptions(&old.Options{
	//			AccessToken: "your-token",
	//			AccessTokenSecret: "your-secret",
	//			// ...
	//		})
	//		client.Populate()
	//		// ...
	//	}
	// ```
	CompatSettingsFromAPIClientOptions(opts ...*old.Options) error

	// Deprecated: This is a compatibility layer.  Many aspects are missing here,
	// for instance this does not return error.
	ServerURL() string

	// ```golang
	//
	//	import (
	//	   "github.com/spf13/cobra"
	//	   "github.com/spf13/pflag"
	//	   "github.com/sacloud/sacloud-sdk-go/common/saclient"
	//	)
	//
	//	var client saclient.Client
	//	var command = &cobra.Command{
	//	    RunE: func(cmd *cobra.Command, args []string) error {
	//	        if err := client.Populate(); err != nil {
	//	            return err
	//	        }
	//	        // ...
	//	        return nil
	//	    },
	//	}
	//
	//	func init() {
	//	   client.SetEnviron(os.Environ())
	//	   command.PersistentFlags().AddGoFlagSet(client.FlagSet(flag.PanicOnError))
	//	}
	// ```
	FlagSet(eh flag.ErrorHandling) *flag.FlagSet

	// Returns the currently selected profile, or nil if absent.
	// Profile historically includes much more than client configuration,
	// like usacloud's ArgumentMatchMode.
	//
	// Note that it's completely normal to have nil here.
	// The user can just opt not to have profiles at all.
	// (typical situation for CI environments etc.)
	Profile() (*Profile, error)

	// _Calculated_ name of the current profile.
	//
	// On normal situations this is identical to Profile().Name.  But
	// there are cases when the specified profile does not exist, or
	// is broken.  This method returns something, regardless of such
	// situations.
	//
	// Note however that this can still return nil, in case there is
	// no profile specified at all.
	ProfileName() (dir, name *string)

	// CRUD-style API operator for Profile resource
	ProfileOp() (ProfileAPI, error)

	// HTTP request doer
	Do(req *http.Request) (*http.Response, error)

	// GetAuth returns the automatic authorization header and its expiration.
	// It may populate the client and obtain a bearer token over the network.
	// Middleware and per-request authorization overrides are not applied.
	// The returned header is sensitive and must not be logged.
	GetAuth(ctx context.Context) (*Authorization, error)

	// EndpointConfig returns the resolved endpoint configuration.
	// This contains service-specific base endpoints, zone information,
	// and other configuration needed for SDKs to assemble final API URLs.
	EndpointConfig() (*EndpointConfig, error)
}

// Authorization contains an automatic Authorization header and its expiration.
// Authorization is empty when no credentials are configured. ExpiresAt is nil
// when the expiration is unknown; JSON represents it as null or an RFC3339
// timestamp. For bearer tokens it is the cached acquisition time plus expires_in,
// without subtracting the cache refresh margin. The header contains credentials.
type Authorization struct {
	Authorization string     `json:"authorization"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

// impmlementation of ClientAPI
type Client struct {
	params parameter
	once   once[inner]
}

// Deprecated: Strongly discouraged to use this function.
// It lacks newer features and settings. Considered archaic.
func NewClient(
	apiUrl string,
	params ...old.ClientParam,
) (
	sa ClientAPI,
	err error,
) {
	sa = &Client{}
	err = sa.CompatSettingsFromAPIClientParams(apiUrl, params...)
	return
}

// Deprecated: Strongly discouraged to use this function.
// It for instance has no way to return error.
func NewFactory(opts ...*old.Options) ClientAPI {
	var sa Client

	if err := sa.CompatSettingsFromAPIClientOptions(opts...); err != nil {
		return nil
	} else {
		return &sa
	}
}

func (c *Client) Populate() error {
	_, err := c.ensurePopulated()
	return err
}

func (c *Client) Dup() ClientAPI {
	if c == nil {
		return (ClientAPI)(nil)
	} else {
		return &Client{params: c.params}
	}
}

//nolint:gocritic
func (c *Client) SetEnviron(env []string) error {
	if c == nil {
		return NewErrorf("nil client")
	} else if c.once.Done() {
		return NewErrorf("client already populated; cannot change settings")
	} else {
		return c.params.setEnviron(env)
	}
}

func (c *Client) FlagSet(eh flag.ErrorHandling) *flag.FlagSet {
	if c == nil {
		return nil
	} else {
		return c.params.flagSet(eh)
	}
}

//nolint:gocritic
func (c *Client) SettingsFromTerraformProvider(p TerraformProviderInterface) error {
	if c == nil {
		return NewErrorf("nil client")
	} else if c.once.Done() {
		return NewErrorf("client already populated; cannot change settings")
	} else {
		c.params.setHCL(p)
		return nil
	}
}

// Deprecated: it does not cover newer settings.
func (c *Client) CompatSettingsFromAPIClientParams(url string, params ...old.ClientParam) error {
	//nolint:gocritic
	if c == nil {
		return NewErrorf("nil client")
	} else if c.once.Done() {
		return NewErrorf("client already populated; cannot change settings")
	} else {
		return c.params.setOldParams(url, params...)
	}
}

// Deprecated: it does not cover newer settings.
func (c *Client) CompatSettingsFromAPIClientOptions(opts ...*old.Options) error {
	//nolint:gocritic
	if c == nil {
		return NewErrorf("nil client")
	} else if c.once.Done() {
		return NewErrorf("client already populated; cannot change settings")
	} else {
		return c.params.setOldOptions(opts...)
	}
}

// Deprecated: for backward compatibility.
func (c *Client) ServerURL() (ret string) {
	if c == nil {
		return
	} else if cfg, err := c.ensurePopulated(); err != nil {
		return
	} else {
		ret, _ = obtainFromConfig[string](cfg, "APIRootURL").some()
		return
	}
}

// :NODOC: This is mainly for tests.
// Not stopping you from using it though.  Maybe inspection?
func (c *Client) JSON() map[string]any {
	if c == nil {
		return map[string]any(nil)
	} else {
		q, _ := c.ensurePopulated()
		w := maps.All(*q)
		e := rejectSeq2(w, func(k string, v any) bool { return k == "Profile" || !isJSONMarshalable(v) })
		r := maps.Collect(e)

		return r
	}
}

func (c *Client) Profile() (*Profile, error) {
	var p *Profile

	if q, err := c.ensurePopulated(); err != nil {
		return p, err
	} else if result := obtainFromConfig[*Profile](q, "Profile"); result.isErr() {
		return p, result.error()
	} else {
		return result.unwrapOr(nil), nil
	}
}

func (c *Client) ProfileName() (dir, name *string) {
	i, _ := c.doPopulate() // This doPopulate can fail, but we go ahead.
	result := obtainFromConfig[string](&i.c, "ProfileName")
	op, err := c.ProfileOp()

	if str, ok := result.some(); ok {
		name = &str
	}

	if err == nil {
		dir = new(op.Dir())
	}

	return
}

func (c *Client) ProfileOp() (ProfileAPI, error) {
	if c == nil {
		return nil, NewErrorf("nil client")
	} else if ret := c.params.profileOp; ret == nil {
		return nil, NewErrorf("ProfileOp uninitialized")
	} else {
		return ret, nil
	}
}

func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if c == nil {
		return nil, NewErrorf("nil client")
	} else if doer, err := c.ensureDoer(); err != nil {
		return nil, err
	} else {
		return doer.Do(req)
	}
}

// GetAuth returns the client's automatic authorization, ignoring middleware.
// It may obtain a bearer token over the network using ctx.
func (c *Client) GetAuth(ctx context.Context) (*Authorization, error) {
	if c == nil {
		return nil, NewErrorf("nil client")
	} else if config, err := c.ensurePopulated(); err != nil {
		return nil, err
	} else if doer, err := c.ensureDoer(); err != nil {
		return nil, err
	} else {
		return doer.getAuth(ctx, config)
	}
}

func (c *Client) EndpointConfig() (*EndpointConfig, error) {
	if c == nil {
		return nil, NewErrorf("nil client")
	}

	cfg, err := c.ensurePopulated()
	if err != nil {
		return nil, err
	}

	ret := &EndpointConfig{}

	endpoints, ok, err := obtainFromConfig[map[string]string](cfg, "Endpoints").decompose()

	if err != nil {
		return nil, err
	}

	if ok && endpoints != nil {
		// Copy to avoid external mutation
		ret.Endpoints = make(map[string]string, len(endpoints))
		maps.Copy(ret.Endpoints, endpoints)
	}

	zone, ok, err := obtainFromConfig[string](cfg, "Zone").decompose()

	if err != nil {
		return nil, err
	}

	if ok {
		ret.Zone = zone
	}

	zones, ok, err := obtainFromConfig[[]string](cfg, "Zones").decompose()

	if err != nil {
		return nil, err
	}

	if ok {
		ret.Zones = zones
	}

	// APIRootURL (deprecated) for compatibility
	url, ok, err := obtainFromConfig[string](cfg, "APIRootURL").decompose()

	if err != nil {
		return nil, err
	}

	if ok {
		ret.APIRootURL = url
	}

	defaultZone, ok, err := obtainFromConfig[string](cfg, "DefaultZone").decompose()

	if err != nil {
		return nil, err
	}

	if ok {
		ret.DefaultZone = defaultZone
	}

	return ret, nil
}
func (c *Client) ensurePopulated() (*config, error) {
	if c == nil {
		return nil, NewErrorf("nil client")
	} else if i, err := c.doPopulate(); err != nil {
		return nil, err
	} else {
		return &i.c, nil
	}
}

func (c *Client) ensureDoer() (*doer, error) {
	if c == nil {
		return nil, NewErrorf("nil client")
	} else if i, err := c.doPopulate(); err != nil {
		return nil, err
	} else {
		return i.d, nil
	}
}

func (c *Client) doPopulate() (*inner, error) {
	return c.once.Do(func(i *inner) error {
		i.c = make(config)

		if err := c.params.populate(&i.c); err != nil {
			return err
		} else if i.d, err = newHttpRequestDoer(&i.c); err != nil {
			return err
		} else {
			return nil
		}
	})
}

// :NODOC:
type inner struct {
	c config
	d *doer
}

func isJSONMarshalable(v any) bool {
	enc := json.NewEncoder(io.Discard)
	err := enc.Encode(v)

	if err != nil {
		return false
	} else if v, ok := v.(int64); ok {
		return v != rateLimitWhiteOut
	} else {
		return true
	}
}

var _ ClientAPI = (*Client)(nil)
var _ HttpRequestDoer = (*Client)(nil)
