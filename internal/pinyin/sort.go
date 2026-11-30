package pinyin

import (
	"strings"

	goPinyin "github.com/mozillazg/go-pinyin"
)

// phraseOverrides 保留旧版对常见多音词的读音约定。
var phraseOverrides = map[string][]string{
	"重庆": {"chong", "qing"},
	"重启": {"chong", "qi"},
	"重回": {"chong", "hui"},
	"重生": {"chong", "sheng"},
	"重来": {"chong", "lai"},
	"调教": {"tiao", "jiao"},
}

// SortName 按旧版本支持的四种模式生成 Emby SortName。
func SortName(name, mode string) string {
	switch strings.ToUpper(mode) {
	case "FIRST_LETTER":
		return strings.ToLower(strings.Join(convert(name, goPinyin.FirstLetter), " "))
	case "PREFIX":
		letters := strings.Join(convert(name, goPinyin.FirstLetter), "")
		initial := ""
		if letters != "" {
			initial = string([]rune(letters)[0])
		}
		return strings.ToLower(initial) + "_" + name
	case "DEFAULT":
		return name
	default:
		return strings.Join(convert(name, goPinyin.Normal), " ")
	}
}

// convert 统一处理多音字词典和非中文字符，保证排序结果稳定。
func convert(name string, style int) []string {
	args := goPinyin.NewArgs()
	args.Style = style
	args.Separator = " "
	values := make([]string, 0, len([]rune(name)))
	runes := []rune(name)
	for index := 0; index < len(runes); {
		matched := false
		for phrase, syllables := range phraseOverrides {
			phraseRunes := []rune(phrase)
			if index+len(phraseRunes) > len(runes) || string(runes[index:index+len(phraseRunes)]) != phrase {
				continue
			}
			for _, syllable := range syllables {
				if style == goPinyin.FirstLetter {
					values = append(values, string([]rune(syllable)[0]))
				} else {
					values = append(values, syllable)
				}
			}
			index += len(phraseRunes)
			matched = true
			break
		}
		if matched {
			continue
		}
		result := goPinyin.Pinyin(string(runes[index]), args)
		if len(result) > 0 && len(result[0]) > 0 {
			values = append(values, result[0][0])
		}
		index++
	}
	return values
}
