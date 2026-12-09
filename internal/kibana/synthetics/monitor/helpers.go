// Licensed to Elasticsearch B.V. under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. Elasticsearch B.V. licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package monitor

import (
	"strconv"

	"github.com/elastic/terraform-provider-elasticstack/generated/kbapi"
	"github.com/elastic/terraform-provider-elasticstack/internal/utils/typeutils"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// monitorConfigID returns the monitor's saved-object id, which the get/update/delete routes take.
// Kibana sets the response `id` to `custom_heartbeat_id` when that is set, so `id` alone is not usable.
func monitorConfigID(api *kbapi.SyntheticsMonitor) string {
	if id := typeutils.Deref(api.ConfigId); id != "" {
		return id
	}
	return typeutils.Deref(api.Id)
}

func int64ToKibanaHTTPAPIsIcmpMonitorFieldsWait(v types.Int64) *kbapi.KibanaHTTPAPIsIcmpMonitorFields_Wait {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	wait := &kbapi.KibanaHTTPAPIsIcmpMonitorFields_Wait{}
	if err := wait.FromKibanaHTTPAPIsIcmpMonitorFieldsWait0(strconv.FormatInt(v.ValueInt64(), 10)); err != nil {
		return nil
	}
	return wait
}

func int64ToSyntheticsHTTPMonitorFieldsMaxRedirects(v types.Int64) *kbapi.KibanaHTTPAPIsHttpMonitorFields_MaxRedirects {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	maxRedirects := &kbapi.KibanaHTTPAPIsHttpMonitorFields_MaxRedirects{}
	if err := maxRedirects.FromKibanaHTTPAPIsHttpMonitorFieldsMaxRedirects0(strconv.FormatInt(v.ValueInt64(), 10)); err != nil {
		return nil
	}
	return maxRedirects
}
