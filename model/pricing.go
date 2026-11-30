package model

import (
	"fmt"
	"strings"

	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/QuantumNous/new-api/types"
)

type Pricing struct {
	ModelName              string                          `json:"model_name"`
	Aliases                ModelAliases                    `json:"aliases,omitempty"`
	Description            string                          `json:"description,omitempty"`
	Icon                   string                          `json:"icon,omitempty"`
	Tags                   string                          `json:"tags,omitempty"`
	VendorID               int                             `json:"vendor_id,omitempty"`
	QuotaType              int                             `json:"quota_type"`
	ModelRatio             *float64                        `json:"model_ratio,omitempty"`
	ModelPrice             *float64                        `json:"model_price,omitempty"`
	OwnerBy                string                          `json:"owner_by"`
	CompletionRatio        *float64                        `json:"completion_ratio,omitempty"`
	CacheRatio             *float64                        `json:"cache_ratio,omitempty"`
	CreateCacheRatio       *float64                        `json:"create_cache_ratio,omitempty"`
	ImageRatio             *float64                        `json:"image_ratio,omitempty"`
	AudioRatio             *float64                        `json:"audio_ratio,omitempty"`
	AudioCompletionRatio   *float64                        `json:"audio_completion_ratio,omitempty"`
	EnableGroup            []string                        `json:"enable_groups"`
	EnableGroupRefs        []ratio_setting.PricingGroupRef `json:"enable_group_refs,omitempty"`
	SupportedEndpointTypes []constant.EndpointType         `json:"supported_endpoint_types"`
	BillingMode            string                          `json:"billing_mode,omitempty"`
	BillingExpr            string                          `json:"billing_expr,omitempty"`
	PricingVersion         string                          `json:"pricing_version,omitempty"`
}

type PricingVendor struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
}

var (
	pricingMap           []Pricing
	vendorsList          []PricingVendor
	supportedEndpointMap map[string]common.EndpointInfo
	lastGetPricingTime   time.Time
	updatePricingLock    sync.RWMutex

	// 缓存映射：模型名 -> 启用分组 / 计费类型
	modelEnableGroups     = make(map[string][]string)
	modelQuotaTypeMap     = make(map[string]int)
	modelEnableGroupsLock = sync.RWMutex{}
)

var (
	modelSupportEndpointTypes = make(map[string][]constant.EndpointType)
	modelSupportEndpointsLock = sync.RWMutex{}
)

func GetPricing() []Pricing {
	updatePricingLock.RLock()
	if time.Since(lastGetPricingTime) <= time.Minute && len(pricingMap) > 0 {
		pricing := pricingMap
		updatePricingLock.RUnlock()
		return pricing
	}
	updatePricingLock.RUnlock()

	updatePricingLock.Lock()
	defer updatePricingLock.Unlock()
	if time.Since(lastGetPricingTime) > time.Minute || len(pricingMap) == 0 {
		modelSupportEndpointsLock.Lock()
		updatePricing()
		modelSupportEndpointsLock.Unlock()
	}
	return pricingMap
}

func InvalidatePricingCache() {
	updatePricingLock.Lock()
	defer updatePricingLock.Unlock()

	pricingMap = nil
	vendorsList = nil
	lastGetPricingTime = time.Time{}
}

// GetVendors 返回当前定价接口使用到的供应商信息
func GetVendors() []PricingVendor {
	updatePricingLock.RLock()
	if time.Since(lastGetPricingTime) <= time.Minute && len(pricingMap) > 0 {
		vendors := vendorsList
		updatePricingLock.RUnlock()
		return vendors
	}
	updatePricingLock.RUnlock()

	updatePricingLock.Lock()
	defer updatePricingLock.Unlock()
	if time.Since(lastGetPricingTime) > time.Minute || len(pricingMap) == 0 {
		modelSupportEndpointsLock.Lock()
		updatePricing()
		modelSupportEndpointsLock.Unlock()
	}
	return vendorsList
}

func GetModelSupportEndpointTypes(model string) []constant.EndpointType {
	if model == "" {
		return make([]constant.EndpointType, 0)
	}
	modelSupportEndpointsLock.RLock()
	defer modelSupportEndpointsLock.RUnlock()
	if endpoints, ok := modelSupportEndpointTypes[model]; ok {
		return endpoints
	}
	return make([]constant.EndpointType, 0)
}

