// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knock_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/knocklabs/knock-go"
	"github.com/knocklabs/knock-go/internal/testutil"
	"github.com/knocklabs/knock-go/option"
	"github.com/knocklabs/knock-go/shared"
)

func TestUserBulkDelete(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := knock.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Users.Bulk.Delete(context.TODO(), knock.UserBulkDeleteParams{
		UserIDs: knock.F([]string{"user_1", "user_2"}),
	})
	if err != nil {
		var apierr *knock.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestUserBulkIdentify(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := knock.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Users.Bulk.Identify(context.TODO(), knock.UserBulkIdentifyParams{
		Users: knock.F([]knock.InlineIdentifyUserRequestParam{{
			ID:     knock.F("user_1"),
			Avatar: knock.F("avatar"),
			ChannelData: knock.F(knock.InlineChannelDataRequestParam{
				"97c5837d-c65c-4d54-aa39-080eeb81c69d": knock.PushChannelDataTokensOnlyParam{
					Tokens: knock.F([]string{"push_token_123"}),
				},
			}),
			CreatedAt:   knock.F(time.Now()),
			Email:       knock.F("jane@ingen.net"),
			Locale:      knock.F("locale"),
			Name:        knock.F("Jane Doe"),
			PhoneNumber: knock.F("phone_number"),
			Preferences: knock.F(knock.InlinePreferenceSetRequestParam{
				"default": knock.PreferenceSetRequestParam{
					PersistenceStrategy: knock.F(knock.PreferenceSetRequest_PersistenceStrategyMerge),
					Categories: knock.F(map[string]knock.PreferenceSetRequestCategoriesUnionParam{
						"marketing": shared.UnionBool(false),
						"transactional": knock.PreferenceSetRequestCategoriesPreferenceSetWorkflowCategorySettingObjectParam{
							ChannelTypes: knock.F(knock.PreferenceSetChannelTypesParam{
								Chat: knock.F[knock.PreferenceSetChannelTypesChatUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								Email: knock.F[knock.PreferenceSetChannelTypesEmailUnionParam](shared.UnionBool(false)),
								HTTP: knock.F[knock.PreferenceSetChannelTypesHTTPUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								InAppFeed: knock.F[knock.PreferenceSetChannelTypesInAppFeedUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								Push: knock.F[knock.PreferenceSetChannelTypesPushUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								SMS: knock.F[knock.PreferenceSetChannelTypesSMSUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
							}),
							Channels: knock.F(map[string]knock.PreferenceSetRequestCategoriesPreferenceSetWorkflowCategorySettingObjectChannelsUnionParam{
								"aef6e715-df82-4ab6-b61e-b743e249f7b6": shared.UnionBool(true),
							}),
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("frog_genome"),
								Operator: knock.F(shared.ConditionOperatorContains),
								Variable: knock.F("specimen.dna_sequence"),
							}}),
						},
					}),
					ChannelTypes: knock.F(knock.PreferenceSetChannelTypesParam{
						Chat: knock.F[knock.PreferenceSetChannelTypesChatUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						Email: knock.F[knock.PreferenceSetChannelTypesEmailUnionParam](shared.UnionBool(true)),
						HTTP: knock.F[knock.PreferenceSetChannelTypesHTTPUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						InAppFeed: knock.F[knock.PreferenceSetChannelTypesInAppFeedUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						Push: knock.F[knock.PreferenceSetChannelTypesPushUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						SMS: knock.F[knock.PreferenceSetChannelTypesSMSUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
					}),
					Channels: knock.F(map[string]knock.PreferenceSetRequestChannelsUnionParam{
						"2f641633-95d3-4555-9222-9f1eb7888a80": knock.PreferenceSetChannelSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						},
						"aef6e715-df82-4ab6-b61e-b743e249f7b6": shared.UnionBool(true),
					}),
					CommercialSubscribed: knock.F[knock.PreferenceSetRequestCommercialSubscribedUnionParam](shared.UnionBool(true)),
					Workflows: knock.F(map[string]knock.PreferenceSetRequestWorkflowsUnionParam{
						"dinosaurs-loose": knock.PreferenceSetRequestWorkflowsPreferenceSetWorkflowCategorySettingObjectParam{
							ChannelTypes: knock.F(knock.PreferenceSetChannelTypesParam{
								Chat: knock.F[knock.PreferenceSetChannelTypesChatUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								Email: knock.F[knock.PreferenceSetChannelTypesEmailUnionParam](shared.UnionBool(true)),
								HTTP: knock.F[knock.PreferenceSetChannelTypesHTTPUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								InAppFeed: knock.F[knock.PreferenceSetChannelTypesInAppFeedUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								Push: knock.F[knock.PreferenceSetChannelTypesPushUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
								SMS: knock.F[knock.PreferenceSetChannelTypesSMSUnionParam](knock.PreferenceSetChannelTypeSettingParam{
									Conditions: knock.F([]shared.ConditionParam{{
										Argument: knock.F("US"),
										Operator: knock.F(shared.ConditionOperatorEqualTo),
										Variable: knock.F("recipient.country_code"),
									}}),
								}),
							}),
							Channels: knock.F(map[string]knock.PreferenceSetRequestWorkflowsPreferenceSetWorkflowCategorySettingObjectChannelsUnionParam{
								"aef6e715-df82-4ab6-b61e-b743e249f7b6": shared.UnionBool(true),
							}),
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("frog_genome"),
								Operator: knock.F(shared.ConditionOperatorContains),
								Variable: knock.F("specimen.dna_sequence"),
							}}),
						},
					}),
				},
			}),
			Timezone: knock.F("America/New_York"),
		}}),
	})
	if err != nil {
		var apierr *knock.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestUserBulkSetPreferencesWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := knock.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Users.Bulk.SetPreferences(context.TODO(), knock.UserBulkSetPreferencesParams{
		Preferences: knock.F(knock.UserBulkSetPreferencesParamsPreferences{
			ID:                  knock.F("default"),
			PersistenceStrategy: knock.F(knock.UserBulkSetPreferencesParamsPreferencesPersistenceStrategyMerge),
			Categories: knock.F(map[string]knock.UserBulkSetPreferencesParamsPreferencesCategoriesUnion{
				"marketing": shared.UnionBool(false),
				"transactional": knock.UserBulkSetPreferencesParamsPreferencesCategoriesPreferenceSetWorkflowCategorySettingObject{
					ChannelTypes: knock.F(knock.PreferenceSetChannelTypesParam{
						Chat: knock.F[knock.PreferenceSetChannelTypesChatUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						Email: knock.F[knock.PreferenceSetChannelTypesEmailUnionParam](shared.UnionBool(false)),
						HTTP: knock.F[knock.PreferenceSetChannelTypesHTTPUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						InAppFeed: knock.F[knock.PreferenceSetChannelTypesInAppFeedUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						Push: knock.F[knock.PreferenceSetChannelTypesPushUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						SMS: knock.F[knock.PreferenceSetChannelTypesSMSUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
					}),
					Channels: knock.F(map[string]knock.UserBulkSetPreferencesParamsPreferencesCategoriesPreferenceSetWorkflowCategorySettingObjectChannelsUnion{
						"aef6e715-df82-4ab6-b61e-b743e249f7b6": shared.UnionBool(true),
					}),
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("frog_genome"),
						Operator: knock.F(shared.ConditionOperatorContains),
						Variable: knock.F("specimen.dna_sequence"),
					}}),
				},
			}),
			ChannelTypes: knock.F(knock.PreferenceSetChannelTypesParam{
				Chat: knock.F[knock.PreferenceSetChannelTypesChatUnionParam](knock.PreferenceSetChannelTypeSettingParam{
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("US"),
						Operator: knock.F(shared.ConditionOperatorEqualTo),
						Variable: knock.F("recipient.country_code"),
					}}),
				}),
				Email: knock.F[knock.PreferenceSetChannelTypesEmailUnionParam](shared.UnionBool(true)),
				HTTP: knock.F[knock.PreferenceSetChannelTypesHTTPUnionParam](knock.PreferenceSetChannelTypeSettingParam{
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("US"),
						Operator: knock.F(shared.ConditionOperatorEqualTo),
						Variable: knock.F("recipient.country_code"),
					}}),
				}),
				InAppFeed: knock.F[knock.PreferenceSetChannelTypesInAppFeedUnionParam](knock.PreferenceSetChannelTypeSettingParam{
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("US"),
						Operator: knock.F(shared.ConditionOperatorEqualTo),
						Variable: knock.F("recipient.country_code"),
					}}),
				}),
				Push: knock.F[knock.PreferenceSetChannelTypesPushUnionParam](knock.PreferenceSetChannelTypeSettingParam{
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("US"),
						Operator: knock.F(shared.ConditionOperatorEqualTo),
						Variable: knock.F("recipient.country_code"),
					}}),
				}),
				SMS: knock.F[knock.PreferenceSetChannelTypesSMSUnionParam](knock.PreferenceSetChannelTypeSettingParam{
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("US"),
						Operator: knock.F(shared.ConditionOperatorEqualTo),
						Variable: knock.F("recipient.country_code"),
					}}),
				}),
			}),
			Channels: knock.F(map[string]knock.UserBulkSetPreferencesParamsPreferencesChannelsUnion{
				"2f641633-95d3-4555-9222-9f1eb7888a80": knock.PreferenceSetChannelSettingParam{
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("US"),
						Operator: knock.F(shared.ConditionOperatorEqualTo),
						Variable: knock.F("recipient.country_code"),
					}}),
				},
				"aef6e715-df82-4ab6-b61e-b743e249f7b6": shared.UnionBool(true),
			}),
			CommercialSubscribed: knock.F[knock.UserBulkSetPreferencesParamsPreferencesCommercialSubscribedUnion](shared.UnionBool(true)),
			Workflows: knock.F(map[string]knock.UserBulkSetPreferencesParamsPreferencesWorkflowsUnion{
				"dinosaurs-loose": knock.UserBulkSetPreferencesParamsPreferencesWorkflowsPreferenceSetWorkflowCategorySettingObject{
					ChannelTypes: knock.F(knock.PreferenceSetChannelTypesParam{
						Chat: knock.F[knock.PreferenceSetChannelTypesChatUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						Email: knock.F[knock.PreferenceSetChannelTypesEmailUnionParam](shared.UnionBool(false)),
						HTTP: knock.F[knock.PreferenceSetChannelTypesHTTPUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						InAppFeed: knock.F[knock.PreferenceSetChannelTypesInAppFeedUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						Push: knock.F[knock.PreferenceSetChannelTypesPushUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
						SMS: knock.F[knock.PreferenceSetChannelTypesSMSUnionParam](knock.PreferenceSetChannelTypeSettingParam{
							Conditions: knock.F([]shared.ConditionParam{{
								Argument: knock.F("US"),
								Operator: knock.F(shared.ConditionOperatorEqualTo),
								Variable: knock.F("recipient.country_code"),
							}}),
						}),
					}),
					Channels: knock.F(map[string]knock.UserBulkSetPreferencesParamsPreferencesWorkflowsPreferenceSetWorkflowCategorySettingObjectChannelsUnion{
						"aef6e715-df82-4ab6-b61e-b743e249f7b6": shared.UnionBool(true),
					}),
					Conditions: knock.F([]shared.ConditionParam{{
						Argument: knock.F("frog_genome"),
						Operator: knock.F(shared.ConditionOperatorContains),
						Variable: knock.F("specimen.dna_sequence"),
					}}),
				},
			}),
		}),
		UserIDs: knock.F([]string{"user_1", "user_2"}),
	})
	if err != nil {
		var apierr *knock.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
