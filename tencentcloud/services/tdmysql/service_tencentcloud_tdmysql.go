package tdmysql

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	tdmysqlv20211122 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tdmysql/v20211122"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	fwHelper "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/framework/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewTdmysqlService(client *connectivity.TencentCloudClient) TdmysqlService {
	return TdmysqlService{client: client}
}

type TdmysqlService struct {
	client *connectivity.TencentCloudClient
}

func (me *TdmysqlService) CreateDBSBackup(ctx context.Context, request *tdmysqlv20211122.CreateDBSBackupRequest) (backupSetId int64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.CreateDBSBackupResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().CreateDBSBackup(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create tdmysql dbs backup failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create tdmysql dbs backup failed, reason:%+v", logId, err)
		return
	}

	if response.Response.BackupSetId == nil {
		err = fmt.Errorf("api %s returns empty backup set id", request.GetAction())
		return
	}

	backupSetId = *response.Response.BackupSetId
	return
}

func (me *TdmysqlService) DescribeDBSBackupSets(ctx context.Context, request *tdmysqlv20211122.DescribeDBSBackupSetsRequest) (items []*tdmysqlv20211122.BackupSetModel, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.DescribeDBSBackupSetsResponse
		offset   = int64(0)
		limit    = int64(200)
	)

	// The named result is initialised here (NOT in the var block above): a
	// named result and a body-level var of the same name do not compile.
	items = make([]*tdmysqlv20211122.BackupSetModel, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTdmysqlV20211122Client().DescribeDBSBackupSets(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe tdmysql dbs backup sets failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe tdmysql dbs backup sets failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Items) < 1 {
			break
		}

		items = append(items, response.Response.Items...)

		if len(response.Response.Items) < int(limit) {
			break
		}

		offset += limit
	}

	return
}

func (me *TdmysqlService) ModifyDBSBackupSetComment(ctx context.Context, request *tdmysqlv20211122.ModifyDBSBackupSetCommentRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyDBSBackupSetComment(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tdmysql dbs backup set comment failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tdmysql dbs backup set comment failed, reason:%+v", logId, err)
	}

	return
}

func (me *TdmysqlService) DeleteDBSBackupSets(ctx context.Context, request *tdmysqlv20211122.DeleteDBSBackupSetsRequest) (err error) {
	logId := tccommon.GetLogId(ctx)
	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DeleteDBSBackupSets(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete tdmysql dbs backup sets failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete tdmysql dbs backup sets failed, reason:%+v", logId, err)
	}

	return
}

// WaitTdmysqlDbsBackupResult polls DescribeDBSBackupSets with the caller
// built request (InstanceId + BackupSetId) until the backup set reports
// BackupStatus "success". Any other status (or a describe answer without the
// set yet) keeps polling until the caller timeout expires — the API exposes
// no failure terminal state, so a backup that never succeeds fails the wait
// by timeout.
func (me *TdmysqlService) WaitTdmysqlDbsBackupResult(ctx context.Context, request *tdmysqlv20211122.DescribeDBSBackupSetsRequest, timeout time.Duration) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeDBSBackupSets(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe tdmysql dbs backup sets failed, Response is nil."))
		}

		for _, item := range result.Response.Items {
			if item.BackupSetId == nil || request.BackupSetId == nil || *item.BackupSetId != *request.BackupSetId {
				continue
			}

			if item.BackupStatus != nil && *item.BackupStatus == "success" {
				return nil
			}

			return resource.RetryableError(fmt.Errorf("tdmysql dbs backup %d status is %s", *request.BackupSetId, fwHelper.StringOrEmpty(item.BackupStatus)))
		}

		// The set is not listed (yet) — keep polling until the timeout.
		return resource.RetryableError(fmt.Errorf("tdmysql dbs backup %d not listed yet", *request.BackupSetId))
	})

	if err != nil {
		log.Printf("[CRITAL]%s wait tdmysql dbs backup success failed, reason:%+v", logId, err)
	}

	return
}

