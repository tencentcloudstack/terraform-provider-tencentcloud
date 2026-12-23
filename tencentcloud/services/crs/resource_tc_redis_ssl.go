package crs

import (
	"context"
	"fmt"
	"log"

	tccommon "github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/common"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	redis "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/redis/v20180412"

	"github.com/tencentcloudstack/terraform-provider-tencentcloud/tencentcloud/internal/helper"
)

func ResourceTencentCloudRedisSsl() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudRedisSslCreate,
		Read:   resourceTencentCloudRedisSslRead,
		Update: resourceTencentCloudRedisSslUpdate,
		Delete: resourceTencentCloudRedisSslDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Required:    true,
				ForceNew:    true,
				Type:        schema.TypeString,
				Description: "The ID of instance.",
			},

			"ssl_config": {
				Required:     true,
				Type:         schema.TypeString,
				ValidateFunc: tccommon.ValidateAllowedStringValue([]string{"enabled", "disabled"}),
				Description:  "The SSL configuration status of the instance: `enabled`,`disabled`.",
			},

			"address_type": {
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeInt,
				Description: "SSL address type. Enumeration values: 0: Unlimited.; 1: Private IPv4 address.; 2: Private IPv6 address.; 3: Public network.; -1: Unspecified. Default value: 0.",
			},

			"cert_source": {
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeInt,
				Description: "Key type. Enumeration values: 0: Tencent Cloud provides; 1: User-defined certificate Default value: 0.",
			},

			"cert_id": {
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeString,
				Description: "Certificate ID of the SSL certificate service. Required when CertSource=1.",
			},

			"ssl_min_version": {
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeString,
				Description: "Min TLS version Enumeration values: TLSv1.0: TLSv1.0; TLSv1.1: TLSv1.1; TLSv1.2: TLSv1.2.",
			},

			"encryption_mode": {
				Optional:    true,
				Computed:    true,
				Type:        schema.TypeString,
				Description: "Target encryption mode Enumeration values: required: Enforced encryption; flexible: Compatible mode Default value: flexible.",
			},
		},
	}
}

func resourceTencentCloudRedisSslCreate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_redis_ssl.create")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		instanceId string
	)
	if v, ok := d.GetOk("instance_id"); ok {
		instanceId = v.(string)
	}

	d.SetId(instanceId)

	return resourceTencentCloudRedisSslUpdate(d, meta)
}

func resourceTencentCloudRedisSslRead(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_redis_ssl.read")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		logId      = tccommon.GetLogId(tccommon.ContextNil)
		ctx        = context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
		service    = RedisService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
		instanceId = d.Id()
	)

	ssl, err := service.DescribeRedisSslById(ctx, instanceId)
	if err != nil {
		return err
	}

	if ssl == nil {
		d.SetId("")
		log.Printf("[WARN]%s resource `tencentcloud_redis_ssl` [%s] not found, please check if it has been deleted.\n", logId, instanceId)
		return nil
	}

	_ = d.Set("instance_id", instanceId)

	if ssl.SSLConfig != nil {
		if *ssl.SSLConfig {
			_ = d.Set("ssl_config", "enabled")
		} else {
			_ = d.Set("ssl_config", "disabled")
		}
	}

	if ssl.AddressType != nil {
		_ = d.Set("address_type", int(*ssl.AddressType))
	}

	if ssl.CertSource != nil {
		_ = d.Set("cert_source", int(*ssl.CertSource))
	}

	if ssl.CertId != nil {
		_ = d.Set("cert_id", *ssl.CertId)
	}

	if ssl.SSLMinVersion != nil {
		_ = d.Set("ssl_min_version", *ssl.SSLMinVersion)
	}

	if ssl.EncryptionMode != nil {
		_ = d.Set("encryption_mode", *ssl.EncryptionMode)
	}

	return nil
}

