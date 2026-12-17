# \SchedulingAPI

All URIs are relative to *https://activitysmith.com/api*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CancelScheduledSend**](SchedulingAPI.md#CancelScheduledSend) | **Delete** /scheduled/{schedule_id} | Cancel a scheduled send
[**GetScheduledSend**](SchedulingAPI.md#GetScheduledSend) | **Get** /scheduled/{schedule_id} | Get a scheduled send
[**ListScheduledSends**](SchedulingAPI.md#ListScheduledSends) | **Get** /scheduled | List scheduled sends



## CancelScheduledSend

> ScheduledSendCancelResponse CancelScheduledSend(ctx, scheduleId).Execute()

Cancel a scheduled send



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	scheduleId := "scheduleId_example" // string | The `schedule_id` returned when it was scheduled.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulingAPI.CancelScheduledSend(context.Background(), scheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulingAPI.CancelScheduledSend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelScheduledSend`: ScheduledSendCancelResponse
	fmt.Fprintf(os.Stdout, "Response from `SchedulingAPI.CancelScheduledSend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | The &#x60;schedule_id&#x60; returned when it was scheduled. | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelScheduledSendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ScheduledSendCancelResponse**](ScheduledSendCancelResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetScheduledSend

> ScheduledSendDetailResponse GetScheduledSend(ctx, scheduleId).Execute()

Get a scheduled send



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	scheduleId := "scheduleId_example" // string | The `schedule_id` returned when it was scheduled.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulingAPI.GetScheduledSend(context.Background(), scheduleId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulingAPI.GetScheduledSend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetScheduledSend`: ScheduledSendDetailResponse
	fmt.Fprintf(os.Stdout, "Response from `SchedulingAPI.GetScheduledSend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduleId** | **string** | The &#x60;schedule_id&#x60; returned when it was scheduled. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetScheduledSendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ScheduledSendDetailResponse**](ScheduledSendDetailResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListScheduledSends

> ScheduledSendListResponse ListScheduledSends(ctx).Status(status).Kind(kind).StreamKey(streamKey).Limit(limit).Offset(offset).Execute()

List scheduled sends



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	status := "status_example" // string | Only return scheduled sends with this status. Use `scheduled` to see what is still waiting. Omit for all. (optional)
	kind := "kind_example" // string | Only return this kind of scheduled send. Omit for all. (optional)
	streamKey := "streamKey_example" // string | Only return updates for this Live Activity stream. (optional)
	limit := int32(56) // int32 | Maximum scheduled sends to return. (optional) (default to 50)
	offset := int32(56) // int32 | Scheduled sends to skip. Use `meta.next_offset` from the previous page. (optional) (default to 0)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SchedulingAPI.ListScheduledSends(context.Background()).Status(status).Kind(kind).StreamKey(streamKey).Limit(limit).Offset(offset).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SchedulingAPI.ListScheduledSends``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListScheduledSends`: ScheduledSendListResponse
	fmt.Fprintf(os.Stdout, "Response from `SchedulingAPI.ListScheduledSends`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListScheduledSendsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **status** | **string** | Only return scheduled sends with this status. Use &#x60;scheduled&#x60; to see what is still waiting. Omit for all. | 
 **kind** | **string** | Only return this kind of scheduled send. Omit for all. | 
 **streamKey** | **string** | Only return updates for this Live Activity stream. | 
 **limit** | **int32** | Maximum scheduled sends to return. | [default to 50]
 **offset** | **int32** | Scheduled sends to skip. Use &#x60;meta.next_offset&#x60; from the previous page. | [default to 0]

### Return type

[**ScheduledSendListResponse**](ScheduledSendListResponse.md)

### Authorization

[apiKeyAuth](../README.md#apiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

