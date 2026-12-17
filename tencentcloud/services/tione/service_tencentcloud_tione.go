package tione

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	tionev20211111 "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tione/v20211111"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/connectivity"
	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/ratelimit"
)

func NewTioneService(client *connectivity.TencentCloudClient) TioneService {
	return TioneService{client: client}
}

// TioneService wraps the versioned SDK client of the tione product: every API
// call lives here, with retry and logging.
type TioneService struct {
	client *connectivity.TencentCloudClient
}

// DescribePresetImageList returns the full preset image list. The request
// carries Offset/Limit, so the pagination loop is built into this method: a
// unique-filter query terminates after the first round, a data-source query
// keeps paging until the full set is fetched. The API's TotalCount is an
// internal paging detail and never part of the return value.
func (me *TioneService) DescribePresetImageList(ctx context.Context, request *tionev20211111.DescribePresetImageListRequest) (presetImageList []*tionev20211111.PresetImageInfo, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribePresetImageListResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	presetImageList = make([]*tionev20211111.PresetImageInfo, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribePresetImageList(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe preset image list failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe preset image list failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.PresetImageList) < 1 {
			break
		}

		presetImageList = append(presetImageList, response.Response.PresetImageList...)

		if uint64(len(response.Response.PresetImageList)) < limit {
			break
		}

		offset += limit
	}

	return
}

// DescribeLogs returns the full log list. The request carries Limit and the
// Context cursor, so the cursor-based pagination loop is built into this
// method: the caller never pages by itself and the returned Context stays an
// internal paging detail.
func (me *TioneService) DescribeLogs(ctx context.Context, request *tionev20211111.DescribeLogsRequest) (logList []*tionev20211111.LogIdentity, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeLogsResponse
		limit    = uint64(1000)
	)

	logList = make([]*tionev20211111.LogIdentity, 0)
	request.Limit = &limit

	for {
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeLogs(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe logs failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe logs failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Content) < 1 {
			break
		}

		logList = append(logList, response.Response.Content...)

		if uint64(len(response.Response.Content)) < limit {
			break
		}

		// Cursor-based paging: the next page requires the Context returned by
		// this call; an empty cursor means there are no more pages.
		if response.Response.Context == nil || *response.Response.Context == "" {
			break
		}

		request.Context = response.Response.Context
	}

	return
}

// DescribeEvents returns the full event list. The request carries
// Offset/Limit, so the pagination loop is built into this method: a
// unique-filter query terminates after the first round, a data-source query
// keeps paging until the full set is fetched. The API's TotalCount is an
// internal paging detail and never part of the return value.
func (me *TioneService) DescribeEvents(ctx context.Context, request *tionev20211111.DescribeEventsRequest) (eventList []*tionev20211111.Event, err error) {
	var (
		logId    = tccommon.GetLogId(ctx)
		response *tionev20211111.DescribeEventsResponse
		offset   = uint64(0)
		limit    = uint64(100)
	)

	eventList = make([]*tionev20211111.Event, 0)

	for {
		request.Offset = &offset
		request.Limit = &limit
		errRet := resource.Retry(tccommon.ReadRetryTimeout, func() *resource.RetryError {
			ratelimit.Check(request.GetAction())
			result, e := me.client.UseTioneV20211111Client().DescribeEvents(request)
			if e != nil {
				return tccommon.RetryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
			}

			if result == nil || result.Response == nil {
				return resource.NonRetryableError(fmt.Errorf("describe events failed, Response is nil."))
			}

			response = result
			return nil
		})

		if errRet != nil {
			log.Printf("[CRITAL]%s describe events failed, reason:%+v", logId, errRet)
			return nil, errRet
		}

		if len(response.Response.Events) < 1 {
			break
		}

		eventList = append(eventList, response.Response.Events...)

		if uint64(len(response.Response.Events)) < limit {
			break
		}

		offset += limit
	}

	return
}
