package cetcd

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

// NewCetcdService returns the CETCD (Cloud Native etcd) service wrapper used
// by the framework reference data sources of this product.
func NewCetcdService(client *connectivity.TencentCloudClient) CetcdService {
	return CetcdService{client: client}
}

// CetcdService wraps the versioned SDK client of the cetcd product: every API
// call lives here, with retry and logging.
type CetcdService struct {
	client *connectivity.TencentCloudClient
}

// cetcdInstancesPageSize is the page size used when the service loops
// through DescribeEtcdInstances pages. The cloud API documents 50 as the
// maximum value of Limit.
const cetcdInstancesPageSize uint64 = 50

// DescribeEtcdInstances returns the full list of etcd instances matching the
// query. Pagination is handled internally: the service keeps fetching pages of
// cetcdInstancesPageSize records until the cloud side returns an empty page or
// fewer records than the page size, so callers always get the full result set.
func (me *CetcdService) DescribeEtcdInstances(ctx context.Context, request *cetcdv20220325.DescribeEtcdInstancesRequest) (etcds []*cetcdv20220325.Etcd, errRet error) {
	var (
		logId         = tccommon.GetLogId(ctx)
		offset uint64 = 0
		limit  uint64 = cetcdInstancesPageSize
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	etcds = make([]*cetcdv20220325.Etcd, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit

		var response *cetcdv20220325.DescribeEtcdInstancesResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCetcdV20220325Client().DescribeEtcdInstances(request)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe etcd instances failed, Response is nil."))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
				logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

			response = result
			return nil
		})
		if err != nil {
			errRet = err
			return
		}

		if len(response.Response.Etcds) < 1 {
			break
		}

		etcds = append(etcds, response.Response.Etcds...)

		if uint64(len(response.Response.Etcds)) < limit {
			break
		}

		offset += limit
	}

	return
}

func (me *CetcdService) DescribeEtcdAvailableVersions(ctx context.Context, request *cetcdv20220325.DescribeEtcdAvailableVersionsRequest) (versions []*cetcdv20220325.VersionInstance, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdAvailableVersionsResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdAvailableVersions(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd available versions failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	versions = response.Response.Versions
	return
}

// DescribeEtcdCredentials returns the access credentials of an etcd instance.
// The API carries no pagination fields, so a single retried call is made. The
// response body is never logged: it carries private key material.
func (me *CetcdService) DescribeEtcdCredentials(ctx context.Context, request *cetcdv20220325.DescribeEtcdCredentialsRequest) (credentials []*cetcdv20220325.EtcdCredential, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdCredentialsResponse
	)

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdCredentials(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s]\n", logId, request.GetAction(), request.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd credentials failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe etcd credentials failed, reason:%+v", logId, err)
		errRet = err
		return
	}

	credentials = response.Response.Credentials

	return
}