func updatePricing() {
	//modelRatios := common.GetModelRatios()
	enableAbilities, err := getAllEnableAbilityWithChannelsForPricing()
	if err != nil {
		common.SysLog(fmt.Sprintf("GetAllEnableAbilityWithChannels error: %v", err))
		return
	}
	// 预加载模型元数据与供应商一次，避免循环查询
	var allMeta []Model
	_ = DB.Find(&allMeta).Error
	modelNames := make([]string, 0, len(enableAbilities))
	seenModelNames := make(map[string]struct{}, len(enableAbilities))
	for _, ability := range enableAbilities {
		if _, exists := seenModelNames[ability.Model]; exists {
			continue
		}
		seenModelNames[ability.Model] = struct{}{}
		modelNames = append(modelNames, ability.Model)
	}
	metaMap := buildPricingModelMap(allMeta, modelNames)

	// 预加载供应商
	var vendors []Vendor
	_ = DB.Find(&vendors).Error
	vendorMap := make(map[int]*Vendor)
	vendorNameMap := make(map[string]int, len(vendors))
	for i := range vendors {
		vendorMap[vendors[i].Id] = &vendors[i]
		vendorNameMap[vendors[i].Name] = vendors[i].Id
	}

	// 初始化默认供应商映射
	initDefaultVendorMapping(metaMap, vendorMap, vendorNameMap, enableAbilities)

	// 构建对前端友好的供应商列表
	vendorsList = buildPricingVendorsList(vendorMap)

	modelGroupsMap := make(map[string]*types.Set[string])
	modelPricingSources, modelHasMapping := buildModelPricingSources(enableAbilities)

	for _, ability := range enableAbilities {
		groups, ok := modelGroupsMap[ability.Model]
		if !ok {
			groups = types.NewSet[string]()
			modelGroupsMap[ability.Model] = groups
		}
		groups.Add(ratio_setting.PricingGroupKey(ability.Group))
	}

	//这里使用切片而不是Set，因为一个模型可能支持多个端点类型，并且第一个端点是优先使用端点
	modelSupportEndpointsStr := make(map[string][]string)

	// 先根据已有能力填充原生端点
	for _, ability := range enableAbilities {
		endpoints := modelSupportEndpointsStr[ability.Model]
		channelTypes := common.GetEndpointTypesByChannelType(ability.ChannelType, ability.Model)
		for _, channelType := range channelTypes {
			if !common.StringsContains(endpoints, string(channelType)) {
				endpoints = append(endpoints, string(channelType))
			}
		}
		modelSupportEndpointsStr[ability.Model] = endpoints
	}

	// 再补充模型自定义端点：若配置有效则替换默认端点，不做合并
	for modelName, meta := range metaMap {
		if strings.TrimSpace(meta.Endpoints) == "" {
			continue
		}
		var raw map[string]interface{}
		if err := common.Unmarshal([]byte(meta.Endpoints), &raw); err == nil {
			endpoints := make([]string, 0, len(raw))
			for k, v := range raw {
				switch v.(type) {
				case string, map[string]interface{}:
					if !common.StringsContains(endpoints, k) {
						endpoints = append(endpoints, k)
					}
				}
			}
			if len(endpoints) > 0 {
				modelSupportEndpointsStr[modelName] = endpoints
			}
		}
	}

	modelSupportEndpointTypes = make(map[string][]constant.EndpointType)
	for model, endpoints := range modelSupportEndpointsStr {
		supportedEndpoints := make([]constant.EndpointType, 0)
		for _, endpointStr := range endpoints {
			endpointType := constant.EndpointType(endpointStr)
			supportedEndpoints = append(supportedEndpoints, endpointType)
		}
		modelSupportEndpointTypes[model] = supportedEndpoints
	}

	// 构建全局 supportedEndpointMap（默认 + 自定义覆盖）
	supportedEndpointMap = make(map[string]common.EndpointInfo)
	// 1. 默认端点
	for _, endpoints := range modelSupportEndpointTypes {
		for _, et := range endpoints {
			if info, ok := common.GetDefaultEndpointInfo(et); ok {
				if _, exists := supportedEndpointMap[string(et)]; !exists {
					supportedEndpointMap[string(et)] = info
				}
			}
		}
	}
	// 2. 自定义端点（models 表）覆盖默认
	for _, meta := range metaMap {
		if strings.TrimSpace(meta.Endpoints) == "" {
			continue
		}
		var raw map[string]interface{}
		if err := common.Unmarshal([]byte(meta.Endpoints), &raw); err == nil {
			for k, v := range raw {
				switch val := v.(type) {
				case string:
					supportedEndpointMap[k] = common.EndpointInfo{Path: val, Method: "POST"}
				case map[string]interface{}:
					ep := common.EndpointInfo{Method: "POST"}
					if p, ok := val["path"].(string); ok {
						ep.Path = p
					}
					if m, ok := val["method"].(string); ok {
						ep.Method = strings.ToUpper(m)
					}
					supportedEndpointMap[k] = ep
				default:
					// ignore unsupported types
				}
			}
		}
	}

	pricingMap = make([]Pricing, 0)
	for model, groups := range modelGroupsMap {
		pricingSource := resolveModelPricingSource(model, modelPricingSources[model], modelHasMapping[model])
		if pricingSource == "" {
			continue
		}
		pricing := Pricing{
			ModelName:              model,
			EnableGroup:            groups.Items(),
			SupportedEndpointTypes: modelSupportEndpointTypes[model],
		}
		pricing.EnableGroup = ratio_setting.NormalizePricingGroupKeys(pricing.EnableGroup)
		pricing.EnableGroupRefs = ratio_setting.PricingGroupRefsByKeys(pricing.EnableGroup)

		// 补充模型元数据（描述、标签、供应商、状态）
		if meta, ok := metaMap[model]; ok {
			// 若模型被禁用(status!=1)，则直接跳过，不返回给前端
			if meta.Status != 1 {
				continue
			}
			pricing.Description = meta.Description
			pricing.Aliases = meta.Aliases
			pricing.Icon = meta.Icon
			pricing.Tags = meta.Tags
			pricing.VendorID = meta.VendorID
		}
		if billing_setting.GetBillingMode(pricingSource) == billing_setting.BillingModeTieredExpr {
			expr, ok := validCatalogueBillingExpr(pricingSource)
			if !ok {
				continue
			}
			pricing.BillingMode = billing_setting.BillingModeTieredExpr
			pricing.BillingExpr = expr
			pricingMap = append(pricingMap, pricing)
			continue
		}
		var modelRatio, completionRatio float64
		modelPrice, findPrice := ratio_setting.GetModelPrice(pricingSource, false)
		if findPrice {
			pricing.QuotaType = 1
		} else {
			modelPrice = 0
			modelRatio, _, _ = ratio_setting.GetModelRatio(pricingSource)
			completionRatio = ratio_setting.GetCompletionRatio(pricingSource)
		}
		pricing.ModelPrice = &modelPrice
		pricing.ModelRatio = &modelRatio
		pricing.CompletionRatio = &completionRatio
		if cacheRatio, ok := ratio_setting.GetCacheRatio(pricingSource); ok {
			pricing.CacheRatio = &cacheRatio
		}
		if createCacheRatio, ok := ratio_setting.GetCreateCacheRatio(pricingSource); ok {
			pricing.CreateCacheRatio = &createCacheRatio
		}
		if imageRatio, ok := ratio_setting.GetImageRatio(pricingSource); ok {
			pricing.ImageRatio = &imageRatio
		}
		if ratio_setting.ContainsAudioRatio(pricingSource) {
			audioRatio := ratio_setting.GetAudioRatio(pricingSource)
			pricing.AudioRatio = &audioRatio
		}
		if ratio_setting.ContainsAudioCompletionRatio(pricingSource) {
			audioCompletionRatio := ratio_setting.GetAudioCompletionRatio(pricingSource)
			pricing.AudioCompletionRatio = &audioCompletionRatio
		}
		pricingMap = append(pricingMap, pricing)
	}

	// 防止大更新后数据不通用
	if len(pricingMap) > 0 {
		pricingMap[0].PricingVersion = "5a90f2b86c08bd983a9a2e6d66c255f4eaef9c4bc934386d2b6ae84ef0ff1f1f"
	}

	// 刷新缓存映射，供高并发快速查询
	modelEnableGroupsLock.Lock()
	modelEnableGroups = make(map[string][]string)
	modelQuotaTypeMap = make(map[string]int)
	for _, p := range pricingMap {
		modelEnableGroups[p.ModelName] = p.EnableGroup
		modelQuotaTypeMap[p.ModelName] = p.QuotaType
	}
	modelEnableGroupsLock.Unlock()

	lastGetPricingTime = time.Now()
}