func (me *TdmysqlService) DescribeTdmysqlDbInstanceById(ctx context.Context, instanceId string) (ret *tdmysqlv20211122.DescribeDBInstanceDetailResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := tdmysqlv20211122.NewDescribeDBInstanceDetailRequest()
	response := tdmysqlv20211122.NewDescribeDBInstanceDetailResponse()
	request.InstanceId = helper.String(instanceId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeDBInstanceDetail(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql db instance failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *TdmysqlService) DescribeTdmysqlDBInstanceSSLStatusById(ctx context.Context, instanceId string) (ret *tdmysqlv20211122.DescribeInstanceSSLStatusResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := tdmysqlv20211122.NewDescribeInstanceSSLStatusRequest()
	response := tdmysqlv20211122.NewDescribeInstanceSSLStatusResponse()
	request.InstanceId = helper.String(instanceId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeInstanceSSLStatus(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql db instance ssl status failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *TdmysqlService) DescribeTdmysqlDBInstanceDataReservedSpaceById(ctx context.Context, instanceId string) (ret *tdmysqlv20211122.DescribeInstanceDataReservedSpaceResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := tdmysqlv20211122.NewDescribeInstanceDataReservedSpaceRequest()
	response := tdmysqlv20211122.NewDescribeInstanceDataReservedSpaceResponse()
	request.InstanceId = helper.String(instanceId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeInstanceDataReservedSpace(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql db instance data reserved space failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

// DescribeDBSBackupPolicy reads the TDSQL Boundless (tdmysql) DBS backup
// policy of one instance. Singleton describe shape: the response carries a
// policy list, so an answer without any item is turned into the shared
// fwHelper.ErrNotFound sentinel (never an error-code special case).
func (me *TdmysqlService) DescribeDBSBackupPolicy(ctx context.Context, request *tdmysqlv20211122.DescribeDBSBackupPolicyRequest) (ret *tdmysqlv20211122.DescribeDBSBackupPolicyResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	response := tdmysqlv20211122.NewDescribeDBSBackupPolicyResponse()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeDBSBackupPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql DBS backup policy failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	if len(response.Response.Items) < 1 {
		errRet = fwHelper.ErrNotFound
		return
	}

	ret = response.Response
	return
}

// ModifyDBSBackupPolicy writes the TDSQL Boundless (tdmysql) DBS backup
// policy of one instance. Synchronous write: no task id is returned, the
// caller reads the configuration back through DescribeDBSBackupPolicy.
func (me *TdmysqlService) ModifyDBSBackupPolicy(ctx context.Context, request *tdmysqlv20211122.ModifyDBSBackupPolicyRequest) (errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyDBSBackupPolicy(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Modify tdmysql DBS backup policy failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		errRet = err
	}

	return
}

func (me *TdmysqlService) DescribeSaleInfo(ctx context.Context, request *tdmysqlv20211122.DescribeSaleInfoRequest) (regionList []*tdmysqlv20211122.DescribeSaleRegionInfo, errRet error) {
	logId := tccommon.GetLogId(ctx)

	response := tdmysqlv20211122.NewDescribeSaleInfoResponse()

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeSaleInfo(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql sale info failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	regionList = response.Response.RegionList
	return
}

func (me *TdmysqlService) DescribeTdmysqlDBSecurityGroupsById(ctx context.Context, instanceId string) (ret *tdmysqlv20211122.DescribeDBSecurityGroupsResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	request := tdmysqlv20211122.NewDescribeDBSecurityGroupsRequest()
	response := tdmysqlv20211122.NewDescribeDBSecurityGroupsResponse()
	request.InstanceId = helper.String(instanceId)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeDBSecurityGroups(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql db security groups failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	ret = response.Response
	return
}

func (me *TdmysqlService) ModifyTdmysqlUserPrivileges(ctx context.Context, request *tdmysqlv20211122.ModifyUserPrivilegesRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if err != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), err.Error())
		}
	}()

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyUserPrivileges(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Modify tdmysql user privileges failed, Response is nil."))
		}

		return nil
	})

	return
}

func (me *TdmysqlService) DescribeTdmysqlUserPrivileges(ctx context.Context, request *tdmysqlv20211122.DescribeUserPrivilegesRequest) (ret *tdmysqlv20211122.DescribeUserPrivilegesResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeUserPrivileges(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql user privileges failed, Response is nil."))
		}

		ret = result.Response
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	// Singleton describe shape: an answer without any privilege item means
	// "confirmed absent" — report the shared sentinel so the caller can
	// remove the resource from state (never a per-resource errors.New).
	if len(ret.Privileges) < 1 {
		errRet = fmt.Errorf("describe tdmysql user privileges: %w", fwHelper.ErrNotFound)

		return
	}

	return
}

// CreateTdmysqlUsers wraps CreateUsers: it performs the retried write call and
// returns the created resource id (instance_id#user_name#host, parent-first
// join of the request addressing fields) together with the async flow id the
// wait helper below polls. The flow id field name and Go type come from the
// vendored SDK response struct (FlowId *int64).
func (me *TdmysqlService) CreateTdmysqlUsers(ctx context.Context, request *tdmysqlv20211122.CreateUsersRequest) (usersId string, flowId int64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.CreateUsersResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().CreateUsers(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create tdmysql users failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create tdmysql users failed, reason:%+v", logId, err)
		return
	}

	if request.InstanceId == nil || len(request.Users) < 1 || request.Users[0].UserName == nil || request.Users[0].Host == nil {
		err = fmt.Errorf("api %s returns no user addressing fields", request.GetAction())
		return
	}

	usersId = helper.IdFormat(*request.InstanceId, *request.Users[0].UserName, *request.Users[0].Host)
	if response.Response.FlowId != nil {
		flowId = *response.Response.FlowId
	}

	return
}

// DescribeTdmysqlUsers wraps DescribeUsers: the caller builds the filter
// request (instance id); this method returns the FULL user list. The API has
// no pagination fields, so a single retried call is kept.
func (me *TdmysqlService) DescribeTdmysqlUsers(ctx context.Context, request *tdmysqlv20211122.DescribeUsersRequest) (users []*tdmysqlv20211122.UserInfo, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.DescribeUsersResponse
	)

	users = make([]*tdmysqlv20211122.UserInfo, 0)

	err = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeUsers(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("describe tdmysql users failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s describe tdmysql users failed, reason:%+v", logId, err)
		return nil, err
	}

	users = append(users, response.Response.Users...)

	return
}

// DeleteTdmysqlUsers wraps DeleteUsers: the caller builds the delete request;
// this method only performs the retried call and returns the async flow id
// (FlowId *int64 in the vendored SDK response struct) the wait helper polls.
func (me *TdmysqlService) DeleteTdmysqlUsers(ctx context.Context, request *tdmysqlv20211122.DeleteUsersRequest) (flowId int64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.DeleteUsersResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DeleteUsers(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("delete tdmysql users failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s delete tdmysql users failed, reason:%+v", logId, err)
		return
	}

	if response.Response.FlowId != nil {
		flowId = *response.Response.FlowId
	}

	return
}

// ResetTdmysqlUsersPassword wraps ResetUsersPassword: the caller builds the
// reset request; this method only performs the retried call and returns the
// async flow id (FlowId *int64 in the vendored SDK response struct) the wait
// helper polls. EncryptedPassword is intentionally not handled — the provider
// always sends the plain-text Password.
func (me *TdmysqlService) ResetTdmysqlUsersPassword(ctx context.Context, request *tdmysqlv20211122.ResetUsersPasswordRequest) (flowId int64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.ResetUsersPasswordResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ResetUsersPassword(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("reset tdmysql users password failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s reset tdmysql users password failed, reason:%+v", logId, err)
		return
	}

	if response.Response.FlowId != nil {
		flowId = *response.Response.FlowId
	}

	return
}

// WaitTdmysqlUsersResult is the async FLOW wait for tdmysql user tasks: it
// polls DescribeFlow by the flow id returned by CreateUsers / DeleteUsers
// until the flow reaches a terminal state. The terminal status values follow
// the shipped SDKv2 reference (FLOW_STATUS_SUCCESS / FAILED / PAUSED).
func (me *TdmysqlService) WaitTdmysqlUsersResult(ctx context.Context, flowId int64, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tdmysqlv20211122.NewDescribeFlowRequest()
	)

	request.FlowId = helper.Int64(flowId)
	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTdmysqlV20211122Client().DescribeFlow(request)
		if e != nil {
			// Error codes get ZERO second-guessing: retry classification is
			// tccommon.RetryError's job.
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil || response.Response.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeFlow task %d returns empty status", flowId))
		}

		switch *response.Response.Status {
		case FLOW_STATUS_SUCCESS:
			return nil
		case FLOW_STATUS_FAILED, FLOW_STATUS_PAUSED:
			return resource.NonRetryableError(fmt.Errorf("tdmysql user flow %d failed, status is %s", flowId, *response.Response.Status))
		default:
			return resource.RetryableError(fmt.Errorf("tdmysql user flow %d status is %s", flowId, *response.Response.Status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, flow[%d], reason[%s]\n", logId, request.GetAction(), flowId, err.Error())
	}

	return
}

func (me *TdmysqlService) DescribeDBEngines(ctx context.Context, request *tdmysqlv20211122.DescribeDBEnginesRequest) (ret []*tdmysqlv20211122.DBEngineInfo, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeDBEngines(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql db engines failed, Response is nil."))
		}

		ret = result.Response.Items
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

func (me *TdmysqlService) DescribeSpecs(ctx context.Context, request *tdmysqlv20211122.DescribeSpecsRequest) (hybridNodeSpecs []*tdmysqlv20211122.StorageNodeSpec, serverlessCcuSpec []*tdmysqlv20211122.ServerlessCcu, serverlessNodeNumSpec *tdmysqlv20211122.ServerlessNodeNumSpec, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeSpecs(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql specs failed, Response is nil."))
		}

		hybridNodeSpecs = result.Response.HybridNodeSpecs
		serverlessCcuSpec = result.Response.ServerlessCcuSpec
		serverlessNodeNumSpec = result.Response.ServerlessNodeNumSpec
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

// CreateStandbyDBInstance creates a TDSQL Boundless standby (disaster
// recovery) instance. The API is ASYNC: the response carries the new
// standby instance id plus the flow id of the creation task, both of which
// the caller needs (the flow id only feeds WaitTdmysqlFlowResult).
func (me *TdmysqlService) CreateStandbyDBInstance(ctx context.Context, request *tdmysqlv20211122.CreateStandbyDBInstanceRequest) (instanceId string, flowId int64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.CreateStandbyDBInstanceResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().CreateStandbyDBInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("create tdmysql standby db instance failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s create tdmysql standby db instance failed, reason:%+v", logId, err)
		return
	}

	if response.Response.InstanceId == nil {
		err = fmt.Errorf("api %s returns empty instance id", request.GetAction())
		return
	}

	instanceId = *response.Response.InstanceId
	if response.Response.FlowId != nil {
		flowId = *response.Response.FlowId
	}

	return
}

// DescribeDBInstanceDetailById is the EXACT-lookup read for TDSQL Boundless
// instances: the API takes the instance id and returns the single detail.
func (me *TdmysqlService) DescribeDBInstanceDetailById(ctx context.Context, request *tdmysqlv20211122.DescribeDBInstanceDetailRequest) (ret *tdmysqlv20211122.DescribeDBInstanceDetailResponseParams, errRet error) {
	logId := tccommon.GetLogId(ctx)

	defer func() {
		if errRet != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n", logId, request.GetAction(), request.ToJsonString(), errRet.Error())
		}
	}()

	err := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DescribeDBInstanceDetail(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("Describe tdmysql standby db instance failed, Response is nil."))
		}

		ret = result.Response
		return nil
	})

	if err != nil {
		errRet = err
		return
	}

	return
}

