package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPricingUsesSelectablePricingGroups(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	originalGroups := ratio_setting.PricingGroups2JSONString()
	originalModelPrice := ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		require.NoError(t, ratio_setting.UpdatePricingGroupsByJSONString(originalGroups))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(originalModelPrice))
		model.InvalidatePricingCache()
	})
	require.NoError(t, ratio_setting.UpdatePricingGroupsByJSONString(`[
		{"id":1,"name":"default","ratio":1,"selectable":true,"description":"Default"},
		{"id":7,"name":"sale","ratio":0.3,"selectable":true,"description":"Sale"},
		{"id":8,"name":"internal","ratio":1,"selectable":false,"description":"Internal"}
	]`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{"sale-model":0.01}`))
	require.NoError(t, db.Create(&model.Channel{Id: 1, Name: "pricing", Key: "key", Models: "sale-model,internal-model", Group: "7", Status: common.ChannelStatusEnabled}).Error)
	require.NoError(t, db.Create(&[]model.Ability{
		{Group: "7", Model: "sale-model", ChannelId: 1, Enabled: true},
		{Group: "8", Model: "internal-model", ChannelId: 1, Enabled: true},
	}).Error)
	model.InvalidatePricingCache()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/pricing", nil)
	GetPricing(ctx)

	var payload struct {
		Success     bool              `json:"success"`
		Data        []model.Pricing   `json:"data"`
		UsableGroup map[string]string `json:"usable_group"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &payload))
	require.True(t, payload.Success)
	assert.Equal(t, map[string]string{"1": "Default", "7": "Sale"}, payload.UsableGroup)
	require.Len(t, payload.Data, 1)
	assert.Equal(t, "sale-model", payload.Data[0].ModelName)
}

func TestGetPricingReturnsOnlyFormulaForTieredModels(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	originalGroups := ratio_setting.PricingGroups2JSONString()
	originalGroupOverrides := ratio_setting.GroupGroupRatio2JSONString()
	originalModelPrice := ratio_setting.ModelPrice2JSONString()
	originalModelRatio := ratio_setting.ModelRatio2JSONString()
	t.Cleanup(func() {
		require.NoError(t, ratio_setting.UpdatePricingGroupsByJSONString(originalGroups))
		require.NoError(t, ratio_setting.UpdateGroupGroupRatioByJSONString(originalGroupOverrides))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(originalModelPrice))
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(originalModelRatio))
		model.InvalidatePricingCache()
	})
	require.NoError(t, ratio_setting.UpdatePricingGroupsByJSONString(`[
		{"id":1,"name":"default","ratio":1,"selectable":true},
		{"id":7,"name":"sale","ratio":0.3,"selectable":true}
	]`))
	require.NoError(t, ratio_setting.UpdateGroupGroupRatioByJSONString(`{"default":{"sale":0.2}}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{"formula":1,"fixed":0.01,"blank":1}`))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{"formula":3,"ratio":2,"invalid":3,"missing":3}`))

	const expr = `tier("standard", p * 5 + c * 25)`
	withTieredBillingConfig(t, map[string]string{
		"formula": "tiered_expr", "invalid": "tiered_expr", "blank": "tiered_expr", "missing": "tiered_expr",
	}, map[string]string{"formula": expr, "invalid": "p *", "blank": " "})
	user := model.User{Username: "pricing-user", Group: "default"}
	require.NoError(t, db.Create(&user).Error)
	channel := model.Channel{
		Name: "pricing", Key: "key", Group: "7", Status: common.ChannelStatusEnabled,
		Models: "formula,fixed,ratio,invalid,blank,missing",
	}
	require.NoError(t, channel.Insert())
	model.InvalidatePricingCache()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/pricing", nil)
	ctx.Set("id", user.Id)
	GetPricing(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	var payload struct {
		Success    bool               `json:"success"`
		Data       []map[string]any   `json:"data"`
		GroupRatio map[string]float64 `json:"group_ratio"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &payload))
	require.True(t, payload.Success)
	require.Len(t, payload.Data, 3)
	assert.Equal(t, 0.2, payload.GroupRatio["7"])
	byName := make(map[string]map[string]any)
	for _, item := range payload.Data {
		byName[item["model_name"].(string)] = item
	}
	formula := byName["formula"]
	require.NotNil(t, formula)
	assert.Equal(t, "tiered_expr", formula["billing_mode"])
	assert.Equal(t, expr, formula["billing_expr"])
	assert.Equal(t, float64(0), formula["quota_type"])
	assert.Equal(t, []any{"7"}, formula["enable_groups"])
	for _, field := range []string{
		"model_ratio", "completion_ratio", "model_price", "cache_ratio",
		"create_cache_ratio", "image_ratio", "audio_ratio", "audio_completion_ratio",
	} {
		assert.NotContains(t, formula, field)
	}
	assert.Equal(t, float64(0), byName["fixed"]["model_ratio"])
	assert.Equal(t, float64(0), byName["fixed"]["completion_ratio"])
	assert.Equal(t, 0.01, byName["fixed"]["model_price"])
	assert.Equal(t, float64(1), byName["fixed"]["quota_type"])
	assert.Equal(t, float64(2), byName["ratio"]["model_ratio"])
	assert.Equal(t, float64(0), byName["ratio"]["model_price"])
	assert.Equal(t, float64(0), byName["ratio"]["quota_type"])

	var importPayload struct {
		Data []upstreamPricingItem `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &importPayload))
	imported, warnings := upstreamPricingItemsToSyncData(importPayload.Data)
	assert.Empty(t, warnings)
	assert.Equal(t, expr, valueMap(imported[billing_setting.BillingExprField])["formula"])
	assert.NotContains(t, valueMap(imported["model_ratio"]), "formula")
}
