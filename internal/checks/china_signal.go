package checks

import "strings"

var chinaSignalTerms = []string{
	".cn",
	"aliyun",
	"alibaba",
	"baidu",
	"bytedance",
	"dashscope",
	"deepseek",
	"goproxy.cn",
	"huawei",
	"kimi",
	"minimax",
	"minimaxi",
	"moonshot",
	"npmmirror",
	"qcloud",
	"rsproxy.cn",
	"siliconflow",
	"stepfun",
	"tencent",
	"volces",
	"zhipu",
}

var extraChinaSignalTerms []string

func SetExtraChinaSignalTerms(terms []string) {
	extraChinaSignalTerms = append([]string{}, terms...)
}

func ChinaSignalTerms() []string {
	return append([]string{}, chinaSignalTerms...)
}

func hasChinaSignal(value string) bool {
	lower := strings.ToLower(value)
	for _, term := range append(chinaSignalTerms, extraChinaSignalTerms...) {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}
