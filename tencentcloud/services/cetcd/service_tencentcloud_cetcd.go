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

func NewCetcdService(client *connectivity.TencentCloudClient) CetcdService {
	return CetcdService{client: client}
}

// CetcdService wraps the versioned SDK client of the cetcd product: every API
// call lives here, with retry and logging.
type CetcdService struct {
	client *connectivity.TencentCloudClient
}

// DescribeEtcdCredentials returns the access credentials of an etcd instance.
// The API carries no pagination fields, so a single retried call is made. The
// response body is never logged: it carries private key material.
func (me *CetcdService) DescribeEtcdCredentials(ctx context.Context, request *cetcdv20220325.DescribeEtcdCredentialsRequest) (credentials []*cetcdv20220325.EtcdCredential, errRet error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *cetcdv20220325.DescribeEtcdCredentialsResponse
	)

	errRet = resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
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

	if errRet != nil {
		log.Printf("[CRITAL]%s describe etcd credentials failed, reason:%+v", logId, errRet)
		return
	}

	credentials = response.Response.Credentials

	return
}