func buildModelPricingSources(abilities []AbilityWithChannel) (map[string][]string, map[string]bool) {
	sources := make(map[string][]string)
	hasMapping := make(map[string]bool)
	for _, ability := range abilities {
		target, mapped := resolveChannelModelPricingTarget(ability.Model, ability.ChannelModelMapping)
		if mapped {
			hasMapping[ability.Model] = true
		}
		if target == "" || target == ability.Model {
			continue
		}
		if !common.StringsContains(sources[ability.Model], target) {
			sources[ability.Model] = append(sources[ability.Model], target)
		}
	}
	return sources, hasMapping
}

func resolveModelPricingSource(modelName string, mappedTargets []string, hasMapping bool) string {
	availableTargets := make([]string, 0, len(mappedTargets))
	for _, target := range mappedTargets {
		if hasAvailableModelPricing(target) {
			availableTargets = append(availableTargets, target)
		}
	}
	if len(availableTargets) == 1 {
		return availableTargets[0]
	}
	if len(availableTargets) > 1 {
		return ""
	}
	if hasMapping {
		return ""
	}
	if hasAvailableModelPricing(modelName) {
		return modelName
	}
	return ""
}

func resolveChannelModelMappingTarget(modelName string, rawMapping *string) string {
	target, _ := resolveChannelModelPricingTarget(modelName, rawMapping)
	return target
}

