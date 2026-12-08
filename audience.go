// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knock

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/knocklabs/knock-go/internal/apijson"
	"github.com/knocklabs/knock-go/internal/apiquery"
	"github.com/knocklabs/knock-go/internal/param"
	"github.com/knocklabs/knock-go/internal/requestconfig"
	"github.com/knocklabs/knock-go/option"
	"github.com/knocklabs/knock-go/shared"
)

// An Audience is a segment of users.
//
// AudienceService contains methods and other services that help with interacting
// with the knock API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAudienceService] method instead.
type AudienceService struct {
	Options []option.RequestOption
}

// NewAudienceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAudienceService(opts ...option.RequestOption) (r *AudienceService) {
	r = &AudienceService{}
	r.Options = opts
	return
}

// Adds one or more members to the specified audience.
func (r *AudienceService) AddMembers(ctx context.Context, key string, params AudienceAddMembersParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if key == "" {
		err = errors.New("missing required key parameter")
		return err
	}
	path := fmt.Sprintf("v1/audiences/%s/members", key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, nil, opts...)
	return err
}

// Returns a paginated list of members for the specified audience.
//
// Static audiences list members by the time they were added, newest first.
//
// Dynamic audiences list their current members ordered by user ID. They support
// only forward pagination with `after` and return a `null` `total_count`.
//
// The rate limit depends on the audience type. Static audiences use tier 4, and
// dynamic audiences use tier 2. Requests for static audiences and requests for
// dynamic audiences count against separate limits. We plan to change this endpoint
// to tier 2 for all audience types in a future release. Design your integration
// for tier 2 now.
func (r *AudienceService) ListMembers(ctx context.Context, key string, query AudienceListMembersParams, opts ...option.RequestOption) (res *AudienceListMembersResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audiences/%s/members", key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Removes one or more members from the specified audience.
func (r *AudienceService) RemoveMembers(ctx context.Context, key string, body AudienceRemoveMembersParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if key == "" {
		err = errors.New("missing required key parameter")
		return err
	}
	path := fmt.Sprintf("v1/audiences/%s/members", key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, nil, opts...)
	return err
}

// An audience member.
type AudienceMember struct {
	// The typename of the schema.
	Typename string `json:"__typename" api:"required"`
	// Timestamp when the resource was created.
	AddedAt time.Time `json:"added_at" api:"required" format:"date-time"`
	// A [User](/concepts/users) represents an individual in your system who can
	// receive notifications through Knock. Users are the most common recipients of
	// notifications and are always referenced by your internal identifier.
	User User `json:"user" api:"required"`
	// The unique identifier of the user.
	UserID string `json:"user_id" api:"required"`
	// The unique identifier for the tenant.
	Tenant string             `json:"tenant" api:"nullable"`
	JSON   audienceMemberJSON `json:"-"`
}

// audienceMemberJSON contains the JSON metadata for the struct [AudienceMember]
type audienceMemberJSON struct {
	Typename    apijson.Field
	AddedAt     apijson.Field
	User        apijson.Field
	UserID      apijson.Field
	Tenant      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AudienceMember) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r audienceMemberJSON) RawJSON() string {
	return r.raw
}

// An audience member.
type AudienceMemberRequestParam struct {
	// A set of parameters to inline-identify a user with. Inline identifying the user
	// will ensure that the user is available before the request is executed in Knock.
	// It will perform an upsert for the user you're supplying, replacing any
	// properties specified.
	User param.Field[InlineIdentifyUserRequestParam] `json:"user" api:"required"`
	// The unique identifier for the tenant.
	Tenant param.Field[string] `json:"tenant"`
}

func (r AudienceMemberRequestParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A paginated list of audience members.
type AudienceListMembersResponse struct {
	// A list of audience members.
	Entries []AudienceMember `json:"entries" api:"required"`
	// Pagination information for a list of resources.
	PageInfo AudienceListMembersResponsePageInfo `json:"page_info" api:"required"`
	JSON     audienceListMembersResponseJSON     `json:"-"`
}

// audienceListMembersResponseJSON contains the JSON metadata for the struct
// [AudienceListMembersResponse]
type audienceListMembersResponseJSON struct {
	Entries     apijson.Field
	PageInfo    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AudienceListMembersResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r audienceListMembersResponseJSON) RawJSON() string {
	return r.raw
}

// Pagination information for a list of resources.
type AudienceListMembersResponsePageInfo struct {
	// Same as `page_size`.
	//
	// Deprecated: deprecated
	Limit int64 `json:"limit" api:"required"`
	// The total number of members. `null` for dynamic audiences.
	TotalCount int64                                   `json:"total_count" api:"required,nullable"`
	JSON       audienceListMembersResponsePageInfoJSON `json:"-"`
	shared.PageInfo
}

// audienceListMembersResponsePageInfoJSON contains the JSON metadata for the
// struct [AudienceListMembersResponsePageInfo]
type audienceListMembersResponsePageInfoJSON struct {
	Limit       apijson.Field
	TotalCount  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AudienceListMembersResponsePageInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r audienceListMembersResponsePageInfoJSON) RawJSON() string {
	return r.raw
}

type AudienceAddMembersParams struct {
	// A list of audience members to add. You can add up to 1,000 members per request.
	Members param.Field[[]AudienceMemberRequestParam] `json:"members" api:"required"`
	// Create the audience if it does not exist.
	CreateAudience param.Field[bool] `query:"create_audience"`
}

func (r AudienceAddMembersParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// URLQuery serializes [AudienceAddMembersParams]'s query parameters as
// `url.Values`.
func (r AudienceAddMembersParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceListMembersParams struct {
	// The cursor to fetch entries after.
	After param.Field[string] `query:"after"`
	// The cursor to fetch entries before. Static audiences only.
	Before param.Field[string] `query:"before"`
	// The number of members per page (defaults to 25). Static audiences return at most
	// 25 members per page, and dynamic audiences return at most 1,000. A larger value
	// returns the maximum. For dynamic audiences, set `page_size` up to 1,000 to list
	// many members.
	PageSize param.Field[int64] `query:"page_size"`
}

// URLQuery serializes [AudienceListMembersParams]'s query parameters as
// `url.Values`.
func (r AudienceListMembersParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceRemoveMembersParams struct {
	// A list of audience members to remove. You can remove up to 1,000 members per
	// request.
	Members param.Field[[]AudienceMemberRequestParam] `json:"members" api:"required"`
}

func (r AudienceRemoveMembersParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