// ModifyInstanceNetwork switches the standby instance to another VPC/subnet.
// The API is async per the shipped API docs, but the vendored response
// struct carries no flow id, so the caller waits on the instance status via
// WaitTdmysqlInstanceNetworkResult instead.
func (me *TdmysqlService) ModifyInstanceNetwork(ctx context.Context, request *tdmysqlv20211122.ModifyInstanceNetworkRequest) (err error) {
	var (
		logId = tccommon.GetLogId(ctx)
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyInstanceNetwork(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tdmysql standby db instance network failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tdmysql standby db instance network failed, reason:%+v", logId, err)
	}

	return
}

// ModifyDBInstance modifies the standby instance specification (in-place
// spec change). The API is ASYNC: the returned flow id feeds
// WaitTdmysqlFlowResult.
func (me *TdmysqlService) ModifyDBInstance(ctx context.Context, request *tdmysqlv20211122.ModifyDBInstanceRequest) (flowId int64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.ModifyDBInstanceResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyDBInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tdmysql standby db instance failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tdmysql standby db instance failed, reason:%+v", logId, err)
		return
	}

	if response.Response.FlowId != nil {
		flowId = *response.Response.FlowId
	}

	return
}

// ExpandInstance scales out the standby instance (storage nodes, zones,
// replicas). The API is ASYNC: the returned flow id feeds
// WaitTdmysqlFlowResult.
func (me *TdmysqlService) ExpandInstance(ctx context.Context, request *tdmysqlv20211122.ExpandInstanceRequest) (flowId int64, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tdmysqlv20211122.ExpandInstanceResponse
	)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ExpandInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("expand tdmysql standby db instance failed, Response is nil."))
		}

		response = result
		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s expand tdmysql standby db instance failed, reason:%+v", logId, err)
		return
	}

	if response.Response.FlowId != nil {
		flowId = *response.Response.FlowId
	}

	return
}