// DescribeRPCMethodList queries the gRPC method list of the given etcd
// instance pod. The API pages with Offset/Limit, so the full list is fetched
// by the built-in paging loop and TotalCount stays an internal detail.
func (me *CetcdService) DescribeRPCMethodList(ctx context.Context, request *cetcdv20220325.DescribeRPCMethodListRequest) (methodList []*cetcdv20220325.RPCMethod, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeRPCMethodListResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	methodList = make([]*cetcdv20220325.RPCMethod, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseCetcdV20220325Client().DescribeRPCMethodList(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe rpc method list failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe rpc method list failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.MethodList) < 1 {
			break
		}

		methodList = append(methodList, response.Response.MethodList...)

		if len(response.Response.MethodList) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

// DescribeEtcdRegions returns the full list of regions supported by etcd.
// The request has no pagination fields, so a single retried call is enough.
func (me *CetcdService) DescribeEtcdRegions(ctx context.Context, request *cetcdv20220325.DescribeEtcdRegionsRequest) (regions []*cetcdv20220325.RegionInstance, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdRegionsResponse
	)

	regions = make([]*cetcdv20220325.RegionInstance, 0)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdRegions(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd regions failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe etcd regions failed, reason:%+v", logId, err)
		return nil, err
	}

	if len(response.Response.Regions) > 0 {
		regions = append(regions, response.Response.Regions...)
	}

	return
}

// DescribeEtcdQuota queries the etcd cluster quota limit of the current
// account.
func (me *CetcdService) DescribeEtcdQuota(ctx context.Context, request *cetcdv20220325.DescribeEtcdQuotaRequest) (quotaLimit uint64, errRet error) {
	logId := tccommon.GetLogId(ctx)
	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	var response *cetcdv20220325.DescribeEtcdQuotaResponse
	errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdQuota(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd quota failed, Response is nil."))
		}

		response = result
		return nil
	})
	if errRet != nil {
		return
	}

	if response.Response.QuotaLimit == nil {
		errRet = fmt.Errorf("api %s returns empty quota limit", request.GetAction())
		return
	}

	quotaLimit = *response.Response.QuotaLimit

	return
}

// CreateEtcdInstance calls the CreateEtcdInstance API and returns the id of
// the created etcd instance (the InstanceId field of the response). The
// instance is created asynchronously on the cloud side; the caller polls the
// instance status through WaitEtcdInstanceReady before reading it back.
func (me *CetcdService) CreateEtcdInstance(ctx context.Context, request *cetcdv20220325.CreateEtcdInstanceRequest) (instanceId string, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.CreateEtcdInstanceResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().CreateEtcdInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create etcd instance failed, Response is nil."))
		}

		response = result
		return nil
	})
	if errRet != nil {
		return
	}

	if response.Response.InstanceId == nil || *response.Response.InstanceId == "" {
		errRet = fmt.Errorf("api %s returns empty instance id", request.GetAction())
		return
	}

	instanceId = *response.Response.InstanceId

	return
}

// UpgradeEtcdInstance calls the UpgradeEtcdInstance API. The upgrade is
// asynchronous on the cloud side; the caller waits through WaitEtcdInstanceReady.
func (me *CetcdService) UpgradeEtcdInstance(ctx context.Context, request *cetcdv20220325.UpgradeEtcdInstanceRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().UpgradeEtcdInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("upgrade etcd instance failed, Response is nil."))
		}

		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, request.GetAction(), errRet.Error())
	}

	return
}

// ResizeEtcdInstance calls the ResizeEtcdInstance API. The resize is
// asynchronous on the cloud side; the caller waits through WaitEtcdInstanceReady.
func (me *CetcdService) ResizeEtcdInstance(ctx context.Context, request *cetcdv20220325.ResizeEtcdInstanceRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().ResizeEtcdInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("resize etcd instance failed, Response is nil."))
		}

		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, request.GetAction(), errRet.Error())
	}

	return
}

// EnableEtcdInstanceDeletionProtection calls the EnableEtcdInstanceDeletionProtection API.
func (me *CetcdService) EnableEtcdInstanceDeletionProtection(ctx context.Context, request *cetcdv20220325.EnableEtcdInstanceDeletionProtectionRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().EnableEtcdInstanceDeletionProtection(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("enable etcd instance deletion protection failed, Response is nil."))
		}

		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, request.GetAction(), errRet.Error())
	}

	return
}

// DisableEtcdInstanceDeletionProtection calls the DisableEtcdInstanceDeletionProtection API.
func (me *CetcdService) DisableEtcdInstanceDeletionProtection(ctx context.Context, request *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DisableEtcdInstanceDeletionProtection(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("disable etcd instance deletion protection failed, Response is nil."))
		}

		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, request.GetAction(), errRet.Error())
	}

	return
}

