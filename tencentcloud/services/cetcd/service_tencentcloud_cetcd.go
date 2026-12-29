package cetcd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	cetcdv20220325 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cetcd/v20220325"
	tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"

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

// CreateEtcdInstance calls the async CreateEtcdInstance API and returns the
// created instance id. The API response carries no task id; the caller waits
// on the instance with WaitEtcdTaskDone.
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

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create etcd instance failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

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

// DescribeEtcdTasks returns the full list of etcd tasks matching the query.
func (me *CetcdService) DescribeEtcdTasks(ctx context.Context, request *cetcdv20220325.DescribeEtcdTasksRequest) (tasks []*cetcdv20220325.EtcdTaskInfo, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdTasksResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdTasks(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd tasks failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		response = result
		return nil
	})
	if errRet != nil {
		return
	}

	tasks = make([]*cetcdv20220325.EtcdTaskInfo, 0, len(response.Response.Tasks))
	tasks = append(tasks, response.Response.Tasks...)

	return
}

// WaitEtcdTaskDone polls DescribeEtcdTasks for the given instance (filtered
// by the resourceId filter) until every task of the instance has reached the
// "done" life state, or the timeout elapses. A task left in the "process"
// state keeps the wait going.
func (me *CetcdService) WaitEtcdTaskDone(ctx context.Context, instanceId string, timeout time.Duration) (err error) {
	var (
		logId      = tccommon.GetLogId(ctx)
		request    = cetcdv20220325.NewDescribeEtcdTasksRequest()
		filterName = cetcdTaskResourceIDFilterName
	)

	request.Filters = []*cetcdv20220325.Filter{
		{
			Name:   &filterName,
			Values: []*string{&instanceId},
		},
	}

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DescribeEtcdTasks(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe etcd tasks failed, Response is nil."))
		}

		// Any task still in "process" keeps the wait going. Once none is left,
		// judge the most recently updated task: "done" is success, anything
		// else ("abort", an unknown state) is a terminal failure reported at
		// once instead of polling until the timeout.
		var latest *cetcdv20220325.EtcdTaskInfo
		for _, task := range result.Response.Tasks {
			if task == nil || task.LifeState == nil {
				continue
			}

			if *task.LifeState == cetcdTaskLifeStateProcess {
				return resource.RetryableError(fmt.Errorf("instance %s still has a task %s in state %s, waiting", instanceId, etcdTaskType(task), *task.LifeState))
			}

			if latest == nil || etcdTaskUpdatedAfter(task, latest) {
				latest = task
			}
		}

		if latest != nil && *latest.LifeState != cetcdTaskLifeStateDone {
			return resource.NonRetryableError(fmt.Errorf("instance %s task %s ended in state %s", instanceId, etcdTaskType(latest), *latest.LifeState))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, instance[%s], reason[%s]\n", logId, request.GetAction(), instanceId, err.Error())
	}

	return
}

const (
	// cetcdTaskLifeStateProcess is the in-progress life state of an etcd task
	// reported by DescribeEtcdTasks.
	cetcdTaskLifeStateProcess = "process"
	// cetcdTaskLifeStateDone is the successful terminal life state of an etcd
	// task reported by DescribeEtcdTasks.
	cetcdTaskLifeStateDone = "done"
)

// etcdTaskType renders the task type / id of an etcd task for diagnostics.
func etcdTaskType(task *cetcdv20220325.EtcdTaskInfo) string {
	if task == nil {
		return ""
	}

	taskType, taskID := "", ""
	if task.TaskType != nil {
		taskType = *task.TaskType
	}
	if task.TaskID != nil {
		taskID = *task.TaskID
	}

	return fmt.Sprintf("%s(%s)", taskType, taskID)
}

// etcdTaskUpdatedAfter reports whether task a was updated after task b. Tasks
// without an UpdatedAt timestamp sort first.
func etcdTaskUpdatedAfter(a, b *cetcdv20220325.EtcdTaskInfo) bool {
	if a.UpdatedAt == nil {
		return false
	}

	if b.UpdatedAt == nil {
		return true
	}

	return *a.UpdatedAt > *b.UpdatedAt
}