// ModifyDBInstanceVPort changes the VPC port of the standby instance. The
// API is SYNCHRONOUS from the caller's perspective: it returns a flow id,
// but the shipped SDKv2 tdmysql db_instance reference does not poll it, so
// the wait is skipped here too.
func (me *TdmysqlService) ModifyDBInstanceVPort(ctx context.Context, request *tdmysqlv20211122.ModifyDBInstanceVPortRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyDBInstanceVPort(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tdmysql standby db instance vport failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tdmysql standby db instance vport failed, reason:%+v", logId, err)
	}

	return
}

// ModifyInstanceName renames the standby instance (synchronous API).
func (me *TdmysqlService) ModifyInstanceName(ctx context.Context, request *tdmysqlv20211122.ModifyInstanceNameRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyInstanceName(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tdmysql standby db instance name failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tdmysql standby db instance name failed, reason:%+v", logId, err)
	}

	return
}

// ModifyDBInstanceSecurityGroups binds a new security-group list to the
// standby instance (synchronous API).
func (me *TdmysqlService) ModifyDBInstanceSecurityGroups(ctx context.Context, request *tdmysqlv20211122.ModifyDBInstanceSecurityGroupsRequest) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().ModifyDBInstanceSecurityGroups(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("modify tdmysql standby db instance security groups failed, Response is nil."))
		}

		return nil
	})

	if err != nil {
		log.Printf("[CRITAL]%s modify tdmysql standby db instance security groups failed, reason:%+v", logId, err)
	}

	return
}

