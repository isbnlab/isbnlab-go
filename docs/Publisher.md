# Publisher

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **NullableInt64** |  | [optional] [readonly] 
**Name** | Pointer to **NullableString** |  | [optional] 
**Prefix** | Pointer to **NullableString** |  | [optional] 
**Country** | Pointer to **NullableString** |  | [optional] 
**Url** | Pointer to **NullableString** |  | [optional] 
**Slug** | Pointer to **NullableString** |  | [optional] 
**EditionCount** | Pointer to **NullableInt64** |  | [optional] 

## Methods

### NewPublisher

`func NewPublisher() *Publisher`

NewPublisher instantiates a new Publisher object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPublisherWithDefaults

`func NewPublisherWithDefaults() *Publisher`

NewPublisherWithDefaults instantiates a new Publisher object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Publisher) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Publisher) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Publisher) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *Publisher) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *Publisher) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *Publisher) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetName

`func (o *Publisher) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Publisher) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Publisher) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Publisher) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *Publisher) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *Publisher) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetPrefix

`func (o *Publisher) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *Publisher) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *Publisher) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *Publisher) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.

### SetPrefixNil

`func (o *Publisher) SetPrefixNil(b bool)`

 SetPrefixNil sets the value for Prefix to be an explicit nil

### UnsetPrefix
`func (o *Publisher) UnsetPrefix()`

UnsetPrefix ensures that no value is present for Prefix, not even an explicit nil
### GetCountry

`func (o *Publisher) GetCountry() string`

GetCountry returns the Country field if non-nil, zero value otherwise.

### GetCountryOk

`func (o *Publisher) GetCountryOk() (*string, bool)`

GetCountryOk returns a tuple with the Country field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountry

`func (o *Publisher) SetCountry(v string)`

SetCountry sets Country field to given value.

### HasCountry

`func (o *Publisher) HasCountry() bool`

HasCountry returns a boolean if a field has been set.

### SetCountryNil

`func (o *Publisher) SetCountryNil(b bool)`

 SetCountryNil sets the value for Country to be an explicit nil

### UnsetCountry
`func (o *Publisher) UnsetCountry()`

UnsetCountry ensures that no value is present for Country, not even an explicit nil
### GetUrl

`func (o *Publisher) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *Publisher) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *Publisher) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *Publisher) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *Publisher) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *Publisher) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetSlug

`func (o *Publisher) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *Publisher) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *Publisher) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *Publisher) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### SetSlugNil

`func (o *Publisher) SetSlugNil(b bool)`

 SetSlugNil sets the value for Slug to be an explicit nil

### UnsetSlug
`func (o *Publisher) UnsetSlug()`

UnsetSlug ensures that no value is present for Slug, not even an explicit nil
### GetEditionCount

`func (o *Publisher) GetEditionCount() int64`

GetEditionCount returns the EditionCount field if non-nil, zero value otherwise.

### GetEditionCountOk

`func (o *Publisher) GetEditionCountOk() (*int64, bool)`

GetEditionCountOk returns a tuple with the EditionCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEditionCount

`func (o *Publisher) SetEditionCount(v int64)`

SetEditionCount sets EditionCount field to given value.

### HasEditionCount

`func (o *Publisher) HasEditionCount() bool`

HasEditionCount returns a boolean if a field has been set.

### SetEditionCountNil

`func (o *Publisher) SetEditionCountNil(b bool)`

 SetEditionCountNil sets the value for EditionCount to be an explicit nil

### UnsetEditionCount
`func (o *Publisher) UnsetEditionCount()`

UnsetEditionCount ensures that no value is present for EditionCount, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