// cetcdTaskResourceIDFilterName is the DescribeEtcdTasks filter name that
// selects the tasks of one resource.
const cetcdTaskResourceIDFilterName = "resourceId"

// ModifyEtcdAttribute calls the async ModifyEtcdAttribute API. The caller waits on the instance with
// WaitEtcdTaskDone.
func (me *CetcdService) ModifyEtcdAttribute(ctx context.Context, request *cetcdv20220325.ModifyEtcdAttributeRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
		_     *cetcdv20220325.ModifyEtcdAttributeResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().ModifyEtcdAttribute(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ModifyEtcdAttribute failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if errRet != nil {
		return
	}

	return
}

// UpgradeEtcdInstance calls the async UpgradeEtcdInstance API. The caller waits on the instance with
// WaitEtcdTaskDone.
func (me *CetcdService) UpgradeEtcdInstance(ctx context.Context, request *cetcdv20220325.UpgradeEtcdInstanceRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
		_     *cetcdv20220325.UpgradeEtcdInstanceResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().UpgradeEtcdInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("UpgradeEtcdInstance failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if errRet != nil {
		return
	}

	return
}

// ModifyEtcdConfiguration calls the async ModifyEtcdConfiguration API. The caller waits on the instance with
// WaitEtcdTaskDone.
func (me *CetcdService) ModifyEtcdConfiguration(ctx context.Context, request *cetcdv20220325.ModifyEtcdConfigurationRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
		_     *cetcdv20220325.ModifyEtcdConfigurationResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().ModifyEtcdConfiguration(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ModifyEtcdConfiguration failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if errRet != nil {
		return
	}

	return
}

// ResizeEtcdInstance calls the async ResizeEtcdInstance API. The caller waits on the instance with
// WaitEtcdTaskDone.
func (me *CetcdService) ResizeEtcdInstance(ctx context.Context, request *cetcdv20220325.ResizeEtcdInstanceRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
		_     *cetcdv20220325.ResizeEtcdInstanceResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().ResizeEtcdInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("ResizeEtcdInstance failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if errRet != nil {
		return
	}

	return
}

// EnableEtcdInstanceDeletionProtection calls the async EnableEtcdInstanceDeletionProtection API. The caller waits on the instance with
// WaitEtcdTaskDone.
func (me *CetcdService) EnableEtcdInstanceDeletionProtection(ctx context.Context, request *cetcdv20220325.EnableEtcdInstanceDeletionProtectionRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
		_     *cetcdv20220325.EnableEtcdInstanceDeletionProtectionResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().EnableEtcdInstanceDeletionProtection(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("EnableEtcdInstanceDeletionProtection failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if errRet != nil {
		return
	}

	return
}

// DisableEtcdInstanceDeletionProtection calls the async DisableEtcdInstanceDeletionProtection API. The caller waits on the instance with
// WaitEtcdTaskDone.
func (me *CetcdService) DisableEtcdInstanceDeletionProtection(ctx context.Context, request *cetcdv20220325.DisableEtcdInstanceDeletionProtectionRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
		_     *cetcdv20220325.DisableEtcdInstanceDeletionProtectionResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DisableEtcdInstanceDeletionProtection(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DisableEtcdInstanceDeletionProtection failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if errRet != nil {
		return
	}

	return
}

// DeleteEtcdInstance calls the async DeleteEtcdInstance API. The caller waits on the instance with
// WaitEtcdTaskDone.
func (me *CetcdService) DeleteEtcdInstance(ctx context.Context, request *cetcdv20220325.DeleteEtcdInstanceRequest) (errRet error) {
	var (
		logId = tccommon.GetLogId(ctx)
		_     *cetcdv20220325.DeleteEtcdInstanceResponse
	)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	errRet = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseCetcdV20220325Client().DeleteEtcdInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("DeleteEtcdInstance failed, Response is nil."))
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
			logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		return nil
	})
	if errRet != nil {
		return
	}

	return
}

// etcdInstanceDescribeResponse is the DescribeEtcdInstances response as the
// cloud actually returns it. The vendored SDK Etcd struct lags behind the live
// API (no ServiceSubnetId / Size / Cpu / Mem / StorageType / SubnetIds /
// SecurityGroupIds / ChargeType / AdvancedConfigurations / Tags ...), so the
// resource reads the full raw shape through tchttp.Response directly. It is
// read-only: write requests still use the SDK structs.
type etcdInstanceDescribeResponse struct {
	*tchttp.BaseResponse
	Response *etcdInstanceDescribeResponseParams `json:"Response"`
}

// ToJsonString renders the raw response for logging.
func (r *etcdInstanceDescribeResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

type etcdInstanceDescribeResponseParams struct {
	Etcds      []*etcdInstanceItem `json:"Etcds"`
	TotalCount *uint64             `json:"TotalCount"`
	RequestId  *string             `json:"RequestId"`
}

// etcdInstanceItem mirrors one Etcd item of the live DescribeEtcdInstances
// response (fields not present in the vendored SDK included).
type etcdInstanceItem struct {
	InstanceId             *string                             `json:"InstanceId"`
	Name                   *string                             `json:"Name"`
	Description            *string                             `json:"Description"`
	VpcId                  *string                             `json:"VpcId"`
	ServiceSubnetId        *string                             `json:"ServiceSubnetId"`
	SubnetIds              []*string                           `json:"SubnetIds"`
	SecurityGroupIds       []*string                           `json:"SecurityGroupIds"`
	Version                *string                             `json:"Version"`
	Size                   *uint64                             `json:"Size"`
	Cpu                    *uint64                             `json:"Cpu"`
	Mem                    *uint64                             `json:"Mem"`
	StorageType            *string                             `json:"StorageType"`
	Members                []*cetcdv20220325.EtcdMember        `json:"Members"`
	AdvancedConfigurations *etcdInstanceAdvancedConfigurations `json:"AdvancedConfigurations"`
	Status                 *string                             `json:"Status"`
	Endpoint               *string                             `json:"Endpoint"`
	InternetEndpoint       *string                             `json:"InternetEndpoint"`
	Tags                   []*cetcdv20220325.Tag               `json:"Tags"`
	ChargeType             *string                             `json:"ChargeType"`
	DeletionProtection     *bool                               `json:"DeletionProtection"`
}

// etcdInstanceAdvancedConfigurations mirrors the AdvancedConfigurations
// object of the live DescribeEtcdInstances response.
type etcdInstanceAdvancedConfigurations struct {
	AutoCompactionConfigurations *cetcdv20220325.EtcdAutoCompactionSettings `json:"AutoCompactionConfigurations"`
	SecurityConfigurations       *cetcdv20220325.EtcdSecuritySettings       `json:"SecurityConfigurations"`
	MonitorSettings              *struct {
		ExistedPrometheusInstanceId *string                                 `json:"ExistedPrometheusInstanceId"`
		UpdatePrometheusInstanceId  *bool                                   `json:"UpdatePrometheusInstanceId"`
		PrometheusCreationParam     *cetcdv20220325.PrometheusCreationParam `json:"PrometheusCreationParam"`
	} `json:"MonitorSettings"`
}

// DescribeEtcdInstancesRaw calls DescribeEtcdInstances and returns the full
// live response shape (see etcdInstanceDescribeResponse). Pagination is built
// in, exactly like DescribeEtcdInstances.
func (me *CetcdService) DescribeEtcdInstancesRaw(ctx context.Context, request *cetcdv20220325.DescribeEtcdInstancesRequest) (etcds []*etcdInstanceItem, errRet error) {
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

	etcds = make([]*etcdInstanceItem, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit

		var response *etcdInstanceDescribeResponse
		err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			response = &etcdInstanceDescribeResponse{BaseResponse: &tchttp.BaseResponse{}}
			e := me.client.UseCetcdV20220325Client().Send(request, response)
			if e != nil {
				return tccommon.RetryError(e)
			}

			if response == nil || response.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe etcd instances failed, Response is nil."))
			}

			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
				logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())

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