// IsolateDBInstance isolates (recycles) the standby instance. The response
// reports the outcome through SuccessInstanceIds/FailedInstanceIds, so the
// caller's instance id must appear in the success list.
func (me *TdmysqlService) IsolateDBInstance(ctx context.Context, request *tdmysqlv20211122.IsolateDBInstanceRequest, instanceId string) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().IsolateDBInstance(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("isolate tdmysql standby db instance failed, Response is nil."))
		}

		if result.Response.SuccessInstanceIds != nil {
			for _, id := range result.Response.SuccessInstanceIds {
				if id != nil && *id == instanceId {
					return nil
				}
			}
		}

		return resource.NonRetryableError(fmt.Errorf("isolate tdmysql standby db instance failed, instanceId %s not in SuccessInstanceIds.", instanceId))
	})

	if err != nil {
		log.Printf("[CRITAL]%s isolate tdmysql standby db instance failed, reason:%+v", logId, err)
	}

	return
}

// DestroyInstances destroys the isolated standby instance. The response
// reports the outcome through SuccessInstanceIds/FailedInstanceIds, so the
// caller's instance id must appear in the success list.
func (me *TdmysqlService) DestroyInstances(ctx context.Context, request *tdmysqlv20211122.DestroyInstancesRequest, instanceId string) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		result, e := me.client.UseTdmysqlV20211122Client().DestroyInstances(request)
		if e != nil {
			return tccommon.RetryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}

		if result == nil || result.Response == nil {
			return resource.NonRetryableError(fmt.Errorf("destroy tdmysql standby db instance failed, Response is nil."))
		}

		if result.Response.SuccessInstanceIds != nil {
			for _, id := range result.Response.SuccessInstanceIds {
				if id != nil && *id == instanceId {
					return nil
				}
			}
		}

		return resource.NonRetryableError(fmt.Errorf("destroy tdmysql standby db instance failed, instanceId %s not in SuccessInstanceIds.", instanceId))
	})

	if err != nil {
		log.Printf("[CRITAL]%s destroy tdmysql standby db instance failed, reason:%+v", logId, err)
	}

	return
}

