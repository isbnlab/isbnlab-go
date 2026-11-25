# BookBatchRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Isbns** | **[]string** | ISBN-10s or ISBN-13s, hyphens allowed. Up to 25 on Standard, 100 on Pro and 500 on Business; the API refuses more with a 400. | 
**Include** | Pointer to **[]string** | Fields left out by default. Add \&quot;otherEditions\&quot; to get each book&#39;s other editions (Pro and above). | [optional] 

## Methods

### NewBookBatchRequest

`func NewBookBatchRequest(isbns []string, ) *BookBatchRequest`

NewBookBatchRequest instantiates a new BookBatchRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBookBatchRequestWithDefaults

`func NewBookBatchRequestWithDefaults() *BookBatchRequest`

NewBookBatchRequestWithDefaults instantiates a new BookBatchRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIsbns

`func (o *BookBatchRequest) GetIsbns() []string`

GetIsbns returns the Isbns field if non-nil, zero value otherwise.

### GetIsbnsOk

`func (o *BookBatchRequest) GetIsbnsOk() (*[]string, bool)`

GetIsbnsOk returns a tuple with the Isbns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsbns

`func (o *BookBatchRequest) SetIsbns(v []string)`

SetIsbns sets Isbns field to given value.


### GetInclude

`func (o *BookBatchRequest) GetInclude() []string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *BookBatchRequest) GetIncludeOk() (*[]string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *BookBatchRequest) SetInclude(v []string)`

SetInclude sets Include field to given value.

### HasInclude

`func (o *BookBatchRequest) HasInclude() bool`

HasInclude returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