func resourceTencentCloudRedisSslUpdate(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_redis_ssl.update")()
	defer tccommon.InconsistentCheck(d, meta)()

	var (
		logId      = tccommon.GetLogId(tccommon.ContextNil)
		ctx        = context.WithValue(context.TODO(), tccommon.LogIdKey, logId)
		service    = RedisService{client: meta.(tccommon.ProviderMeta).GetAPIV3Conn()}
		instanceId = d.Id()
		taskId     int64
	)

	if v, ok := d.GetOkExists("ssl_config"); ok {
		config := v.(string)
		if config == "enabled" {
			openSSLRequest := redis.NewOpenSSLRequest()
			if v, ok := d.GetOkExists("address_type"); ok {
				openSSLRequest.AddressType = helper.IntInt64(v.(int))
			}

			if v, ok := d.GetOkExists("cert_source"); ok {
				openSSLRequest.CertSource = helper.IntInt64(v.(int))
			}

			if v, ok := d.GetOk("cert_id"); ok {
				openSSLRequest.CertId = helper.String(v.(string))
			}

			if v, ok := d.GetOk("ssl_min_version"); ok {
				openSSLRequest.SSLMinVersion = helper.String(v.(string))
			}

			if v, ok := d.GetOk("encryption_mode"); ok {
				openSSLRequest.EncryptionMode = helper.String(v.(string))
			}

			openSSLRequest.InstanceId = &instanceId
			err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
				result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseRedisClient().OpenSSL(openSSLRequest)
				if e != nil {
					if ee, ok := e.(*sdkErrors.TencentCloudSDKError); ok {
						if ee.Code == "FailedOperation.SystemError" {
							return resource.NonRetryableError(e)
						}
					}

					return tccommon.RetryError(e)
				} else {
					log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, openSSLRequest.GetAction(), openSSLRequest.ToJsonString(), result.ToJsonString())
				}

				if result == nil || result.Response == nil || result.Response.TaskId == nil {
					return resource.NonRetryableError(fmt.Errorf("OpenSSL response is nil"))
				}

				taskId = *result.Response.TaskId
				return nil
			})

			if err != nil {
				log.Printf("[CRITAL]%s update redis ssl failed, reason:%+v", logId, err)
				return err
			}
		} else {
			closeSSLRequest := redis.NewCloseSSLRequest()
			closeSSLRequest.InstanceId = &instanceId
			err := resource.Retry(tccommon.WriteRetryTimeout, func() *resource.RetryError {
				result, e := meta.(tccommon.ProviderMeta).GetAPIV3Conn().UseRedisClient().CloseSSL(closeSSLRequest)
				if e != nil {
					if ee, ok := e.(*sdkErrors.TencentCloudSDKError); ok {
						if ee.Code == "FailedOperation.SystemError" {
							return resource.NonRetryableError(e)
						}
					}

					return tccommon.RetryError(e)
				} else {
					log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n", logId, closeSSLRequest.GetAction(), closeSSLRequest.ToJsonString(), result.ToJsonString())
				}

				if result == nil || result.Response == nil || result.Response.TaskId == nil {
					return resource.NonRetryableError(fmt.Errorf("CloseSSL response is nil"))
				}

				taskId = *result.Response.TaskId
				return nil
			})

			if err != nil {
				log.Printf("[CRITAL]%s update redis ssl failed, reason:%+v", logId, err)
				return err
			}
		}

		if taskId > 0 {
			err := resource.Retry(6*tccommon.ReadRetryTimeout, func() *resource.RetryError {
				ok, err := service.DescribeTaskInfo(ctx, instanceId, taskId)
				if err != nil {
					if _, ok := err.(*sdkErrors.TencentCloudSDKError); !ok {
						return resource.RetryableError(err)
					} else {
						return resource.NonRetryableError(err)
					}
				}

				if ok {
					return nil
				} else {
					return resource.RetryableError(fmt.Errorf("ssl config is processing"))
				}
			})

			if err != nil {
				log.Printf("[CRITAL]%s redis ssl config fail, reason:%s\n", logId, err.Error())
				return err
			}
		}
	}

	return resourceTencentCloudRedisSslRead(d, meta)
}

func resourceTencentCloudRedisSslDelete(d *schema.ResourceData, meta interface{}) error {
	defer tccommon.LogElapsed("resource.tencentcloud_redis_ssl.delete")()
	defer tccommon.InconsistentCheck(d, meta)()

	return nil
}
