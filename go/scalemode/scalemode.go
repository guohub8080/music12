// Package scalemode — 第一层调式元数据（45 唯一客观结构 + 63 张文化与音级角色档案卡，spec/05 §8）。
package scalemode

import (
	"fmt"

	"github.com/guohub8080/music12/go/v6/data"
)

// ScaleDegreeRole — 六种纯客观定性音级角色（spec/05 §8.2）。
type ScaleDegreeRole = data.ScaleDegreeRole

const (
	RoleTonic          ScaleDegreeRole = data.RoleTonic
	RoleCharacteristic ScaleDegreeRole = data.RoleCharacteristic
	RoleLeading        ScaleDegreeRole = data.RoleLeading
	RolePillar         ScaleDegreeRole = data.RolePillar
	RoleNormal         ScaleDegreeRole = data.RoleNormal
	RolePassing        ScaleDegreeRole = data.RolePassing
)

// ScaleSystem — 八类调式文化/理论体系枚举（spec/05 §8.2）。
type ScaleSystem string

const (
	SystemWesternTonal      ScaleSystem = "western_tonal"
	SystemWesternModal      ScaleSystem = "western_modal"
	SystemWesternSymmetric  ScaleSystem = "western_symmetric"
	SystemChinesePentatonic ScaleSystem = "chinese_pentatonic"
	SystemChineseYaYue      ScaleSystem = "chinese_yayue"
	SystemChineseQingYue    ScaleSystem = "chinese_qingyue"
	SystemChineseYanYue     ScaleSystem = "chinese_yanyue"
	SystemWorldOther        ScaleSystem = "world_other"
)

// ScaleModeMeta / ScaleProfile / ScaleDegreeProfile — 与 data 层同构类型别名。
type (
	ScaleModeMeta      = data.ScaleModeData
	ScaleProfile       = data.ScaleProfileData
	ScaleDegreeProfile = data.ScaleDegreeProfileData
)

// aliasToModeId — 古典上下行便利别名 → 唯一结构 ID。
var aliasToModeId = map[string]string{
	"MELODIC_MINOR":            "MELODIC_MINOR_ASCENDING",
	"MELODIC_MINOR_DESCENDING": "NATURAL_MINOR",
	"MELODIC_MAJOR_ASCENDING":  "NATURAL_MAJOR",
}

var (
	modeByIdMap       = map[string]*data.ScaleModeData{}
	profileByIdMap    = map[string]*data.ScaleProfileData{}
	profilesByModeMap = map[string][]*data.ScaleProfileData{}
)

func init() {
	for i := range data.ScaleModes {
		m := &data.ScaleModes[i]
		modeByIdMap[m.Id] = m
	}
	for i := range data.ScaleProfiles {
		p := &data.ScaleProfiles[i]
		profileByIdMap[p.ProfileId] = p
	}
	for i := range data.ScaleModes {
		m := &data.ScaleModes[i]
		list := make([]*data.ScaleProfileData, 0, len(m.ProfileIds))
		for _, pid := range m.ProfileIds {
			if p := profileByIdMap[pid]; p != nil {
				list = append(list, p)
			}
		}
		profilesByModeMap[m.Id] = list
	}
}

// ResolveScaleModeId — 将 45 唯一结构 ID、63 档案 ID 或古典上下行便利别名 O(1) 归一到唯一 ScaleModeId。
func ResolveScaleModeId(input string) (string, error) {
	if modeByIdMap[input] != nil {
		return input, nil
	}
	if p := profileByIdMap[input]; p != nil {
		return p.CanonicalModeId, nil
	}
	if target, ok := aliasToModeId[input]; ok {
		return target, nil
	}
	return "", fmt.Errorf("ScaleMode not found: %s", input)
}

// ResolveScaleProfileId — 将 45 结构 ID、63 档案 ID 或便利别名 O(1) 解析为激活的 ProfileId。
func ResolveScaleProfileId(input string) (string, error) {
	if p := profileByIdMap[input]; p != nil {
		return p.ProfileId, nil
	}
	if target, ok := aliasToModeId[input]; ok {
		return target, nil
	}
	return "", fmt.Errorf("ScaleMode not found: %s", input)
}

// GetScaleProfiles — 获取某调式结构名下的全部 1:N 文化与音级角色档案卡（兼容结构 ID / 档案 ID / 别名）。
func GetScaleProfiles(modeOrProfileId string) ([]*data.ScaleProfileData, error) {
	canonical, err := ResolveScaleModeId(modeOrProfileId)
	if err != nil {
		return nil, err
	}
	list := profilesByModeMap[canonical]
	out := make([]*data.ScaleProfileData, len(list))
	copy(out, list)
	return out, nil
}

// GetScaleProfileById — 按 63 档案 ID 精确读取单张档案卡。
func GetScaleProfileById(profileId string) (*data.ScaleProfileData, error) {
	if p := profileByIdMap[profileId]; p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("ScaleProfile not found: %s", profileId)
}

// AllProfiles — 返回全部 63 张档案卡列表（定义序）。
func AllProfiles() []*data.ScaleProfileData {
	out := make([]*data.ScaleProfileData, len(data.ScaleProfiles))
	for i := range data.ScaleProfiles {
		out[i] = &data.ScaleProfiles[i]
	}
	return out
}

// ProfileIds — 返回全部 63 张档案卡 ID（定义序）。
func ProfileIds() []string {
	out := make([]string, len(data.ScaleProfiles))
	for i := range data.ScaleProfiles {
		out[i] = data.ScaleProfiles[i].ProfileId
	}
	return out
}

// ByTags — 标签交集查询（45 唯一结构，镜像 getScaleModeByTags）。
func ByTags(tags []string) []*data.ScaleModeData {
	out := []*data.ScaleModeData{}
	for modeIndex := range data.ScaleModes {
		modeData := &data.ScaleModes[modeIndex]
		if hasAllTags(modeData.Tags, tags) {
			out = append(out, modeData)
		}
	}
	return out
}

// MetaById — 按 45 结构 ID / 63 档案 ID / 便利别名获取底层唯一调式元数据。
func MetaById(modeOrProfileId string) (*data.ScaleModeData, error) {
	canonical, err := ResolveScaleModeId(modeOrProfileId)
	if err != nil {
		return nil, err
	}
	return modeByIdMap[canonical], nil
}

// AllMetaList — 全部 45 个唯一调式元数据（定义序）。
func AllMetaList() []*data.ScaleModeData {
	out := make([]*data.ScaleModeData, len(data.ScaleModes))
	for modeIndex := range data.ScaleModes {
		out[modeIndex] = &data.ScaleModes[modeIndex]
	}
	return out
}

func hasAllTags(have []string, want []string) bool {
	for _, wantedTag := range want {
		found := false
		for _, haveTag := range have {
			if haveTag == wantedTag {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