func resolveChannelModelPricingTarget(modelName string, rawMapping *string) (string, bool) {
	if rawMapping == nil || strings.TrimSpace(*rawMapping) == "" {
		return "", false
	}

	mapping := make(map[string]string)
	if err := common.UnmarshalJsonStr(*rawMapping, &mapping); err != nil {
		return "", true
	}
	isCompact := strings.HasSuffix(modelName, ratio_setting.CompactModelSuffix)
	lookupModelName := strings.TrimSuffix(modelName, ratio_setting.CompactModelSuffix)
	current := lookupModelName
	if _, ok := mapping[current]; !ok {
		return "", false
	}
	visited := map[string]struct{}{current: {}}
	for {
		next, ok := mapping[current]
		next = strings.TrimSpace(next)
		if !ok || next == "" {
			if current == lookupModelName {
				return "", false
			}
			if isCompact {
				return ratio_setting.WithCompactModelSuffix(current), true
			}
			return current, true
		}
		if next == current {
			if current == lookupModelName {
				return "", false
			}
			if isCompact {
				return ratio_setting.WithCompactModelSuffix(current), true
			}
			return current, true
		}
		if _, ok := visited[next]; ok {
			return "", true
		}
		visited[next] = struct{}{}
		current = next
	}
}

func buildPricingModelMap(allMeta []Model, modelNames []string) map[string]*Model {
	metaMap := make(map[string]*Model)
	prefixList := make([]*Model, 0)
	suffixList := make([]*Model, 0)
	containsList := make([]*Model, 0)
	for i := range allMeta {
		m := &allMeta[i]
		if m.NameRule == NameRuleExact {
			metaMap[m.ModelName] = m
			continue
		}
		switch m.NameRule {
		case NameRulePrefix:
			prefixList = append(prefixList, m)
		case NameRuleSuffix:
			suffixList = append(suffixList, m)
		case NameRuleContains:
			containsList = append(containsList, m)
		}
	}

	match := func(rules []*Model, matches func(string, string) bool) {
		for _, rule := range rules {
			for _, modelName := range modelNames {
				if matches(modelName, rule.ModelName) {
					if _, exists := metaMap[modelName]; !exists {
						metaMap[modelName] = rule
					}
				}
			}
		}
	}
	match(prefixList, strings.HasPrefix)
	match(suffixList, strings.HasSuffix)
	match(containsList, strings.Contains)

	return metaMap
}

func hasAvailableModelPricing(modelName string) bool {
	if billing_setting.GetBillingMode(modelName) == billing_setting.BillingModeTieredExpr {
		_, ok := validCatalogueBillingExpr(modelName)
		return ok
	}
	if price, ok := ratio_setting.GetModelPrice(modelName, false); ok && price > 0 {
		return true
	}
	formattedName := ratio_setting.FormatMatchingModelName(modelName)
	ratioMap := ratio_setting.GetModelRatioCopy()
	if ratio, ok := ratioMap[formattedName]; ok && ratio > 0 {
		return true
	}
	if strings.HasSuffix(formattedName, ratio_setting.CompactModelSuffix) {
		if ratio, ok := ratioMap[ratio_setting.CompactWildcardModelKey]; ok && ratio > 0 {
			return true
		}
	}
	return false
}

func validCatalogueBillingExpr(modelName string) (string, bool) {
	expr, ok := billing_setting.GetBillingExpr(modelName)
	if !ok || strings.TrimSpace(expr) == "" {
		return "", false
	}
	_, err := billingexpr.CompileFromCache(expr)
	return expr, err == nil
}

// GetSupportedEndpointMap 返回全局端点到路径的映射
func GetSupportedEndpointMap() map[string]common.EndpointInfo {
	updatePricingLock.RLock()
	defer updatePricingLock.RUnlock()
	return supportedEndpointMap
}
