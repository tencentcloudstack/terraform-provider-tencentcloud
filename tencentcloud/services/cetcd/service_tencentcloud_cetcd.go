package cetcd

import (
	"context"
	"fmt"
	"log"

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

// CreateEtcdSnapshotPolicy calls the CreateEtcdSnapshotPolicy API. The API is
// synchronous and its response carries only the request id, so the resource
// identity (instance id + snapshot policy name) is taken from the request
// by the caller; this method only performs the retried call.
func (me *CetcdService) CreateEtcdSnapshotPolicy(ctx context.Context, request *cetcdv20220325.CreateEtcdSnapshotPolicyRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)
	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().CreateEtcdSnapshotPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create etcd snapshot policy failed, Response is nil."))
		}

		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s create etcd snapshot policy failed, reason:%+v", logId, errRet)
	}

	return
}

// CreateEtcdSnapshot creates a snapshot of an etcd instance. The create API is
// synchronous and returns no identifier of its own: the snapshot is addressed
// by the instance id together with the snapshot name, both known to the
// caller, so this method only performs the retried call.
func (me *CetcdService) CreateEtcdSnapshot(ctx context.Context, request *cetcdv20220325.CreateEtcdSnapshotRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().CreateEtcdSnapshot(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create etcd snapshot failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
	}

	return
}

// DescribeEtcdSnapshotPolicies returns the full list of snapshot policies of
// the instance named by the request. The API has no pagination fields, so a
// single retried call fetches the whole list; the caller picks its own item.
func (me *CetcdService) DescribeEtcdSnapshotPolicies(ctx context.Context, request *cetcdv20220325.DescribeEtcdSnapshotPoliciesRequest) (snapshotPolicies []*cetcdv20220325.EtcdSnapshotPolicy, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdSnapshotPoliciesResponse
	)
	errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdSnapshotPolicies(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd snapshot policies failed, Response is nil."))
		}

		response = result
		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s describe etcd snapshot policies failed, reason:%+v", logId, errRet)
		return nil, errRet
	}

	snapshotPolicies = make([]*cetcdv20220325.EtcdSnapshotPolicy, 0, len(response.Response.SnapshotPolicies))
	snapshotPolicies = append(snapshotPolicies, response.Response.SnapshotPolicies...)

	return
}

// DescribeEtcdSnapshots returns the snapshots of one etcd instance. The
// request only carries the instance id (the API has no pagination fields),
// so the caller picks its own snapshot from the returned list.
func (me *CetcdService) DescribeEtcdSnapshots(ctx context.Context, request *cetcdv20220325.DescribeEtcdSnapshotsRequest) (snapshots []*cetcdv20220325.EtcdSnapshot, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdSnapshotsResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	snapshots = make([]*cetcdv20220325.EtcdSnapshot, 0)

	errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdSnapshots(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd snapshots failed, Response is nil."))
		}

		response = result
		return nil
	})
	if errRet != nil {
		return
	}

	log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
		logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

	snapshots = append(snapshots, response.Response.Snapshots...)

	return
}

// ModifyEtcdSnapshotPolicy calls the ModifyEtcdSnapshotPolicy API (synchronous,
// retried write call).
func (me *CetcdService) ModifyEtcdSnapshotPolicy(ctx context.Context, request *cetcdv20220325.ModifyEtcdSnapshotPolicyRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)
	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().ModifyEtcdSnapshotPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify etcd snapshot policy failed, Response is nil."))
		}

		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s modify etcd snapshot policy failed, reason:%+v", logId, errRet)
	}

	return
}

// DeleteEtcdSnapshotPolicy calls the DeleteEtcdSnapshotPolicy API (synchronous,
// retried write call).
func (me *CetcdService) DeleteEtcdSnapshotPolicy(ctx context.Context, request *cetcdv20220325.DeleteEtcdSnapshotPolicyRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)
	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DeleteEtcdSnapshotPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}
		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete etcd snapshot policy failed, Response is nil."))
		}

		return nil
	})
	if errRet != nil {
		log.Printf("[CRITAL]%s delete etcd snapshot policy failed, reason:%+v", logId, errRet)
	}

	return
}

// DeleteEtcdSnapshot deletes one snapshot of an etcd instance. The delete API
// is synchronous, so this method only performs the retried call.
func (me *CetcdService) DeleteEtcdSnapshot(ctx context.Context, request *cetcdv20220325.DeleteEtcdSnapshotRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DeleteEtcdSnapshot(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete etcd snapshot failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
	}

	return
}