// WaitTdmysqlFlowResult is the TASK-ID wait shape for tdmysql flows: it
// polls DescribeFlow by the flow id returned by CreateStandbyDBInstance /
// ModifyDBInstance / ExpandInstance until the flow reaches a terminal
// state. The terminal status values follow the shipped SDKv2 reference
// (FLOW_STATUS_SUCCESS / FAILED / PAUSED).
func (me *TdmysqlService) WaitTdmysqlFlowResult(ctx context.Context, flowId int64, timeout time.Duration) (err error) {
	var (
		logId   = tccommon.GetLogId(ctx)
		request = tdmysqlv20211122.NewDescribeFlowRequest()
	)

	request.FlowId = helper.Int64(flowId)
	err = resource.Retry(timeout, func() *resource.RetryError {
		ratelimit.Check(request.GetAction())
		response, e := me.client.UseTdmysqlV20211122Client().DescribeFlow(request)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if response == nil || response.Response == nil || response.Response.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeFlow task %d returns empty status", flowId))
		}

		switch *response.Response.Status {
		case FLOW_STATUS_SUCCESS:
			return nil
		case FLOW_STATUS_FAILED, FLOW_STATUS_PAUSED:
			return resource.NonRetryableError(fmt.Errorf("tdmysql flow %d failed, status is %s", flowId, *response.Response.Status))
		default:
			return resource.RetryableError(fmt.Errorf("tdmysql flow %d status is %s", flowId, *response.Response.Status))
		}
	})

	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, flow[%d], reason[%s]\n", logId, request.GetAction(), flowId, err.Error())
	}

	return
}

