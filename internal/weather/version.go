package weather

// Version 是气象子系统的版本号，必须与仓库根目录的 VERSION 文件严格一致。
// service_test.go 中的 TestVersionMatchesVersionFile 会强制校验这一点，
// 避免各个 Provider 的 User-Agent 与发布版本脱节。
const Version = "0.8.0"

// weatherUserAgent 是所有气象 Provider 出站请求统一使用的 User-Agent。
// 运行时的数据目录、数据来源与版本信息必须可追溯。
const weatherUserAgent = "JourneyIn-Weather/" + Version