// ModifyEtcdConfiguration calls the ModifyEtcdConfiguration API. The
// modification is asynchronous on the cloud side; the caller waits through
// WaitEtcdInstanceReady.
func (me *CetcdService) ModifyEtcdConfiguration(ctx context.Context, request *cetcdv20220325.ModifyEtcdConfigurationRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().ModifyEtcdConfiguration(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify etcd configuration failed, Response is nil."))
		}

		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, request.GetAction(), errRet.Error())
	}

	return
}

// ModifyEtcdAttribute calls the ModifyEtcdAttribute API. The modification is
// asynchronous on the cloud side; the caller waits through WaitEtcdInstanceReady.
func (me *CetcdService) ModifyEtcdAttribute(ctx context.Context, request *cetcdv20220325.ModifyEtcdAttributeRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().ModifyEtcdAttribute(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify etcd attribute failed, Response is nil."))
		}

		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, request.GetAction(), errRet.Error())
	}

	return
}

// DeleteEtcdInstance calls the DeleteEtcdInstance API. The deletion is
// asynchronous on the cloud side; the caller polls DescribeEtcdInstances
// through WaitEtcdInstanceDestroyed until the instance disappears.
func (me *CetcdService) DeleteEtcdInstance(ctx context.Context, request *cetcdv20220325.DeleteEtcdInstanceRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DeleteEtcdInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete etcd instance failed, Response is nil."))
		}

		return nil
	})

	if errRet != nil {
		log.Printf("[CRITAL]%s api[%s] fail, reason[%s]\n", logId, request.GetAction(), errRet.Error())
	}

	return
}

// cetcdInstanceRunningStatus is the stable status of an etcd instance that
// the async waits of this resource poll for.
const cetcdInstanceRunningStatus = "running"

// WaitEtcdInstanceReady polls DescribeEtcdInstances (the polling API named by
// async_info) until the instance reports the stable running status. This is
// the INSTANCE-STATUS wait shape: the write APIs of this product return no
// task id, so the instance itself is polled.
func (me *CetcdService) WaitEtcdInstanceReady(ctx context.Context, instanceId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = cetcdv20220325.NewDescribeEtcdInstancesRequest()
	)

	request.InstanceIds = []*string{&instanceId}
	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseCetcdV20220325Client().DescribeEtcdInstances(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd instances failed, Response is nil."))
		}

		if len(response.Response.Etcds) < 1 {
			return resource.RetryableError(fmt.Errorf("etcd instance %s is not visible yet, waiting for ready", instanceId))
		}

		status := ""
		if response.Response.Etcds[0].Status != nil {
			status = *response.Response.Etcds[0].Status
		}

		switch status {
		case cetcdInstanceRunningStatus:
			return nil
		default:
			// TODO(human): the official document does not enumerate the Status values of
			// an etcd instance; `running` is the stable status assumed by this provider.
			// Confirm the stable and failure statuses with the product team and add a
			// failure branch here if the API reports one.
			return resource.RetryableError(fmt.Errorf("etcd instance %s status is %q, waiting for running", instanceId, status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, instance[%s], reason[%s]\n", logId, request.GetAction(), instanceId, err.Error())
	}

	return
}

// WaitEtcdInstanceDestroyed polls DescribeEtcdInstances until the instance is
// no longer returned: an empty describe answer is the terminal "destroyed"
// state (see the instance-status wait shape in the service template).
func (me *CetcdService) WaitEtcdInstanceDestroyed(ctx context.Context, instanceId string, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = cetcdv20220325.NewDescribeEtcdInstancesRequest()
	)

	request.InstanceIds = []*string{&instanceId}
	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseCetcdV20220325Client().DescribeEtcdInstances(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd instances failed, Response is nil."))
		}

		if len(response.Response.Etcds) < 1 {
			return nil
		}

		return resource.RetryableError(fmt.Errorf("etcd instance %s still exists, waiting for destroyed", instanceId))
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, instance[%s], reason[%s]\n", logId, request.GetAction(), instanceId, err.Error())
	}

	return
}