// WaitTdmysqlInstanceNetworkResult polls DescribeDBInstanceDetail after a
// network switch until the instance reports the RUNNING terminal state
// (shipped SDKv2 reference value DB_INSTANCE_STATUS_RUNNING).
func (me *TdmysqlService) WaitTdmysqlInstanceNetworkResult(ctx context.Context, instanceId string, timeout time.Duration) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(timeout, func() *resource.RetryError {
		detailRequest := tdmysqlv20211122.NewDescribeDBInstanceDetailRequest()
		detailRequest.InstanceId = helper.String(instanceId)
		detail, e := me.DescribeDBInstanceDetailById(ctx, detailRequest)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if detail.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeDBInstanceDetail instance %s returns empty status", instanceId))
		}

		if *detail.Status == DB_INSTANCE_STATUS_RUNNING {
			return nil
		}

		return resource.RetryableError(fmt.Errorf("tdmysql instance %s network switch is running, status is %s", instanceId, *detail.Status))
	})

	if err != nil {
		log.Printf("[CRITAL]%s wait tdmysql instance network switch fail, instance[%s], reason[%s]\n", logId, instanceId, err.Error())
	}

	return
}

// WaitTdmysqlInstanceIsolated polls DescribeDBInstanceDetail after the
// isolate call until the instance reports the ISOLATED terminal state
// (shipped SDKv2 reference value DB_INSTANCE_STATUS_ISOLATED).
func (me *TdmysqlService) WaitTdmysqlInstanceIsolated(ctx context.Context, instanceId string, timeout time.Duration) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(timeout, func() *resource.RetryError {
		detailRequest := tdmysqlv20211122.NewDescribeDBInstanceDetailRequest()
		detailRequest.InstanceId = helper.String(instanceId)
		detail, e := me.DescribeDBInstanceDetailById(ctx, detailRequest)
		if e != nil {
			return tccommon.RetryError(e)
		}

		if detail.Status == nil {
			return resource.NonRetryableError(fmt.Errorf("DescribeDBInstanceDetail instance %s returns empty status", instanceId))
		}

		if *detail.Status == DB_INSTANCE_STATUS_ISOLATED {
			return nil
		}

		return resource.RetryableError(fmt.Errorf("waiting for tdmysql instance %s to be isolated, status is %s", instanceId, *detail.Status))
	})

	if err != nil {
		log.Printf("[CRITAL]%s wait tdmysql instance isolated fail, instance[%s], reason[%s]\n", logId, instanceId, err.Error())
	}

	return
}

// WaitTdmysqlInstanceDestroyed polls DescribeDBInstanceDetail after the
// destroy call until the instance is gone: the API answers with the
// DESTROY_DB_INSTANCE_SUCCESS_ERROR_CODE error code once the instance no
// longer exists (shipped SDKv2 reference behaviour).
func (me *TdmysqlService) WaitTdmysqlInstanceDestroyed(ctx context.Context, instanceId string, timeout time.Duration) (err error) {
	logId := tccommon.GetLogId(ctx)

	err = resource.Retry(timeout, func() *resource.RetryError {
		destroyWaitRequest := tdmysqlv20211122.NewDescribeDBInstanceDetailRequest()
		destroyWaitRequest.InstanceId = helper.String(instanceId)
		_, e := me.client.UseTdmysqlV20211122Client().DescribeDBInstanceDetail(destroyWaitRequest)
		if e != nil {
			if sdkErr, ok := e.(*sdkErrors.TencentCloudSDKError); ok {
				if sdkErr.Code == DESTROY_DB_INSTANCE_SUCCESS_ERROR_CODE {
					return nil
				}
			}

			return tccommon.RetryError(e)
		}

		return resource.RetryableError(fmt.Errorf("waiting for tdmysql instance %s to be destroyed", instanceId))
	})

	if err != nil {
		log.Printf("[CRITAL]%s wait tdmysql instance destroyed fail, instance[%s], reason[%s]\n", logId, instanceId, err.Error())
	}

	return
}
